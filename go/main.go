package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sunny-rout/url-shortner/go/cache"
	"github.com/sunny-rout/url-shortner/go/config"
	"github.com/sunny-rout/url-shortner/go/handlers"
	"github.com/sunny-rout/url-shortner/go/store"
)

func main() {

	// 1. Load config from environment

	godotenv.Load() // ignore error if .env not found, we can still read from actual env vars
	cfg := config.Load()

	// 2. Initialize database connection pool
	db, err := store.NewPostgresStore(cfg)
	if err != nil {
		log.Fatalf("❌ Could not initialize database: %v", err)
	}

	// ── Redis cache ───────────────────────────────────────────
	redisCache, err := cache.NewRedisCache(cfg)
	if err != nil {
		// ⚠️ Redis failure should NOT crash the app
		// Log the warning and continue — app works without cache,
		// just slower (every request hits the DB)
		log.Printf("⚠️  Redis unavailable, running without cache: %v", err)
		redisCache = nil
	}

	// ── Wire handlers
	handler := handlers.NewHandler(db, redisCache, cfg.BaseURL)

	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/shorten", handler.ShortenURL)
		api.GET("/state/:code", handler.GetStats)
		api.DELETE("/urls/:code", handler.DeleteURL)
	}

	// Redirect route
	r.GET("/:code", handler.RedirectURL)

	// Redirect route
	r.GET("/health", handler.HealthCheck)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Start server in background
	go func() {
		log.Printf("🚀 Server running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Block until CTRL+C or docker stop
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("⏳ Shutting down...")

	// Step 1: Stop accepting new HTTP requests (10s grace period)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("⚠️  HTTP shutdown error: %v", err)
	}
	log.Println("✅ HTTP server stopped")

	// Step 2: NOW close DB — after all requests are done
	if err := db.Close(); err != nil {
		log.Printf("⚠️  DB close error: %v", err)
	}
	log.Println("✅ Database connection closed")

	log.Println("👋 Shutdown complete")
}

/*
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	shortCode := utils.GenerateShortCode(body.URL)
	db.Save(shortCode, body.URL)

	json.NewEncoder(w).Encode(map[string]string{
		"short_url": "http://localhost:8080/" + shortCode,
	})
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := strings.TrimPrefix(r.URL.Path, "/")

	if url, ok := db.Get(shortCode); ok {
		http.Redirect(w, r, url, http.StatusMovedPermanently)
		return
	}
	http.NotFound(w, r)
}
*/
