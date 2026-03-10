package middleware

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// visitor holds the limiter and when we last saw this IP.
// lastSeen lets us clean up IPs that haven't visited in a while.
type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type IPRateLimiter struct {
	visitors map[string]*visitor
	mu       sync.Mutex
	rate     rate.Limit
	burst    int
}

func NewIPRateLimiter(r rate.Limit, burst int) *IPRateLimiter {
	rl := &IPRateLimiter{
		visitors: make(map[string]*visitor),
		rate:     r,
		burst:    burst,
	}

	// Background goroutine — cleans up IPs not seen in 3 minutes
	// Runs every minute so the map never grows unbounded
	go rl.cleanupLoop()
	return rl
}

func (rl *IPRateLimiter) getVisitor(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[ip]
	if !exists {
		limiter := rate.NewLimiter(rl.rate, rl.burst)
		rl.visitors[ip] = &visitor{limiter: limiter, lastSeen: time.Now()}
		return limiter
	}

	v.lastSeen = time.Now() // update last seen on every visit
	return v.limiter
}

func (rl *IPRateLimiter) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			// Remove IPs not seen in last 3 minutes
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *IPRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := rl.getVisitor(ip)

		// Tokens available right now — tells us remaining requests
		remaining := limiter.Tokens()

		// Always set limit headers — even on successful requests
		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.burst))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(int(math.Max(0, remaining-1))))

		if !limiter.Allow() {
			// Calculate how long until a token is available
			// Reservation gives us exact wait time
			r := limiter.Reserve()
			retryAfter := r.Delay().Seconds()
			r.Cancel() // we're not actually using this reservation

			c.Header("Retry-After", fmt.Sprintf("%.0f", math.Ceil(retryAfter)))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "rate limit exceeded",
				"retry_after": fmt.Sprintf("%.0f seconds", math.Ceil(retryAfter)),
			})
			return
		}

		c.Next()
	}
}

// ── UserRateLimiter ───────────────────────────────────────────

type UserRateLimiter struct {
	users map[int64]*visitor
	mu    sync.Mutex
	rate  rate.Limit
	burst int
}

func NewUserRateLimiter(r rate.Limit, burst int) *UserRateLimiter {
	ul := &UserRateLimiter{
		users: make(map[int64]*visitor),
		rate:  r,
		burst: burst,
	}
	go ul.cleanupLoop()
	return ul
}

func (ul *UserRateLimiter) getUser(userID int64) *rate.Limiter {
	ul.mu.Lock()
	defer ul.mu.Unlock()

	v, exists := ul.users[userID]
	if !exists {
		limiter := rate.NewLimiter(ul.rate, ul.burst)
		ul.users[userID] = &visitor{limiter: limiter, lastSeen: time.Now()}
		return limiter
	}
	v.lastSeen = time.Now()
	return v.limiter
}

func (ul *UserRateLimiter) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		ul.mu.Lock()
		for id, v := range ul.users {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(ul.users, id)
			}
		}
		ul.mu.Unlock()
	}
}

func (ul *UserRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get(UserIDKey)
		if !exists {
			c.Next()
			return
		}

		limiter := ul.getUser(userID.(int64))
		remaining := limiter.Tokens()

		c.Header("X-RateLimit-Limit", strconv.Itoa(ul.burst))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(int(math.Max(0, remaining-1))))

		if !limiter.Allow() {
			r := limiter.Reserve()
			retryAfter := r.Delay().Seconds()
			r.Cancel()

			c.Header("Retry-After", fmt.Sprintf("%.0f", math.Ceil(retryAfter)))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "rate limit exceeded",
				"retry_after": fmt.Sprintf("%.0f seconds", math.Ceil(retryAfter)),
			})
			return
		}
		c.Next()
	}
}

// ── Preset constructors ───────────────────────────────────────

func NewStrictLimiter() *IPRateLimiter   { return NewIPRateLimiter(2, 5) }
func NewStandardLimiter() *IPRateLimiter { return NewIPRateLimiter(10, 20) }
func NewLenientLimiter() *IPRateLimiter  { return NewIPRateLimiter(60, 100) }
