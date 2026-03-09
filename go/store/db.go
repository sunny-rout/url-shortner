package store

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sunny-rout/url-shortner/go/config"
	"github.com/sunny-rout/url-shortner/go/observability"
	"go.uber.org/zap"
)

// DB wraps sqlx.DB and owns the connection lifecycle.
// All stores receive this — they never open connections themselves.
type DB struct {
	*sqlx.DB // embedded — stores can call db.Get(), db.Exec() directly
	logger   *zap.Logger
}

// NewDB opens the connection pool with retries and tuning.
// This is the ONLY place in the codebase that touches connection config.
func NewDB(cfg *config.Config) (*DB, error) {
	db_logger := observability.Log
	sqlxDB, err := connectWithRetry(cfg.DSN(), 5, db_logger)
	if err != nil {
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	// Pool tuning — all in one place
	sqlxDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlxDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlxDB.SetConnMaxLifetime(30 * time.Minute)
	sqlxDB.SetConnMaxIdleTime(5 * time.Minute)

	db_logger.Info("✅ Database connected and pool configured", // ← was log.Println
		zap.String("host", cfg.DBHost),
		zap.String("name", cfg.DBName),
		zap.Int("max_open_conns", cfg.DBMaxOpenConns),
		zap.Int("max_idle_conns", cfg.DBMaxIdleConns),
	)
	return &DB{DB: sqlxDB, logger: db_logger}, nil
}

// Close shuts down the connection pool cleanly.
// Called once in main.go after HTTP server stops.
func (d *DB) Close() error {
	d.logger.Info("🔌 Closing database connection pool...")
	return d.DB.Close()
}

// Ping verifies the DB is reachable.
// Used by the /health endpoint.
func (d *DB) Ping() error {
	return d.DB.Ping()
}

// connectWithRetry retries with exponential backoff.
// Critical in Docker — app starts before Postgres is ready.
func connectWithRetry(dsn string, maxRetries int, logger *zap.Logger) (*sqlx.DB, error) {
	var db *sqlx.DB
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			return db, nil
		}

		// Exponential backoff: 1s, 4s, 9s, 16s, 25s
		waitTime := time.Duration(attempt*attempt) * time.Second
		logger.Warn("DB connection attempt failed", // ← was log.Printf
			zap.Int("attempt", attempt),
			zap.Int("max_retries", maxRetries),
			zap.Duration("retry_in", waitTime),
			zap.Error(err),
		)
		time.Sleep(waitTime)
	}

	return nil, fmt.Errorf("could not connect after %d attempts: %w", maxRetries, err)
}
