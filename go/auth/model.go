package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is what we embed inside the JWT token.
// UserID is all we need — fetch fresh user data from DB when needed.
type Claims struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}
