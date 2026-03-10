package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sunny-rout/url-shortner/go/config"
	"go.uber.org/zap"
)

var ErrCacheMiss = errors.New("cache miss")
var Logger = zap.NewNop() // default no-op logger, will be overridden in main.go
// RedisCache wraps the go-redis client.
// All methods accept a context — critical for timeouts and cancellation.
type RedisCache struct {
	client *redis.Client
	cfg    *redis.Options // kept for logging/debug
	logger *zap.Logger
}

func NewCache(cfg *config.Config, logger *zap.Logger) *RedisCache {
	opts := &redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,

		// Retry config — go-redis retries automatically on failure
		MaxRetries:      3,
		MinRetryBackoff: 100 * time.Millisecond,
		MaxRetryBackoff: 1 * time.Second,

		// Timeout config
		DialTimeout:  3 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,

		// Pool config — reuses connections efficiently
		PoolSize:    10,
		PoolTimeout: 3 * time.Second,
	}

	client := redis.NewClient(opts)

	// Verify connection is alive at startup
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		// Redis is down at startup — log warning, keep the client
		// It will reconnect automatically when Redis comes back up
		logger.Warn("⚠️  Redis not reachable at startup, will reconnect automatically",
			zap.Error(err),
			zap.String("addr", cfg.RedisAddr),
		)
	} else {
		logger.Info("✅ Redis connected", zap.String("addr", cfg.RedisAddr))
	}

	return &RedisCache{client: client, cfg: opts, logger: logger.With(zap.String("component", "redis_cache"))}
}

// ── Set ───────────────────────────────────────────────────────
// Stores a key-value pair with a TTL.
// ttl = 0 means the key never expires.

func (r *RedisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// ── Get ───────────────────────────────────────────────────────
// Returns the value, or ErrCacheMiss if key doesn't exist.

func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrCacheMiss // key not found — not a real error
	}
	if err != nil {
		return "", fmt.Errorf("redis get error: %w", err)
	}
	return val, nil
}

// ── Delete ────────────────────────────────────────────────────
// Used when a URL is deleted or updated.

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// ── Ping ──────────────────────────────────────────────────────

func (r *RedisCache) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// ── Close ─────────────────────────────────────────────────────

func (r *RedisCache) Close() error {
	r.logger.Info("🔌 Closing Redis connection...")
	return r.client.Close()
}

var _ Cacher = (*RedisCache)(nil)

/*
func (h *Handler) RedirectURL(c *gin.Context) {
	code := c.Param("code")

	// 1. Check Redis cache first
	originalURL, err := h.cache.Get(ctx, "url:"+code).Result()
	if err == nil {
		c.Redirect(http.StatusMovedPermanently, originalURL)
		return // Cache HIT — no DB call!
	}

	// 2. Cache MISS — query PostgreSQL
	url, err := h.store.Get(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	// 3. Populate cache for next time (10 min TTL)
	h.cache.Set(ctx, "url:"+code, url.OriginalURL, 10*time.Minute)

	// 4. Async click counter (don't block redirect!)
	go h.store.IncrementClicks(code)

	c.Redirect(http.StatusMovedPermanently, url.OriginalURL)
}
*/
