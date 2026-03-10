package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sunny-rout/url-shortner/go/config"
)

type PostgresStore struct{ db *sqlx.DB }

func NewPostgresStore(cfg *config.Config) (*PostgresStore, error) {
	db, err := connectWithRetry(cfg.DSN(), cfg.RetryAttempts)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to db: %w", err)
	}

	// Connection pool tuning
	// MaxOpenConns: max simultaneous DB connections
	// MaxIdleConns: connections kept alive when idle
	// ConnMaxLifetime: recycle connections to avoid stale ones
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.DBMaxLifetime) * time.Minute)

	log.Println("✅ Database connected and pool configured")
	return &PostgresStore{db: db}, err
}

// connectWithRetry retries the DB connection with exponential backoff.
// This is critical in Docker — your app starts before Postgres is ready.
func connectWithRetry(dsn string, maxRetries int) (*sqlx.DB, error) {
	var db *sqlx.DB
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			return db, nil // success
		}

		waitTime := time.Duration(attempt*attempt) * time.Second // 1s, 4s, 9s, 16s...
		log.Printf("⏳ DB connection attempt %d/%d failed: %v. Retrying in %s...",
			attempt, maxRetries, err, waitTime)
		time.Sleep(waitTime)
	}

	return nil, fmt.Errorf("could not connect after %d attempts: %w", maxRetries, err)
}

func (s *PostgresStore) Save(code, originalURL string, ttl *time.Duration) error {
	var expiresAt *time.Time
	if ttl != nil {
		t := time.Now().Add(*ttl)
		expiresAt = &t
	}
	_, err := s.db.Exec(
		`INSERT INTO urls (short_code, original_url, expires_at) VALUES ($1,$2,$3)`,
		code, originalURL, expiresAt,
	)
	return err
}

func (s *PostgresStore) Get(shortCode string) (*URL, error) {
	var u URL
	err := s.db.Get(&u,
		`SELECT * FROM urls WHERE short_code=$1
         AND (expires_at IS NULL OR expires_at > NOW())`, shortCode)
	return &u, err
}

// ── IncrementClicks ───────────────────────────────────────────

func (s *PostgresStore) IncrementClicks(code string) error {
	_, err := s.db.Exec(
		`UPDATE urls SET click_count = click_count + 1
         WHERE short_code = $1`,
		code,
	)
	return err
}

// ── Ping ──────────────────────────────────────────────────────

func (s *PostgresStore) Ping() error {
	if s.db == nil {
		return errors.New("db is nil")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.db.PingContext(ctx)
}

// ── Close ─────────────────────────────────────────────────────
// Called during graceful shutdown AFTER the HTTP server stops.
// This ensures all in-flight DB queries finish before closing the pool.

func (s *PostgresStore) Close() error {
	if s.db == nil {
		return nil
	}
	log.Println("🔌 Closing database connection pool...")
	return s.db.Close()
}

func (s *PostgresStore) Delete(code string) error {
	result, err := s.db.Exec(
		`DELETE FROM urls WHERE short_code = $1`, code,
	)
	if err != nil {
		return fmt.Errorf("db delete error: %w", err)
	}

	// Check if a row was actually deleted
	// If rowsAffected = 0, the code didn't exist
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("could not check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("url not found")
	}

	return nil
}
