package store

import "time"

type URLStore interface {
	Save(code, originalURL string, ttl *time.Duration) error
	Get(code string) (*URL, error)
	IncrementClicks(code string) error
}
