package services

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// HealthService checks the liveness of external dependencies.
type HealthService interface {
	CheckRedis(ctx context.Context) error
}

type healthService struct {
	redis *redis.Client
}

// NewHealthService constructs a HealthService with a live Redis client.
func NewHealthService(client *redis.Client) HealthService {
	return &healthService{redis: client}
}

// CheckRedis pings Redis and returns an error if the connection is unhealthy.
func (s *healthService) CheckRedis(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := s.redis.Ping(pingCtx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}
	return nil
}
