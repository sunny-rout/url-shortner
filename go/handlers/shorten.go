package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sunny-rout/url-shortner/go/cache"
	"github.com/sunny-rout/url-shortner/go/observability"
	"github.com/sunny-rout/url-shortner/go/store"
	"github.com/sunny-rout/url-shortner/go/utils"
	"go.uber.org/zap"
)

func NewHandler(s store.URLStorer, c *cache.RedisCache, baseURL string, logger *zap.Logger) *Handler {
	return &Handler{
		Store:   s,
		Cache:   c,
		BaseURL: baseURL,
		Logger:  logger.With(zap.String("component", "handler_shorten")),
	}
}

// ── POST /api/v1/shorten ──────────────────────────────────────

type ShortenRequest struct {
	URL         string `json:"url"         binding:"required,url"`
	CustomAlias string `json:"custom_alias"`
	TTLSeconds  *int   `json:"ttl_seconds"` // pointer = optional field
}

type ShortenResponse struct {
	ShortURL  string     `json:"short_url"`
	Code      string     `json:"code"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (h *Handler) ShortenURL(c *gin.Context) {
	// 1. Parse & validate request body
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Decide the short code
	alias := req.CustomAlias
	var code string

	if req.CustomAlias != "" {
		code = alias // user wants e.g. /my-brand
	} else {
		alias = ""
		code = utils.GenerateShortCode(req.URL)
	}

	// 3. Calculate expiry if TTL was provided
	var ttl *time.Duration
	var expiresAt *time.Time
	if req.TTLSeconds != nil {
		d := time.Duration(*req.TTLSeconds) * time.Second
		t := time.Now().Add(d)
		ttl = &d
		expiresAt = &t
	}

	// 4. Save to store
	if err := h.Store.Save(code, req.URL, ttl, alias); err != nil {
		// Handle duplicate alias gracefully
		h.Logger.Error("Saving failed",
			zap.String("url", req.URL),
			zap.Error(err))
		c.JSON(http.StatusConflict, gin.H{"error": "alias already taken"})
		return
	}

	observability.URLsShortened.Inc() // ← track every shorten

	// 5. Respond
	c.JSON(http.StatusCreated, ShortenResponse{
		ShortURL:  "https://localhost:8080/" + code,
		Code:      code,
		ExpiresAt: expiresAt,
	})
}

// ── GET /api/v1/stats/:code ───────────────────────────────────

func (h *Handler) GetStats(c *gin.Context) {
	code := c.Param("code")

	url, err := h.Store.Get(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":         code,
		"original_url": url.OriginalURL,
		"clicks":       url.ClickCount,
		"created_at":   url.CreatedAt,
		"expires_at":   url.ExpiresAt,
	})
}

// ── GET /:code (redirect) ─────────────────────────────────────
// case-aside pattern
func (h *Handler) RedirectURL(c *gin.Context) {
	code := c.Param("code")

	ctx := c.Request.Context()
	cacheKey := "url:" + code

	// ── Step 1: Check Redis cache ─────────────────────────────
	if originalURL, err := h.cacheGet(ctx, cacheKey); err == nil {
		// Cache HIT — redirect immediately, zero DB calls
		h.Logger.Debug("Cache HIT", // ← was log.Printf
			zap.String("code", code),
		)
		observability.CacheHits.Inc()
		go func() { _ = h.Store.IncrementClicks(code) }()
		c.Redirect(http.StatusMovedPermanently, originalURL)
		return
	}

	observability.CacheMisses.Inc()
	// ── Step 2: Cache MISS — query PostgreSQL ─────────────────
	// Real Redis error (not just a miss) — log but don't fail
	// App must still work even if Redis is down

	h.Logger.Debug("Cache MISS — querying DB", // ← was log.Printf
		zap.String("code", code),
	)

	url, err := h.Store.Get(code)
	if err != nil {
		h.Logger.Error("Redirect error", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": "link not found or expired"})
		return
	}

	// ── Step 3: Populate cache for next time ──────────────────
	// Cache TTL logic:
	//   - URL has expiry → cache only until it expires (don't serve stale)
	//   - URL never expires → cache for 1 hour (hot URLs stay warm)
	cacheTTL := 1 * time.Hour
	if url.ExpiresAt != nil {
		timeLeft := time.Until(*url.ExpiresAt)
		if timeLeft <= 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "link has expired"})
			return
		}
		cacheTTL = timeLeft // cache exactly until expiry
	}

	// Non-blocking cache write — never delay the redirect
	h.cacheSet(cacheKey, url.OriginalURL, cacheTTL)

	// ── Step 4: Async click increment ─────────────────────────
	go func() { _ = h.Store.IncrementClicks(code) }()

	observability.RedirectsServed.Inc()
	c.Redirect(http.StatusMovedPermanently, url.OriginalURL)
}

func (h *Handler) DeleteURL(c *gin.Context) {
	code := c.Param("code")

	// 1. Delete from DB
	if err := h.Store.Delete(code); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	// 2. Evict from cache immediately ← critical
	h.cacheDelete("url:" + code)

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) HealthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	health := gin.H{"status": "ok", "db": "up", "cache": "up"}
	statusCode := http.StatusOK

	if err := h.Store.Ping(); err != nil {
		health["status"] = "degraded"
		health["db"] = "down"
		statusCode = http.StatusServiceUnavailable
	}

	if h.Cache == nil {
		health["cache"] = "disabled"
	} else if err := h.Cache.Ping(ctx); err != nil {
		health["cache"] = "down" // degraded but not fatal
	}

	c.JSON(statusCode, health)
}

// ── Helper: Cache GET with error handling ───────────────────
func (h *Handler) cacheGet(ctx context.Context, key string) (string, error) {
	if h.Cache == nil {
		return "", cache.ErrCacheMiss // no cache — treat as miss, not error
	}

	val, err := h.Cache.Get(ctx, key)
	if err != nil {
		if !errors.Is(err, cache.ErrCacheMiss) {
			// Real Redis error — log it but don't fail the request
			h.Logger.Warn("Redis GET error, falling back to DB",
				zap.String("key", key),
				zap.Error(err),
			)
		}
		return "", cache.ErrCacheMiss // always fall through to DB
	}
	return val, nil
}

// ── Helper: Cache SET with error handling ───────────────────
func (h *Handler) cacheSet(key, value string, ttl time.Duration) {
	if h.Cache == nil {
		return // no cache — skip silently
	}

	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := h.Cache.Set(cacheCtx, key, value, ttl); err != nil {
			// Log but never crash — cache is optional infrastructure
			h.Logger.Warn("Redis SET error (non-fatal)",
				zap.String("key", key),
				zap.Error(err),
			)
		}
	}()
}

// ── Helper: Cache DELETE with error handling ───────────────
func (h *Handler) cacheDelete(key string) {
	if h.Cache == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := h.Cache.Delete(ctx, key); err != nil {
		// Log but don't fail — DB delete already succeeded
		h.Logger.Warn("Redis DELETE error (non-fatal)",
			zap.String("key", key),
			zap.Error(err),
		)
	}
}
