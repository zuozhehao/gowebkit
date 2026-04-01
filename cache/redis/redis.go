package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// Redis is a Redis client wrapper.
type Redis struct {
	*goredis.Client
}

// New creates a Redis client from dsn and verifies connectivity.
func New(ctx context.Context, dsn string) (*Redis, error) {
	opt, err := goredis.ParseURL(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse redis dsn: %w", err)
	}

	client := goredis.NewClient(opt)

	if err = client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return &Redis{Client: client}, nil
}

// Close closes the underlying Redis client.
func (r *Redis) Close() error {
	if r == nil || r.Client == nil {
		return nil
	}

	if err := r.Client.Close(); err != nil {
		return fmt.Errorf("close redis: %w", err)
	}

	return nil
}
