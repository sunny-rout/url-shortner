package store

import "time"

type URLStore interface {
	Save(code, originalURL string, ttl *time.Duration) error
	Get(code string) (*URL, error)
	Delete(code string) error
	IncrementClicks(code string) error
	Ping() error
	Close() error
}
