package store

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sunny-rout/url-shortner/go/config"
)

type URL struct {
	ID          int64          `db:"id"`
	ShortCode   string         `db:"short_code"`
	OriginalURL string         `db:"original_url"`
	CustomAlias sql.NullString `db:"custom_alias"`
	ExpiresAt   *time.Time     `db:"expires_at"`
	ClickCount  int64          `db:"click_count"`
	CreatedAt   time.Time      `db:"created_at"`
}

type PostgresStore struct{ db *sqlx.DB }

func NewPostgresStore(cfg *config.Config) (*PostgresStore, error) {
	db, err := connectWithRetry(cfg.DSN(), cfg.Retry_Attempts)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to db: %w", err)
	}

	// Connection pool tuning
	// MaxOpenConns: max simultaneous DB connections
	// MaxIdleConns: connections kept alive when idle
	// ConnMaxLifetime: recycle connections to avoid stale ones
	db.SetMaxOpenConns(cfg.DB_MaxOpenConns)
	db.SetMaxIdleConns(cfg.DB_MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.DB_MaxLifetime) * time.Minute)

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

func (s *PostgresStore) Close() error {
	return s.db.Close()
}
