// Package cache provides a key/value cache service backed by Redis.
package cache

import (
	"context"
	"errors"
	"time"
)

// ErrCacheMiss is returned when a key does not exist in the cache.
var ErrCacheMiss = errors.New("cache: key not found")

// CacheServicer is the interface consumed by other services.
// *CacheService implements this interface; tests can supply a mock.
type CacheServicer interface {
	// Get returns the raw string value, or ErrCacheMiss.
	Get(ctx context.Context, key string) (string, error)
	// Set stores a value. ttl <= 0 keeps the key without expiry.
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	// GetJSON decodes a JSON value into dest, or returns ErrCacheMiss.
	GetJSON(ctx context.Context, key string, dest any) error
	// SetJSON encodes value as JSON and stores it.
	SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error
	// Delete removes one or more keys. Missing keys are ignored.
	Delete(ctx context.Context, keys ...string) error
	// Has reports whether the key exists.
	Has(ctx context.Context, key string) (bool, error)
	// Remember returns the cached JSON value in dest, or calls fn, caches its
	// result for ttl and decodes it into dest (like Laravel's Cache::remember).
	Remember(ctx context.Context, key string, ttl time.Duration, dest any, fn func() (any, error)) error
}
