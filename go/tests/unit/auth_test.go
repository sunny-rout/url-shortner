package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sunny-rout/url-shortner/go/auth" // ← explicit import
)

// ── Password ──────────────────────────────────────────────────

func TestHashPassword(t *testing.T) {
	t.Run("hashes password successfully", func(t *testing.T) {
		hash, err := auth.HashPassword("password123")
		require.NoError(t, err)
		assert.NotEmpty(t, hash)
		assert.NotEqual(t, "password123", hash)
	})

	t.Run("same password produces different hashes", func(t *testing.T) {
		hash1, _ := auth.HashPassword("password123")
		hash2, _ := auth.HashPassword("password123")
		assert.NotEqual(t, hash1, hash2) // bcrypt salts ensure this
	})
}

func TestCheckPassword(t *testing.T) {
	hash, _ := auth.HashPassword("password123")

	t.Run("correct password passes", func(t *testing.T) {
		err := auth.CheckPassword("password123", hash)
		assert.NoError(t, err)
	})

	t.Run("wrong password fails", func(t *testing.T) {
		err := auth.CheckPassword("wrongpassword", hash)
		assert.Error(t, err)
	})

	t.Run("empty password fails", func(t *testing.T) {
		err := auth.CheckPassword("", hash)
		assert.Error(t, err)
	})
}

// ── JWT ───────────────────────────────────────────────────────

// helper — reused across JWT tests
func newTestJWTManager() *auth.JWTManager {
	return auth.NewJWTManager(
		"test-access-secret-32-bytes-long!",
		"test-refresh-secret-32-bytes-xx!",
		15*time.Minute,
		7*24*time.Hour,
	)
}

func TestGenerateAndValidateAccessToken(t *testing.T) {
	manager := newTestJWTManager()

	t.Run("generates valid token", func(t *testing.T) {
		token, err := manager.GenerateAccessToken(1, "test@example.com")
		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("token contains correct claims", func(t *testing.T) {
		token, err := manager.GenerateAccessToken(42, "user@example.com")
		require.NoError(t, err)

		claims, err := manager.ValidateAccessToken(token)
		require.NoError(t, err)
		assert.Equal(t, int64(42), claims.UserID)
		assert.Equal(t, "user@example.com", claims.Email)
	})

	t.Run("tampered token fails validation", func(t *testing.T) {
		token, _ := manager.GenerateAccessToken(1, "test@example.com")
		_, err := manager.ValidateAccessToken(token + "tampered")
		assert.Error(t, err)
	})

	t.Run("refresh token rejected as access token", func(t *testing.T) {
		refreshToken, _ := manager.GenerateRefreshToken(1, "test@example.com")
		_, err := manager.ValidateAccessToken(refreshToken)
		assert.Error(t, err)
	})

	t.Run("expired token fails", func(t *testing.T) {
		expiredManager := auth.NewJWTManager(
			"test-access-secret-32-bytes-long!",
			"test-refresh-secret-32-bytes-xx!",
			-1*time.Second, // already expired
			7*24*time.Hour,
		)
		token, _ := expiredManager.GenerateAccessToken(1, "test@example.com")
		_, err := expiredManager.ValidateAccessToken(token)
		assert.Error(t, err)
	})
}
