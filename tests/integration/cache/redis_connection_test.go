package cache_test

import (
	"context"
	"net"
	"os"
	"testing"

	"github.com/ahmad-ping-me/starterkit-gin-dat/internal/adapters/cache"
	"github.com/ahmad-ping-me/starterkit-gin-dat/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRedisConnection connects to a real Redis and pings it.
// Skip if TEST_REDIS_ADDR is not set. Format: host:port (e.g. localhost:6379).
// Optional: TEST_REDIS_PASSWORD.
func TestRedisConnection(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR not set, skipping redis integration test")
	}
	host, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)

	cfg := config.RedisConfiguration{
		Host:     host,
		Port:     port,
		Password: os.Getenv("TEST_REDIS_PASSWORD"),
		Scheme:   config.RedisSchemeTCP,
	}
	require.NoError(t, cache.RedisConnection(cfg))
	t.Cleanup(func() { assert.NoError(t, cache.Close()) })

	require.NotNil(t, cache.GetClient())
	assert.NoError(t, cache.GetClient().Ping(context.Background()).Err())
}

// TestRedisConnection_unreachable checks the fail-fast path: no server listening.
func TestRedisConnection_unreachable(t *testing.T) {
	cfg := config.RedisConfiguration{Host: "127.0.0.1", Port: "1", Scheme: config.RedisSchemeTCP}
	assert.Error(t, cache.RedisConnection(cfg))
	assert.Nil(t, cache.GetClient())
}
