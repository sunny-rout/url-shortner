package cache

import (
	"context"
	"time"
)

type Cacher interface {
	// Get retrieves a value by key.
	// Returns ErrCacheMiss if key does not exist.
	Get(ctx context.Context, key string) (string, error)

	// Set stores a key-value pair with a TTL.
	// ttl = 0 means the key never expires.
	Set(ctx context.Context, key, value string, ttl time.Duration) error

	// Delete removes a key from the cache.
	// Used when a URL is deleted or updated.
	Delete(ctx context.Context, key string) error

	// Ping checks if the cache backend is reachable.
	// Used by the /health endpoint.
	Ping(ctx context.Context) error

	// Close shuts down the cache connection cleanly.
	// Called during graceful shutdown after HTTP server stops.
	Close() error
}
