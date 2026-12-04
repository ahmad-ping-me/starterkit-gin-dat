package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// Redis scheme values (same as Laravel's REDIS_SCHEME).
const (
	RedisSchemeTCP = "tcp"
	RedisSchemeTLS = "tls"
)

// Redis defaults, matching Laravel's config/database.php.
const (
	defaultRedisHost = "127.0.0.1"
	defaultRedisPort = "6379"
	maxRedisDB       = 15
)

// RedisConfiguration holds Redis connection settings, read from the
// Laravel-style REDIS_* environment variables.
type RedisConfiguration struct {
	Prefix   string // REDIS_PREFIX, prepended to every cache key
	Host     string // REDIS_HOST
	Port     string // REDIS_PORT
	Password string // REDIS_PASSWORD; never log this value
	DB       int    // REDIS_DB (0-15)
	Scheme   string // REDIS_SCHEME: tcp or tls
}

// Addr returns the Redis address as host:port.
func (r RedisConfiguration) Addr() string {
	return net.JoinHostPort(r.Host, r.Port)
}

// UseTLS reports whether the connection must use TLS.
func (r RedisConfiguration) UseTLS() bool {
	return r.Scheme == RedisSchemeTLS
}

// ParseRedisConfig builds and validates RedisConfiguration using the given
// lookup function (viper.GetString in production, a map in tests).
// Empty values fall back to Laravel defaults: 127.0.0.1:6379, DB 0, scheme tcp.
func ParseRedisConfig(get func(key string) string) (RedisConfiguration, error) {
	cfg := RedisConfiguration{
		Prefix:   get("REDIS_PREFIX"),
		Host:     strings.TrimSpace(get("REDIS_HOST")),
		Port:     strings.TrimSpace(get("REDIS_PORT")),
		Password: get("REDIS_PASSWORD"),
		Scheme:   strings.ToLower(strings.TrimSpace(get("REDIS_SCHEME"))),
	}
	if cfg.Host == "" {
		cfg.Host = defaultRedisHost
	}
	if cfg.Port == "" {
		cfg.Port = defaultRedisPort
	}
	if cfg.Scheme == "" {
		cfg.Scheme = RedisSchemeTCP
	}

	if cfg.Scheme != RedisSchemeTCP && cfg.Scheme != RedisSchemeTLS {
		return cfg, fmt.Errorf("REDIS_SCHEME must be %q or %q, got %q", RedisSchemeTCP, RedisSchemeTLS, cfg.Scheme)
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return cfg, fmt.Errorf("REDIS_PORT must be a number between 1 and 65535, got %q", cfg.Port)
	}

	rawDB := strings.TrimSpace(get("REDIS_DB"))
	if rawDB != "" {
		db, err := strconv.Atoi(rawDB)
		if err != nil || db < 0 || db > maxRedisDB {
			return cfg, fmt.Errorf("REDIS_DB must be an integer between 0 and %d, got %q", maxRedisDB, rawDB)
		}
		cfg.DB = db
	}
	return cfg, nil
}
