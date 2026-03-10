package store

import (
	"database/sql"
	"time"
)

// URL is the core domain model.
// sql.NullString is used for fields that can be NULL in the database.
// Pointer (*time.Time) is used for nullable timestamps.
type URL struct {
	ID          int64          `db:"id"`
	ShortCode   string         `db:"short_code"`
	OriginalURL string         `db:"original_url"`
	CustomAlias sql.NullString `db:"custom_alias"` // NULL if not provided
	ExpiresAt   *time.Time     `db:"expires_at"`   // NULL if no expiry
	ClickCount  int64          `db:"click_count"`
	CreatedAt   time.Time      `db:"created_at"`
}

type User struct {
	ID           int64     `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}
