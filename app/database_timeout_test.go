package main

import (
	"context"
	"testing"
	"time"
)

func TestDatabaseQueryTimeout(t *testing.T) {
	pool, err := newDatabasePool(context.Background())
	if err != nil {
		t.Fatalf("Could not connect to database: %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	start := time.Now()

	var result int
	err = pool.QueryRow(
		ctx,
		"SELECT 1 FROM pg_sleep(10)",
	).Scan(&result)

	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Expected query to time out, but it succeeded")
	}

	if elapsed > 5*time.Second {
		t.Fatalf("Query took too long: %v", elapsed)
	}

	t.Logf("Query stopped after %v", elapsed)
	t.Logf("Received error: %v", err)
}
