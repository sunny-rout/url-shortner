package store

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"database/sql"
	_ "github.com/lib/pq"
)

type UserStore struct {
	db *DB // ✅ same shared *DB, no connection logic here
}

func NewUserStore(db *DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(email, passwordHash string) (*User, error) {
	var u User
	err := s.db.QueryRowx(
		`INSERT INTO users (email, password_hash)
         VALUES ($1, $2)
         RETURNING id, email, password_hash, created_at`,
		email, passwordHash,
	).StructScan(&u)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (s *UserStore) GetByEmail(email string) (*User, error) {
	var u User
	err := s.db.Get(&u,
		`SELECT * FROM users WHERE email = $1`, email,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("db get user: %w", err)
	}
	return &u, nil
}

// ── SaveRefreshToken ──────────────────────────────────────────
// We hash the token before storing — if DB is breached,
// raw tokens are not exposed (same reason we hash passwords)

func (s *UserStore) SaveRefreshToken(userID int64, token string, ttl time.Duration) error {
	hash := hashToken(token)
	expiresAt := time.Now().Add(ttl)

	_, err := s.db.Exec(
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
         VALUES ($1, $2, $3)`,
		userID, hash, expiresAt,
	)
	return err
}

// ── ValidateRefreshToken ──────────────────────────────────────

func (s *UserStore) ValidateRefreshToken(token string) (int64, error) {
	hash := hashToken(token)

	var userID int64
	err := s.db.QueryRow(
		`SELECT user_id FROM refresh_tokens
         WHERE token_hash = $1
         AND expires_at > NOW()`,
		hash,
	).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("refresh token invalid or expired")
	}
	if err != nil {
		return 0, fmt.Errorf("validate refresh token: %w", err)
	}
	return userID, nil
}

// ── RevokeRefreshToken ────────────────────────────────────────
// Called on logout — deletes the token from DB

func (s *UserStore) RevokeRefreshToken(token string) error {
	hash := hashToken(token)
	_, err := s.db.Exec(
		`DELETE FROM refresh_tokens WHERE token_hash = $1`, hash,
	)
	return err
}

// ── RevokeAllUserTokens ───────────────────────────────────────
// Called when user changes password — invalidates all sessions

func (s *UserStore) RevokeAllUserTokens(userID int64) error {
	_, err := s.db.Exec(
		`DELETE FROM refresh_tokens WHERE user_id = $1`, userID,
	)
	return err
}

// hashToken uses SHA-256 to hash the raw token for safe DB storage
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", hash)
}

var _ UserStorer = (*UserStore)(nil)
