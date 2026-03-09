package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"database/sql"
	_ "github.com/lib/pq"
)

type URLStore struct { 
	db *DB 
}

func NewURLStore(db *DB) *URLStore {
	return &URLStore{db: db}
}

func (s *URLStore) Save(code, originalURL string, ttl *time.Duration, customAlias string) error {
	var expiresAt *time.Time
	if ttl != nil {
		t := time.Now().Add(*ttl)
		expiresAt = &t
	}
	alias := sql.NullString{
		String: customAlias,
		Valid:  customAlias != "",
	}
	_, err := s.db.Exec(
		`INSERT INTO urls (short_code, original_url, custom_alias, expires_at) VALUES ($1,$2,$3,$4)`,
		code, originalURL, alias, expiresAt,
	)
	return err
}

func (s *URLStore) Get(shortCode string) (*URL, error) {
	var u URL
	err := s.db.Get(&u,
		`SELECT * FROM urls WHERE short_code=$1
         AND (expires_at IS NULL OR expires_at > NOW())`, shortCode)
	return &u, err
}

// ── IncrementClicks ───────────────────────────────────────────

func (s *URLStore) IncrementClicks(code string) error {
	_, err := s.db.Exec(
		`UPDATE urls SET click_count = click_count + 1
         WHERE short_code = $1`,
		code,
	)
	return err
}

// ── Ping ──────────────────────────────────────────────────────

func (s *URLStore) Ping() error {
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

func (s *URLStore) Close() error {
	if s.db == nil {
		return nil
	}
	log.Println("🔌 Closing database connection pool...")
	return s.db.Close()
}

func (s *URLStore) Delete(code string) error {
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

// Compile-time check — if any method is missing, this line fails instantly
var _ URLStorer = (*URLStore)(nil)
