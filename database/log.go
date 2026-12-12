package database

import (
	"database/sql"
	"sync"
	"time"

	"github.com/lib/pq"
)

type Log struct {
	Timestamp time.Time `json:"timestamp"`
	Nf        string    `json:"nf"`
	Api       string    `json:"api"`
	Imsi      string    `json:"imsi"`
	Latency   int       `json:"latency"`
	Status    int16     `json:"status"`
}

// LogPool reuses *Log allocations to keep GC pressure low at high RPS.
// Caller (handler) Gets from pool, worker pool Puts back after batch insert.
// Safe because channel send (Submit) establishes happens-before between
// Get and Put, so the next Get cannot observe the object mid-write.
var LogPool = sync.Pool{
	New: func() interface{} {
		return &Log{}
	},
}

func NewLog(
	timestamp time.Time,
	nf string,
	api string,
	imsi string,
	latency int,
	status int16,
) *Log {
	return &Log{
		Timestamp: timestamp,
		Nf:        nf,
		Api:       api,
		Imsi:      imsi,
		Latency:   latency,
		Status:    status,
	}
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Save(log *Log) error {
	_, err := r.db.Exec(`
		INSERT INTO logs (
			timestamp,
			nf,
			api,
			imsi,
			latency,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		log.Timestamp,
		log.Nf,
		log.Api,
		log.Imsi,
		log.Latency,
		log.Status,
	)

	return err
}

func (r *Repository) InsertBatch(logs []*Log) error {
	if len(logs) == 0 {
		return nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(pq.CopyIn(
		"logs",
		"timestamp",
		"nf",
		"api",
		"imsi",
		"latency",
		"status",
	))
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, log := range logs {
		_, err = stmt.Exec(
			log.Timestamp,
			log.Nf,
			log.Api,
			log.Imsi,
			log.Latency,
			log.Status,
		)
		if err != nil {
			return err
		}
	}

	// Signal end of batch to driver
	_, err = stmt.Exec()
	if err != nil {
		return err
	}

	err = stmt.Close()
	if err != nil {
		return err
	}

	return tx.Commit()
}

// func (r *SmContextRepository) GetAll() ([]*SmContext, error) {
// 	rows, err := r.db.Query(`
// 		SELECT context_id, supi, pdu_session_id, dnn, sst, sd, status, ip, created_at
// 		FROM sm_context
// 	`)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var smContexts []*SmContext
// 	for rows.Next() {
// 		var ctx SmContext
// 		if err := rows.Scan(
// 			&ctx.ContextID,
// 			&ctx.Supi,
// 			&ctx.PduSessionID,
// 			&ctx.Dnn,
// 			&ctx.SNssai.Sst,
// 			&ctx.SNssai.Sd,
// 			&ctx.Status,
// 			&ctx.IP,
// 			&ctx.CreatedAt,
// 		); err != nil {
// 			return nil, err
// 		}
// 		smContexts = append(smContexts, &ctx)
// 	}

// 	if err := rows.Err(); err != nil {
// 		return nil, err
// 	}

// 	return smContexts, nil
// }
