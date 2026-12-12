package database_test

import (
	"database/sql"
	"main/database"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func TestInsertBatch(t *testing.T) {
	connStr := "host=localhost port=5432 user=hoangmp password=password dbname=log sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Skipf("Skipping test, postgres not reachable: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skipf("Skipping test, failed to ping postgres: %v", err)
	}

	repo := database.NewRepository(db)

	// Test empty batch
	if err := repo.InsertBatch(nil); err != nil {
		t.Fatalf("InsertBatch(nil) failed: %v", err)
	}
	if err := repo.InsertBatch([]*database.Log{}); err != nil {
		t.Fatalf("InsertBatch(empty) failed: %v", err)
	}

	// Count before insert
	var countBefore int
	err = db.QueryRow("SELECT COUNT(*) FROM logs").Scan(&countBefore)
	if err != nil {
		t.Fatalf("Failed to query log count: %v", err)
	}

	logs := []*database.Log{
		database.NewLog(time.Now().Truncate(time.Millisecond), "AMF", "/api/v1/test", "123456789012345", 10, 200),
		database.NewLog(time.Now().Truncate(time.Millisecond), "SMF", "/api/v1/test2", "123456789012346", 15, 201),
	}

	err = repo.InsertBatch(logs)
	if err != nil {
		t.Fatalf("InsertBatch failed: %v", err)
	}

	var countAfter int
	err = db.QueryRow("SELECT COUNT(*) FROM logs").Scan(&countAfter)
	if err != nil {
		t.Fatalf("Failed to query log count after: %v", err)
	}

	if countAfter-countBefore != 2 {
		t.Errorf("Expected 2 records inserted, got %d", countAfter-countBefore)
	}
}
