package mocks

import (
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/sunny-rout/url-shortner/go/store"
)

type MockURLStore struct {
	mock.Mock
}

func (m *MockURLStore) Save(code, originalURL string, ttl *time.Duration, customAlias string) error {
	args := m.Called(code, originalURL, ttl, customAlias)
	return args.Error(0)
}

func (m *MockURLStore) Get(code string) (*store.URL, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*store.URL), args.Error(1)
}

func (m *MockURLStore) Delete(code string) error {
	args := m.Called(code)
	return args.Error(0)
}

func (m *MockURLStore) IncrementClicks(code string) error {
	args := m.Called(code)
	return args.Error(0)
}

func (m *MockURLStore) Ping() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockURLStore) Close() error {
	args := m.Called()
	return args.Error(0)
}

// Compile-time check — MockURLStore must satisfy URLStorer
var _ store.URLStorer = (*MockURLStore)(nil)
