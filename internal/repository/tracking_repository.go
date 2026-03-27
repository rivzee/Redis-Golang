package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"redis-golang/internal/models"
)

const (
	trackingStreamKey = "tracking:stream"
	trackingMaxLen    = 10000 // approximate cap on stream length
)

// TrackingRepository defines the contract for persisting request logs.
type TrackingRepository interface {
	Save(ctx context.Context, log *models.TrackingLog) error
	FindAll(ctx context.Context, count int64) ([]models.TrackingLog, error)
}

type trackingRepo struct {
	redis *redis.Client
}

// NewTrackingRepository constructs a Redis Stream-backed TrackingRepository.
func NewTrackingRepository(client *redis.Client) TrackingRepository {
	return &trackingRepo{redis: client}
}

// Save appends a tracking entry to the Redis Stream.
func (r *trackingRepo) Save(ctx context.Context, log *models.TrackingLog) error {
	data, err := json.Marshal(log)
	if err != nil {
		return fmt.Errorf("tracking repository: marshal log: %w", err)
	}

	args := &redis.XAddArgs{
		Stream: trackingStreamKey,
		MaxLen: trackingMaxLen,
		Approx: true,
		Values: map[string]interface{}{
			"payload": string(data),
		},
	}

	if err := r.redis.XAdd(ctx, args).Err(); err != nil {
		return fmt.Errorf("tracking repository: xadd: %w", err)
	}
	return nil
}

// FindAll retrieves the most recent `count` entries from the stream.
func (r *trackingRepo) FindAll(ctx context.Context, count int64) ([]models.TrackingLog, error) {
	entries, err := r.redis.XRevRangeN(ctx, trackingStreamKey, "+", "-", count).Result()
	if err != nil {
		return nil, fmt.Errorf("tracking repository: xrevrange: %w", err)
	}

	logs := make([]models.TrackingLog, 0, len(entries))
	for _, entry := range entries {
		payload, ok := entry.Values["payload"].(string)
		if !ok {
			continue
		}
		var tl models.TrackingLog
		if err := json.Unmarshal([]byte(payload), &tl); err != nil {
			continue
		}
		logs = append(logs, tl)
	}
	return logs, nil
}
