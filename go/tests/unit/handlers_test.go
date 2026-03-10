package unit

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/sunny-rout/url-shortner/go/cache"
	"github.com/sunny-rout/url-shortner/go/handlers"
	"github.com/sunny-rout/url-shortner/go/store"
	"github.com/sunny-rout/url-shortner/go/tests/mocks" // ← our mocks folder
	"go.uber.org/zap"
)

// ── Helpers ───────────────────────────────────────────────────

func newTestHandler(urlStore *mocks.MockURLStore, cacher *mocks.MockCacher) *handlers.Handler {
	logger, _ := zap.NewDevelopment()
	return handlers.NewHandler(urlStore, cacher, "https://localhost:8080", logger)
}

func newTestContext(method, path, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, w
}

// ── ShortenURL ────────────────────────────────────────────────

func TestShortenURL(t *testing.T) {
	t.Run("successfully shortens a url", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		urlStore.On("Save",
			mock.AnythingOfType("string"),
			"https://google.com",
			(*time.Duration)(nil),
			"",
		).Return(nil)

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("POST", "/api/v1/shorten",
			`{"url": "https://google.com"}`)

		h.ShortenURL(c)

		assert.Equal(t, http.StatusCreated, w.Code)

		var resp map[string]interface{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Contains(t, resp["short_url"], "https://localhost:8080/")
		assert.NotEmpty(t, resp["code"])
		urlStore.AssertExpectations(t)
	})

	t.Run("returns 400 for invalid url", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("POST", "/api/v1/shorten",
			`{"url": "not-a-valid-url"}`)

		h.ShortenURL(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		urlStore.AssertNotCalled(t, "Save")
	})

	t.Run("returns 400 for missing url field", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("POST", "/api/v1/shorten", `{}`)

		h.ShortenURL(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		urlStore.AssertNotCalled(t, "Save")
	})

	t.Run("returns 409 when alias already taken", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		urlStore.On("Save",
			"mygoog",
			"https://google.com",
			(*time.Duration)(nil),
			"mygoog",
		).Return(errors.New("alias already taken"))

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("POST", "/api/v1/shorten",
			`{"url": "https://google.com", "custom_alias": "mygoog"}`)

		h.ShortenURL(c)

		assert.Equal(t, http.StatusConflict, w.Code)
	})
}

// ── RedirectURL ───────────────────────────────────────────────

func TestRedirectURL(t *testing.T) {
	t.Run("redirects on cache hit", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		cacher.On("Get", mock.Anything, "url:abc123").
			Return("https://google.com", nil)

		urlStore.On("IncrementClicks", "abc123").Return(nil)

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("GET", "/abc123", "")
		c.Params = gin.Params{{Key: "code", Value: "abc123"}}

		h.RedirectURL(c)

		assert.Equal(t, http.StatusMovedPermanently, w.Code)
		assert.Equal(t, "https://google.com", w.Header().Get("Location"))
		urlStore.AssertNotCalled(t, "Get") // DB must NOT be hit
	})

	t.Run("falls back to db on cache miss", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		cacher.On("Get", mock.Anything, "url:abc123").
			Return("", cache.ErrCacheMiss)

		urlStore.On("Get", "abc123").Return(&store.URL{
			ShortCode:   "abc123",
			OriginalURL: "https://google.com",
		}, nil)

		cacher.On("Set",
			mock.Anything,
			"url:abc123",
			"https://google.com",
			mock.AnythingOfType("time.Duration"),
		).Return(nil)

		urlStore.On("IncrementClicks", "abc123").Return(nil)

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("GET", "/abc123", "")
		c.Params = gin.Params{{Key: "code", Value: "abc123"}}

		h.RedirectURL(c)

		assert.Equal(t, http.StatusMovedPermanently, w.Code)
		assert.Equal(t, "https://google.com", w.Header().Get("Location"))
		urlStore.AssertCalled(t, "Get", "abc123") // DB WAS hit
	})

	t.Run("returns 404 for unknown code", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		cacher.On("Get", mock.Anything, "url:unknown").
			Return("", cache.ErrCacheMiss)

		urlStore.On("Get", "unknown").
			Return(nil, errors.New("url not found"))

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("GET", "/unknown", "")
		c.Params = gin.Params{{Key: "code", Value: "unknown"}}

		h.RedirectURL(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("still redirects when redis is down", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		// Redis returns a real error (not just a miss)
		cacher.On("Get", mock.Anything, "url:abc123").
			Return("", errors.New("connection refused"))

		urlStore.On("Get", "abc123").Return(&store.URL{
			ShortCode:   "abc123",
			OriginalURL: "https://google.com",
		}, nil)

		cacher.On("Set", mock.Anything, mock.Anything,
			mock.Anything, mock.Anything).Return(nil)

		urlStore.On("IncrementClicks", "abc123").Return(nil)

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("GET", "/abc123", "")
		c.Params = gin.Params{{Key: "code", Value: "abc123"}}

		h.RedirectURL(c)

		// Must still redirect even with Redis down
		assert.Equal(t, http.StatusMovedPermanently, w.Code)
	})
}

// ── DeleteURL ─────────────────────────────────────────────────

func TestDeleteURL(t *testing.T) {
	t.Run("deletes successfully", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		urlStore.On("Delete", "abc123").Return(nil)
		cacher.On("Delete", mock.Anything, "url:abc123").Return(nil)

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("DELETE", "/api/v1/urls/abc123", "")
		c.Params = gin.Params{{Key: "code", Value: "abc123"}}

		h.DeleteURL(c)

		assert.Equal(t, http.StatusOK, w.Code)
		urlStore.AssertExpectations(t)
		cacher.AssertExpectations(t)
	})

	t.Run("returns 404 for unknown code", func(t *testing.T) {
		urlStore := &mocks.MockURLStore{}
		cacher := &mocks.MockCacher{}

		urlStore.On("Delete", "unknown").
			Return(errors.New("url not found"))

		h := newTestHandler(urlStore, cacher)
		c, w := newTestContext("DELETE", "/api/v1/urls/unknown", "")
		c.Params = gin.Params{{Key: "code", Value: "unknown"}}

		h.DeleteURL(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		cacher.AssertNotCalled(t, "Delete") // cache NOT touched if DB failed
	})
}
