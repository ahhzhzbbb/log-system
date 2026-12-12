package internal

import (
	"database/sql"
	"main/database"
	"time"
)

type WorkerPool struct {
	done          chan struct{}
	jobs          chan *database.Log
	repo          *database.Repository
	maxBatchSize  int
	flushInterval time.Duration
}

func NewWorkerPool(workerCount int, bufferSize int, db *sql.DB) *WorkerPool {
	pool := &WorkerPool{
		done:          make(chan struct{}),
		jobs:          make(chan *database.Log, bufferSize),
		repo:          database.NewRepository(db),
		maxBatchSize:  1000,
		flushInterval: 100 * time.Millisecond,
	}

	for i := 0; i < workerCount; i++ {
		go pool.worker()
	}

	return pool
}

func (p *WorkerPool) worker() {
	batch := make([]*database.Log, 0, p.maxBatchSize)
	ticker := time.NewTicker(p.flushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}
		// Errors are intentionally swallowed on the hot path to avoid
		// allocation from logger calls. Add observability via metrics
		// or a counter if needed.
		_ = p.repo.InsertBatch(batch)
		// Return *Log objects to the pool so the next handler can reuse them.
		for _, l := range batch {
			database.LogPool.Put(l)
		}
		batch = batch[:0]
	}

	for {
		select {
		case log, ok := <-p.jobs:
			if !ok {
				flush()
				return
			}
			batch = append(batch, log)
			if len(batch) >= p.maxBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (p *WorkerPool) Submit(log *database.Log) {
	p.jobs <- log
}
