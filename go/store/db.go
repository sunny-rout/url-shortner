package store

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sunny-rout/url-shortner/go/config"
)

// DB wraps sqlx.DB and owns the connection lifecycle.
// All stores receive this — they never open connections themselves.
type DB struct {
	*sqlx.DB // embedded — stores can call db.Get(), db.Exec() directly
}

// NewDB opens the connection pool with retries and tuning.
// This is the ONLY place in the codebase that touches connection config.
func NewDB(cfg *config.Config) (*DB, error) {
	sqlxDB, err := connectWithRetry(cfg.DSN(), 5)
	if err != nil {
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	// Pool tuning — all in one place
	sqlxDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlxDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlxDB.SetConnMaxLifetime(30 * time.Minute)
	sqlxDB.SetConnMaxIdleTime(5 * time.Minute)

	log.Println("✅ Database connected and pool configured")
	return &DB{sqlxDB}, nil
}

// Close shuts down the connection pool cleanly.
// Called once in main.go after HTTP server stops.
func (d *DB) Close() error {
	log.Println("🔌 Closing database connection pool...")
	return d.DB.Close()
}

// Ping verifies the DB is reachable.
// Used by the /health endpoint.
func (d *DB) Ping() error {
	return d.DB.Ping()
}

// connectWithRetry retries with exponential backoff.
// Critical in Docker — app starts before Postgres is ready.
func connectWithRetry(dsn string, maxRetries int) (*sqlx.DB, error) {
	var db *sqlx.DB
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			return db, nil
		}

		// Exponential backoff: 1s, 4s, 9s, 16s, 25s
		waitTime := time.Duration(attempt*attempt) * time.Second
		log.Printf("⏳ DB attempt %d/%d failed: %v. Retrying in %s...",
			attempt, maxRetries, err, waitTime)
		time.Sleep(waitTime)
	}

	return nil, fmt.Errorf("could not connect after %d attempts: %w", maxRetries, err)
}
