package store

import "time"

type URLStorer interface {
	// Save stores a shortened URL with the given code and original URL.
	// The ttl parameter sets expiration time (nil means no expiration).
	// customAlias allows users to provide a custom short code instead of auto-generated.
	Save(code, originalURL string, ttl *time.Duration, customAlias string) error

	// Get retrieves a URL by its short code.
	// Returns the URL record or an error if not found or expired.
	Get(code string) (*URL, error)

	// Delete removes a URL record by its short code.
	// Returns error if the code doesn't exist.
	Delete(code string) error

	// IncrementClicks increments the click counter for a given short code.
	// Called when a redirect happens to track usage metrics.
	IncrementClicks(code string) error

	// Ping checks the health of the data store connection.
	// Used for readiness/liveness checks in Kubernetes or health endpoints.
	Ping() error

	// Close gracefully closes all connections to the data store.
	// Should be called during application shutdown.
	Close() error
}

type UserStorer interface {
	// Create registers a new user with a hashed password.
	// Returns the created user or error if email already exists.
	Create(email, passwordHash string) (*User, error)

	// GetByEmail fetches a user by email address.
	// Returns error if user does not exist.
	GetByEmail(email string) (*User, error)

	// SaveRefreshToken stores a hashed refresh token for a user.
	// TTL controls when the token expires.
	SaveRefreshToken(userID int64, token string, ttl time.Duration) error

	// ValidateRefreshToken checks if a refresh token is valid and not expired.
	// Returns the associated userID if valid.
	ValidateRefreshToken(token string) (int64, error)

	// RevokeRefreshToken deletes a single refresh token.
	// Called on logout.
	RevokeRefreshToken(token string) error

	// RevokeAllUserTokens deletes all refresh tokens for a user.
	// Called when user changes password — invalidates all sessions.
	RevokeAllUserTokens(userID int64) error
}
