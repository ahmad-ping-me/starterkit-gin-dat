package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ahmad-ping-me/starterkit-gin-dat/pkg/logger"
	"github.com/redis/go-redis/v9"
)

var _ CacheServicer = (*CacheService)(nil)

// CacheService stores values in Redis. Every key is prefixed with the
// configured REDIS_PREFIX, the same way Laravel prefixes cache keys.
type CacheService struct {
	client redis.Cmdable
	prefix string
}

// NewCacheService creates a CacheService.
// Usage: cache.NewCacheService(adapter.GetClient(), cfg.Redis.Prefix)
func NewCacheService(client redis.Cmdable, prefix string) *CacheService {
	return &CacheService{client: client, prefix: prefix}
}

// key returns the prefixed Redis key.
func (s *CacheService) key(k string) string {
	return s.prefix + k
}

// Get returns the raw string value, or ErrCacheMiss.
func (s *CacheService) Get(ctx context.Context, key string) (string, error) {
	val, err := s.client.Get(ctx, s.key(key)).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrCacheMiss
	}
	if err != nil {
		logger.Errorf("cache get failed: key=%s: %v", key, err)
		return "", fmt.Errorf("failed to get cache key %q: %w", key, err)
	}
	return val, nil
}

// Set stores a value. ttl <= 0 keeps the key without expiry.
func (s *CacheService) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if ttl < 0 {
		ttl = 0
	}
	if err := s.client.Set(ctx, s.key(key), value, ttl).Err(); err != nil {
		logger.Errorf("cache set failed: key=%s: %v", key, err)
		return fmt.Errorf("failed to set cache key %q: %w", key, err)
	}
	return nil
}

// GetJSON decodes a JSON value into dest, or returns ErrCacheMiss.
func (s *CacheService) GetJSON(ctx context.Context, key string, dest any) error {
	val, err := s.Get(ctx, key)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(val), dest); err != nil {
		logger.Errorf("cache decode failed: key=%s: %v", key, err)
		return fmt.Errorf("failed to decode cache key %q: %w", key, err)
	}
	return nil
}

// SetJSON encodes value as JSON and stores it.
func (s *CacheService) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		logger.Errorf("cache encode failed: key=%s: %v", key, err)
		return fmt.Errorf("failed to encode cache key %q: %w", key, err)
	}
	return s.Set(ctx, key, data, ttl)
}

// Delete removes one or more keys. Missing keys are ignored.
func (s *CacheService) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	prefixed := make([]string, len(keys))
	for i, k := range keys {
		prefixed[i] = s.key(k)
	}
	if err := s.client.Del(ctx, prefixed...).Err(); err != nil {
		logger.Errorf("cache delete failed: keys=%v: %v", keys, err)
		return fmt.Errorf("failed to delete cache keys: %w", err)
	}
	return nil
}

// Has reports whether the key exists.
func (s *CacheService) Has(ctx context.Context, key string) (bool, error) {
	n, err := s.client.Exists(ctx, s.key(key)).Result()
	if err != nil {
		logger.Errorf("cache exists failed: key=%s: %v", key, err)
		return false, fmt.Errorf("failed to check cache key %q: %w", key, err)
	}
	return n > 0, nil
}

// Remember returns the cached JSON value in dest. On a miss it calls fn,
// caches the result for ttl and decodes it into dest. Errors from fn are
// returned unchanged and nothing is cached.
func (s *CacheService) Remember(ctx context.Context, key string, ttl time.Duration, dest any, fn func() (any, error)) error {
	err := s.GetJSON(ctx, key, dest)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrCacheMiss) {
		return err
	}

	value, err := fn()
	if err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		logger.Errorf("cache encode failed: key=%s: %v", key, err)
		return fmt.Errorf("failed to encode cache key %q: %w", key, err)
	}
	if err := s.Set(ctx, key, data, ttl); err != nil {
		return err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to decode cache key %q: %w", key, err)
	}
	return nil
}
