package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"runtime/pprof"
	"sync"
	"time"
)

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

type Log struct {
	Timestamp time.Time `json:"timestamp"`
	Nf        string    `json:"nf"`
	Api       string    `json:"api"`
	Imsi      string    `json:"imsi"`
	Latency   int       `json:"latency"`
	Status    int16     `json:"status"`
}

var APIs = map[string][]string{
	"AMF": {
		"registration",
		"n1n2message_transfer",
		"ue_context_transfer",
		"ue_authentication",
	},
	"SMF": {
		"sm_context_create",
		"sm_context_update",
		"sm_context_release",
		"pdu_session_modify",
	},
	"NEF": {
		"monitoring_event_subscribe",
		"monitoring_event_unsubscribe",
		"pfd_management",
	},
	"UDM": {
		"subscriber_data_get",
		"ue_context_update",
		"subscription_data_subscribe",
	},
}

func generateLog(r *rand.Rand) Log {
	nfs := []string{"AMF", "SMF", "NEF", "UDM"}

	nf := nfs[r.Intn(len(nfs))]
	apis := APIs[nf]
	api := apis[r.Intn(len(apis))]

	return Log{
		Timestamp: time.Now().UTC(),
		Nf:        nf,
		Api:       api,
		Imsi:      "452040000000001",
		Latency:   r.Intn(1000),
		Status:    randomStatus(r),
	}
}

func randomStatus(r *rand.Rand) int16 {
	statuses := []int16{
		200, 201, 204,
		400, 404,
		500, 502, 503,
	}

	return statuses[r.Intn(len(statuses))]
}

func generator(done <-chan struct{}, fn func() interface{}) <-chan interface{} {
	valueStream := make(chan interface{})
	go func() {
		defer close(valueStream)
		for {
			select {
			case <-done:
				return
			case valueStream <- fn():
			}
		}
	}()
	return valueStream
}

func take(done <-chan struct{}, inputStream <-chan interface{}, count int) <-chan interface{} {
	takeStream := make(chan interface{}, 1000)

	go func() {
		defer close(takeStream)
		for i := 0; i < count; i++ {
			select {
			case <-done:
				return
			case takeStream <- <-inputStream:
			}
		}
	}()

	return takeStream
}

func sendLog(done <-chan struct{}, inputStream <-chan interface{}) <-chan error {
	errorStream := make(chan error)

	tr := &http.Transport{
		Protocols: new(http.Protocols),
	}

	tr.Protocols.SetUnencryptedHTTP2(true)

	client := &http.Client{
		Transport: tr,
	}

	reqURL := "http://localhost:8080/api/v1/logs"

	go func() {
		defer close(errorStream)
		for {
			select {
			case <-done:
				return
			case log, ok := <-inputStream:
				if !ok {
					return
				}
				body, err := json.Marshal(log)
				if err != nil {
					select {
					case errorStream <- err:
					case <-done:
						return
					}
					continue
				}

				req, err := http.NewRequest(
					http.MethodPost,
					reqURL,
					bytes.NewReader(body),
				)
				if err != nil {
					select {
					case errorStream <- err:
					case <-done:
						return
					}
					continue
				}

				req.Header.Set("Content-Type", "application/json")

				// start := time.Now()
				resp, err := client.Do(req)
				if err != nil {
					select {
					case errorStream <- err:
					case <-done:
						return
					}
					continue
				}

				io.Copy(io.Discard, resp.Body)

				resp.Body.Close()
				// end := time.Since(start)
				// fmt.Printf("TimeOfRequest: %v\n", end)
			}
		}
	}()

	return errorStream
}

func fanIn(done <-chan struct{}, channels ...<-chan error) <-chan error {
	var wg sync.WaitGroup
	multiplexedStream := make(chan error)

	multiplex := func(c <-chan error) {
		defer wg.Done()
		for i := range c {
			select {
			case <-done:
				return
			case multiplexedStream <- i:
			}
		}
	}

	wg.Add(len(channels))
	for _, c := range channels {
		go multiplex(c)
	}

	go func() {
		wg.Wait()
		close(multiplexedStream)
	}()

	return multiplexedStream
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

	done := make(chan struct{})
	defer close(done)

	start := time.Now()

	// Each sender gets its OWN generator and stream — no shared channel means
	// no single-mutex bottleneck serialising all 100 senders. Each sender also
	// has its own *rand.Rand (independent mutex) instead of sharing one.
	const (
		numSenders    = 100
		logsPerSender = 5000 // total = 500_000
	)
	totalLogs := numSenders * logsPerSender

	senders := make([]<-chan error, numSenders)
	for i := 0; i < numSenders; i++ {
		r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(i)))
		argFn := func() interface{} {
			return generateLog(r)
		}
		stream := take(done, generator(done, argFn), logsPerSender)
		senders[i] = sendLog(done, stream)
	}

	for err := range fanIn(done, senders...) {
		fmt.Println(err)
	}
	elapsed := time.Since(start)

	fmt.Printf("Total: %v\n", elapsed)
	fmt.Printf("RPS: %.2f\n", float64(totalLogs)/elapsed.Seconds())
}
