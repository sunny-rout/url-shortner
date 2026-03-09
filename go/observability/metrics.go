package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// All metrics registered here — single source of truth
var (
	// How many HTTP requests received, broken down by method + path + status
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	// How long requests take — p50, p95, p99 latencies
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets, // .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
		},
		[]string{"method", "path"},
	)

	// How many URLs have been shortened (ever-increasing counter)
	URLsShortened = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "urls_shortened_total",
			Help: "Total number of URLs shortened",
		},
	)

	// How many redirects served
	RedirectsServed = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "redirects_served_total",
			Help: "Total number of redirects served",
		},
	)

	// Cache hit/miss ratio
	CacheHits = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of Redis cache hits",
		},
	)

	CacheMisses = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of Redis cache misses",
		},
	)
)
