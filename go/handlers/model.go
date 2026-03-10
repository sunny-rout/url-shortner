package handlers

import (
	"time"

	"github.com/sunny-rout/url-shortner/go/auth"
	"github.com/sunny-rout/url-shortner/go/cache"
	"github.com/sunny-rout/url-shortner/go/store"
	"go.uber.org/zap"
)

// Handler holds dependencies — store, cache, config, etc.
// This is called "dependency injection" — we pass deps in,
// not hardcode them. Makes testing easy.
type Handler struct {
	Store   store.URLStorer
	Cache   cache.Cacher
	BaseURL string
	Logger  *zap.Logger
}

type AuthHandler struct {
	UserStore  store.UserStorer
	JWTManager *auth.JWTManager
	RefreshTTL time.Duration
}
