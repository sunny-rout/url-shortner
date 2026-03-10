package cache

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/sunny-rout/url-shortner/go/config"
	"log"
	"time"
)

// RedisCache wraps the go-redis client.
// All methods accept a context — critical for timeouts and cancellation.
type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(cfg *config.Config) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,     // e.g. "localhost:6379"
		Password: cfg.RedisPassword, // "" means no password
		DB:       cfg.RedisDB,       // 0 is the default DB
	})

	// Verify connection is alive at startup
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	log.Println("✅ Redis connected")
	return &RedisCache{client: client}, nil
}

func NewCache() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

// ── Set ───────────────────────────────────────────────────────
// Stores a key-value pair with a TTL.
// ttl = 0 means the key never expires.

func (r *RedisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// ── Get ───────────────────────────────────────────────────────
// Returns the value, or ErrCacheMiss if key doesn't exist.

var ErrCacheMiss = errors.New("cache miss")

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
	log.Println("🔌 Closing Redis connection...")
	return r.client.Close()
}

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
