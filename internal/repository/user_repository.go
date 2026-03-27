package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"redis-golang/internal/models"
)

const (
	userKeyPrefix = "user:"
	userIndexKey  = "users:index"
	userTTL       = 0 // 0 = no expiry
)

// UserRepository defines the contract for user persistence.
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id string) (*models.User, error)
	FindAll(ctx context.Context) ([]models.User, error)
	Delete(ctx context.Context, id string) error
}

type userRepo struct {
	redis *redis.Client
}

// NewUserRepository constructs a Redis-backed UserRepository.
func NewUserRepository(client *redis.Client) UserRepository {
	return &userRepo{redis: client}
}

// userKey returns the Redis key for a specific user.
func userKey(id string) string {
	return fmt.Sprintf("%s%s", userKeyPrefix, id)
}

// Create stores a new user as a Redis hash and adds its ID to the index.
func (r *userRepo) Create(ctx context.Context, user *models.User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("repository: marshal user: %w", err)
	}

	pipe := r.redis.TxPipeline()
	pipe.Set(ctx, userKey(user.ID), data, userTTL*time.Second)
	pipe.SAdd(ctx, userIndexKey, user.ID)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("repository: create user pipeline: %w", err)
	}
	return nil
}

// FindByID retrieves a user by its primary key.
func (r *userRepo) FindByID(ctx context.Context, id string) (*models.User, error) {
	val, err := r.redis.Get(ctx, userKey(id)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: get user: %w", err)
	}

	var user models.User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return nil, fmt.Errorf("repository: unmarshal user: %w", err)
	}
	return &user, nil
}

// FindAll returns all users by iterating over the index set.
func (r *userRepo) FindAll(ctx context.Context) ([]models.User, error) {
	ids, err := r.redis.SMembers(ctx, userIndexKey).Result()
	if err != nil {
		return nil, fmt.Errorf("repository: list user ids: %w", err)
	}

	users := make([]models.User, 0, len(ids))
	for _, id := range ids {
		user, err := r.FindByID(ctx, id)
		if err != nil {
			// Skip stale index entries.
			if errors.Is(err, ErrNotFound) {
				continue
			}
			return nil, err
		}
		users = append(users, *user)
	}
	return users, nil
}

// Delete removes a user and cleans up the index.
func (r *userRepo) Delete(ctx context.Context, id string) error {
	// Confirm existence first.
	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}

	pipe := r.redis.TxPipeline()
	pipe.Del(ctx, userKey(id))
	pipe.SRem(ctx, userIndexKey, id)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("repository: delete user pipeline: %w", err)
	}
	return nil
}
