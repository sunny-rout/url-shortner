package store

import "time"

type URLStorer interface {
	Save(code, originalURL string, ttl *time.Duration, customAlias string) error
	Get(code string) (*URL, error)
	Delete(code string) error
	IncrementClicks(code string) error
	Ping() error
	Close() error
}
