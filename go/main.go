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
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sunny-rout/url-shortner/go/auth"
	"github.com/sunny-rout/url-shortner/go/cache"
	"github.com/sunny-rout/url-shortner/go/config"
	"github.com/sunny-rout/url-shortner/go/handlers"
	"github.com/sunny-rout/url-shortner/go/middleware"
	"github.com/sunny-rout/url-shortner/go/observability"
	"github.com/sunny-rout/url-shortner/go/store"
	"go.uber.org/zap"
)

func main() {

	// 1. Load config from environment

	_ = godotenv.Load() // ignore error if .env not found, we can still read from actual env vars
	cfg := config.Load()

	// ── 1. Logger — must be first, everything else uses it
	if err := observability.InitLogger(os.Getenv("ENV")); err != nil {
		log.Fatalf("❌ Logger init failed: %v", err)
	}
	defer observability.Sync() // flush logs on shutdown
	logger := observability.Log

	// 2. Initialize database connection pool
	db, err := store.NewDB(cfg)
	if err != nil {
		logger.Fatal("❌ Could not initialize database", zap.Error(err))
	}

	// ── Pass same *DB to every store — they share one pool
	var urlStore store.URLStorer
	urlStore = store.NewURLStore(db)
	var userStore store.UserStorer
	userStore = store.NewUserStore(db)

	// ── Redis cache ───────────────────────────────────────────
	var redisCache cache.Cacher
	redisCache = cache.NewCache(cfg, logger)

	// Auth
	jwtManager := auth.NewJWTManager(
		cfg.JWTAccessSecret,
		cfg.JWTRefreshSecret,
		cfg.JWTAccessTTL,
		cfg.JWTRefreshTTL,
	)

	// ── Wire handlers
	urlHandler := handlers.NewHandler(urlStore, redisCache, cfg.BaseURL, logger)
	authHandler := handlers.NewAuthHandler(userStore, jwtManager, cfg.JWTRefreshTTL)

	// Create limiters — one per route group
	ipStrictLimiter   := middleware.NewStrictLimiter()   // POST /shorten
	ipStandardLimiter := middleware.NewStandardLimiter() // general API
	ipLenientLimiter  := middleware.NewLenientLimiter()  // GET redirects
	userLimiter       := middleware.NewUserRateLimiter(5, 10) // per user after auth

	r := gin.New() // gin.New() instead of gin.Default() — we add our own middleware
	//r := gin.Default()
	//r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(logger)) // structured request logging
	r.Use(middleware.MetricsMiddleware())

	// URL routes — protected
	api := r.Group("/api/v1")
	api.Use(ipStandardLimiter.Middleware())
	api.Use(middleware.RequireAuth(jwtManager))
	api.Use(userLimiter.Middleware())
	{
		api.POST("/shorten", urlHandler.ShortenURL)
		api.GET("/state/:code", urlHandler.GetStats)
		api.DELETE("/urls/:code", urlHandler.DeleteURL)
	}

	// Auth routes — public
	authRoutes := r.Group("/api/v1/auth")
	authRoutes.Use(ipStrictLimiter.Middleware())
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/refresh", authHandler.Refresh)
		authRoutes.POST("/logout", authHandler.Logout)
	}

	// Redirect route
	r.GET("/:code", ipLenientLimiter.Middleware(), urlHandler.RedirectURL)

	// Redirect route
	r.GET("/health", urlHandler.HealthCheck)

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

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
		logger.Info("🚀 Server running on", zap.String("url", cfg.BaseURL))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("❌ Server error", zap.Error(err))
		}
	}()

	// Block until CTRL+C or docker stop
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info("⏳ Shutting down...", zap.String("signal", sig.String()))

	// Step 1: Stop accepting new HTTP requests (10s grace period)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Warn("⚠️  HTTP shutdown error", zap.Error(err))
	}
	logger.Info("✅ HTTP server stopped")

	if redisCache != nil {
		if err := redisCache.Close(); err != nil {
			logger.Warn("⚠️  Redis close error", zap.Error(err))
		}
		logger.Info("✅ Redis closed")
	}

	// Step 2: NOW close DB — after all requests are done
	if err := db.Close(); err != nil {
		logger.Warn("⚠️  DB close error", zap.Error(err))
	}
	logger.Info("✅ Database connection closed")

	logger.Info("👋 Shutdown complete")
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
