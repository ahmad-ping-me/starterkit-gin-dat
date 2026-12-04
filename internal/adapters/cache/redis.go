// Package cache provides the shared Redis connection used by the application.
package cache

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/ahmad-ping-me/starterkit-gin-dat/pkg/config"
	"github.com/ahmad-ping-me/starterkit-gin-dat/pkg/logger"
	"github.com/redis/go-redis/v9"
)

const connectTimeout = 5 * time.Second

// Client is the shared Redis client. Nil until RedisConnection succeeds.
var Client *redis.Client

// RedisConnection opens the Redis connection and verifies it with PING.
// Returns an error when Redis is unreachable so the caller can fail fast.
func RedisConnection(cfg config.RedisConfiguration) error {
	opts := &redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	}
	if cfg.UseTLS() {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: cfg.Host,
		}
	}

	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		logger.Errorf("redis connection error: addr=%s db=%d scheme=%s: %v", cfg.Addr(), cfg.DB, cfg.Scheme, err)
		if closeErr := client.Close(); closeErr != nil {
			logger.Warnf("redis close after failed ping: %v", closeErr)
		}
		return fmt.Errorf("failed to connect to redis at %s: %w", cfg.Addr(), err)
	}

	Client = client
	logger.Infof("redis connected: addr=%s db=%d scheme=%s", cfg.Addr(), cfg.DB, cfg.Scheme)
	return nil
}

// GetClient returns the shared Redis client (nil if not connected).
func GetClient() *redis.Client {
	return Client
}

// Close closes the shared Redis client. Safe to call when not connected.
func Close() error {
	if Client == nil {
		return nil
	}
	if err := Client.Close(); err != nil {
		return fmt.Errorf("failed to close redis client: %w", err)
	}
	Client = nil
	return nil
}
