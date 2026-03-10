package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/sunny-rout/url-shortner/go/cache"
)

type MockCacher struct {
	mock.Mock
}

func (m *MockCacher) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockCacher) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCacher) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockCacher) Ping(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockCacher) Close() error {
	args := m.Called()
	return args.Error(0)
}

// Compile-time check — MockCacher must satisfy cache.Cacher
var _ cache.Cacher = (*MockCacher)(nil)
