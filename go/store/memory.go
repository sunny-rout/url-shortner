package store

import (
	"errors"
	"sync"
)

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]string // shortCode → originalURL
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

func (s *MemoryStore) Save(shortCode, originalURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[shortCode] = originalURL
}

func (s *MemoryStore) Get(shortCode string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.data[shortCode]
	return url, ok
}

func (s *MemoryStore) Delete(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[code]; !exists {
		return errors.New("url not found")
	}

	delete(s.data, code) // built-in Go map delete
	return nil
}
