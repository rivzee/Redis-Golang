package services

import (
	"context"
	"fmt"

	"redis-golang/internal/models"
	"redis-golang/internal/repository"
)

// TrackingService defines the contract for persisting and querying request logs.
type TrackingService interface {
	Record(ctx context.Context, log *models.TrackingLog) error
	GetLogs(ctx context.Context, limit int64) ([]models.TrackingLog, error)
}

type trackingService struct {
	repo repository.TrackingRepository
}

// NewTrackingService constructs a TrackingService backed by a tracking repository.
func NewTrackingService(repo repository.TrackingRepository) TrackingService {
	return &trackingService{repo: repo}
}

// Record writes a tracking log entry to the underlying store.
func (s *trackingService) Record(ctx context.Context, log *models.TrackingLog) error {
	if err := s.repo.Save(ctx, log); err != nil {
		return fmt.Errorf("tracking service: record: %w", err)
	}
	return nil
}

// GetLogs retrieves the most recent `limit` tracking entries.
func (s *trackingService) GetLogs(ctx context.Context, limit int64) ([]models.TrackingLog, error) {
	if limit <= 0 {
		limit = 100
	}
	logs, err := s.repo.FindAll(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("tracking service: get logs: %w", err)
	}
	return logs, nil
}
