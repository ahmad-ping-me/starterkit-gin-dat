package config_test

import (
	"testing"

	"github.com/ahmad-ping-me/starterkit-gin-dat/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lookup(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

func TestParseRedisConfig_defaults(t *testing.T) {
	cfg, err := config.ParseRedisConfig(lookup(nil))
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.Equal(t, "6379", cfg.Port)
	assert.Equal(t, 0, cfg.DB)
	assert.Equal(t, config.RedisSchemeTCP, cfg.Scheme)
	assert.Equal(t, "", cfg.Prefix)
	assert.Equal(t, "127.0.0.1:6379", cfg.Addr())
	assert.False(t, cfg.UseTLS())
}

func TestParseRedisConfig_allValues(t *testing.T) {
	cfg, err := config.ParseRedisConfig(lookup(map[string]string{
		"REDIS_PREFIX":   "starterkit_gin_dat_",
		"REDIS_HOST":     "redis.internal",
		"REDIS_PORT":     "6380",
		"REDIS_PASSWORD": "s3cret",
		"REDIS_DB":       "3",
		"REDIS_SCHEME":   "TLS",
	}))
	require.NoError(t, err)
	assert.Equal(t, "starterkit_gin_dat_", cfg.Prefix)
	assert.Equal(t, "redis.internal:6380", cfg.Addr())
	assert.Equal(t, "s3cret", cfg.Password)
	assert.Equal(t, 3, cfg.DB)
	assert.True(t, cfg.UseTLS())
}

func TestParseRedisConfig_invalid(t *testing.T) {
	cases := map[string]map[string]string{
		"scheme":      {"REDIS_SCHEME": "http"},
		"port text":   {"REDIS_PORT": "abc"},
		"port range":  {"REDIS_PORT": "70000"},
		"db text":     {"REDIS_DB": "one"},
		"db negative": {"REDIS_DB": "-1"},
		"db too high": {"REDIS_DB": "16"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := config.ParseRedisConfig(lookup(env))
			assert.Error(t, err)
		})
	}
}
