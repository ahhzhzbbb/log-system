package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"sync"
	"syscall"
	"time"

	"main/internal"
	"main/internal/logger"

	_ "github.com/lib/pq"
)

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

func run(ctx context.Context, w io.Writer) error {
	// Pin to a single OS thread for the scheduler.
	// Combined with `cpus: "1.0"` in docker-compose this avoids cross-core
	// scheduler overhead and keeps GC CPU cost low.
	runtime.GOMAXPROCS(8)

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// config
	cfg := internal.NewConfig()

	// logger
	logger := logger.NewLogger(cfg.LogLevel)

	db, err := sql.Open(
		"postgres",
		"host=database port=5432 user=hoangmp password=password dbname=log sslmode=disable",
	)
	if err != nil {
		return err
	}
	defer db.Close()

	// Connection pool tuning for a single-core, write-heavy workload.
	// - 30 open conns is enough for 20 workers doing parallel COPY batches.
	// - 10 idle keeps warm conns for bursts without wasting memory.
	// - ConnMaxLifetime prevents stale conns behind a long-running pg.
	db.SetMaxOpenConns(30)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	wp := internal.NewWorkerPool(20, 100000, db)

	server := internal.NewServer(
		cfg,
		logger,
		wp,
	)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort(cfg.Host, cfg.Port),
		Handler: server,
	}

	httpServer.Protocols = new(http.Protocols)
	httpServer.Protocols.SetUnencryptedHTTP2(true)

	go func() {
		fmt.Fprintf(w, "listening on %s\n", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "error listening and serving: %s\n", err)
		}
	}()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "error shutting down http server: %s\n", err)
		}
	}()

	// go func() {
	// 	ticker := time.NewTicker(
	// 		time.Duration(registry.CycleHeathCheckTime) * time.Second,
	// 	)
	// 	defer ticker.Stop()

	// 	for {
	// 		select {
	// 		case <-ctx.Done():
	// 			return

	// 		case <-ticker.C:
	// 			if err := registry.HealthCheck("/health"); err != nil {
	// 				log.Printf("health check failed: %v", err)
	// 			}
	// 		}
	// 	}
	// }()

	wg.Wait()

	return nil
}

func main() {
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}

	ctx := context.Background()
	if err := run(ctx, os.Stdout); err != nil {
		fmt.Printf("server error: %v\n", err)
		os.Exit(1)
	}
}
