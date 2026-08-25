// Package redis provides the shared Redis client used for caching and, in
// Phase 1, lightweight background-job queueing (08-system-design.md §7).
package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// New parses a redis:// URL, connects, and verifies the connection.
func New(ctx context.Context, redisURL string) (*redis.Client, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(opt)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}
