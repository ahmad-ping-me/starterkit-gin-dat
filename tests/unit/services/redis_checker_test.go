package services_test

import (
	"context"
	"testing"

	"github.com/ahmad-ping-me/starterkit-gin-dat/internal/app/services"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRedisChecker_ok(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1}) // no retries: keeps "redis down" tests fast
	t.Cleanup(func() { _ = client.Close() })

	status, err := services.RedisChecker{Client: client}.Check(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "ok", status)
}

func TestRedisChecker_pingFails(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1}) // no retries: keeps "redis down" tests fast
	t.Cleanup(func() { _ = client.Close() })
	mr.Close()

	status, err := services.RedisChecker{Client: client}.Check(context.Background())
	assert.Error(t, err)
	assert.Equal(t, "error", status)
}

func TestRedisChecker_notInitialized(t *testing.T) {
	status, err := services.RedisChecker{}.Check(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "error", status)
}
