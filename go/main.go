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
	"github.com/sunny-rout/url-shortner/go/auth"
	"github.com/sunny-rout/url-shortner/go/cache"
	"github.com/sunny-rout/url-shortner/go/config"
	"github.com/sunny-rout/url-shortner/go/handlers"
	"github.com/sunny-rout/url-shortner/go/middleware"
	"github.com/sunny-rout/url-shortner/go/store"
)

func main() {

	// 1. Load config from environment

	_ = godotenv.Load() // ignore error if .env not found, we can still read from actual env vars
	cfg := config.Load()

	// 2. Initialize database connection pool
	db, err := store.NewDB(cfg)
	if err != nil {
		log.Fatalf("❌ Could not initialize database: %v", err)
	}

	// ── Pass same *DB to every store — they share one pool
	var urlStore store.URLStorer
	urlStore = store.NewURLStore(db)
	userStore := store.NewUserStore(db)

	// ── Redis cache ───────────────────────────────────────────
	redisCache := cache.NewCache(cfg)

	// Auth
	jwtManager := auth.NewJWTManager(
		cfg.JWTAccessSecret,
		cfg.JWTRefreshSecret,
		cfg.JWTAccessTTL,
		cfg.JWTRefreshTTL,
	)

	// ── Wire handlers
	handler := handlers.NewHandler(urlStore, redisCache, cfg.BaseURL)
	authHandler := handlers.NewAuthHandler(userStore, jwtManager, cfg.JWTRefreshTTL)

	r := gin.New() // gin.New() instead of gin.Default() — we add our own middleware
	//r := gin.Default()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// URL routes — protected
	api := r.Group("/api/v1")
	api.Use(middleware.RequireAuth(jwtManager))
	{
		api.POST("/shorten", handler.ShortenURL)
		api.GET("/state/:code", handler.GetStats)
		api.DELETE("/urls/:code", handler.DeleteURL)
	}

	// Auth routes — public
	authRoutes := r.Group("/api/v1/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/refresh", authHandler.Refresh)
		authRoutes.POST("/logout", authHandler.Logout)
	}

	// Redirect route
	r.GET("/:code", handler.RedirectURL)

	// Redirect route
	r.GET("/health", handler.HealthCheck)

	// ── 8. Server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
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

	if redisCache != nil {
		if err := redisCache.Close(); err != nil {
			log.Printf("⚠️  Redis close error: %v", err)
		}
		log.Println("✅ Redis closed")
	}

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
