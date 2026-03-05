package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sunny-rout/url-shortner/go/store"
	"github.com/sunny-rout/url-shortner/go/utils"
)

// Handler holds dependencies — store, cache, config, etc.
// This is called "dependency injection" — we pass deps in,
// not hardcode them. Makes testing easy.
type Handler struct {
	Store store.URLStore // interface, not a concrete type
}

func NewHandler(s store.URLStore) *Handler {
	return &Handler{Store: s}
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
	code := utils.GenerateShortCode(req.URL)
	if req.CustomAlias != "" {
		code = req.CustomAlias // user wants e.g. /my-brand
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
	if err := h.Store.Save(code, req.URL, ttl); err != nil {
		// Handle duplicate alias gracefully
		c.JSON(http.StatusConflict, gin.H{"error": "alias already taken"})
		return
	}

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

func (h *Handler) RedirectURL(c *gin.Context) {
	code := c.Param("code")

	url, err := h.Store.Get(code)
	if err != nil {
		log.Printf("Redirect error: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "link not found or expired"})
		return
	}

	// Async click tracking — doesn't block the redirect
	go h.Store.IncrementClicks(code)

	c.Redirect(http.StatusMovedPermanently, url.OriginalURL)
}
