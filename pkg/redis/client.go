package redis

import (
	"context"
	"fmt"
	"time"

	"kong-custom-plugin/internal/config"

	"github.com/redis/go-redis/v9"
)

// Client wraps Redis client with Kong plugin specific functionality
type Client struct {
	rdb *redis.Client
	ctx context.Context
}

// New creates a new Redis client instance
func New(cfg config.ReadisConfig) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx := context.Background()

	// Test connection
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Client{
		rdb: rdb,
		ctx: ctx,
	}, nil
}

// Set stores a key-value pair with optional expiration
func (c *Client) Set(key, value string, expiration time.Duration) error {
	return c.rdb.Set(c.ctx, key, value, expiration).Err()
}

// Get retrieves a value by key
func (c *Client) Get(key string) (string, error) {
	return c.rdb.Get(c.ctx, key).Result()
}

// Exists checks if a key exists
func (c *Client) Exists(key string) (bool, error) {
	count, err := c.rdb.Exists(c.ctx, key).Result()
	return count > 0, err
}

// Delete removes a key
func (c *Client) Delete(key string) error {
	return c.rdb.Del(c.ctx, key).Err()
}

// Increment increments a counter
func (c *Client) Increment(key string) (int64, error) {
	return c.rdb.Incr(c.ctx, key).Result()
}

// SetWithExpiry sets a key with expiration time
func (c *Client) SetWithExpiry(key, value string, seconds int) error {
	return c.rdb.Set(c.ctx, key, value, time.Duration(seconds)*time.Second).Err()
}

// GetTTL gets the time to live for a key
func (c *Client) GetTTL(key string) (time.Duration, error) {
	return c.rdb.TTL(c.ctx, key).Result()
}

// Close closes the Redis connection
func (c *Client) Close() error {
	return c.rdb.Close()
}

// Health checks Redis connection health
func (c *Client) Health() error {
	_, err := c.rdb.Ping(c.ctx).Result()
	return err
}
