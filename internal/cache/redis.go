package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"blog-system/config"
	"blog-system/internal/model"

	"github.com/redis/go-redis/v9"
)

// RedisCache wraps the Redis client
type RedisCache struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisCache creates a new Redis cache client
func NewRedisCache(cfg *config.RedisConfig) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     "", // no password
		DB:           0,  // default DB
		DialTimeout:  10 * time.Second,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		PoolSize:     10,
		PoolTimeout:  30 * time.Second,
	})

	ctx := context.Background()

	// Test the connection
	_, err := client.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Successfully connected to Redis")
	return &RedisCache{
		client: client,
		ctx:    ctx,
	}, nil
}

// Close closes the Redis connection
func (r *RedisCache) Close() error {
	return r.client.Close()
}

// GetPost retrieves a post from cache
func (r *RedisCache) GetPost(id int) (*model.Post, error) {
	key := fmt.Sprintf("post:%d", id)
	
	val, err := r.client.Get(r.ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get post from cache: %w", err)
	}

	var post model.Post
	if err := json.Unmarshal([]byte(val), &post); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached post: %w", err)
	}

	return &post, nil
}

// SetPost stores a post in cache with TTL
func (r *RedisCache) SetPost(post *model.Post) error {
	key := fmt.Sprintf("post:%d", post.ID)
	
	data, err := json.Marshal(post)
	if err != nil {
		return fmt.Errorf("failed to marshal post for cache: %w", err)
	}

	// Set with 5 minutes TTL as per requirements
	err = r.client.Set(r.ctx, key, data, 5*time.Minute).Err()
	if err != nil {
		return fmt.Errorf("failed to set post in cache: %w", err)
	}

	return nil
}

// DeletePost removes a post from cache (cache invalidation)
func (r *RedisCache) DeletePost(id int) error {
	key := fmt.Sprintf("post:%d", id)
	
	err := r.client.Del(r.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete post from cache: %w", err)
	}

	return nil
}

// SetPostWithTTL stores a post in cache with custom TTL
func (r *RedisCache) SetPostWithTTL(post *model.Post, ttl time.Duration) error {
	key := fmt.Sprintf("post:%d", post.ID)
	
	data, err := json.Marshal(post)
	if err != nil {
		return fmt.Errorf("failed to marshal post for cache: %w", err)
	}

	err = r.client.Set(r.ctx, key, data, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set post in cache: %w", err)
	}

	return nil
}

// Exists checks if a post exists in cache
func (r *RedisCache) Exists(id int) (bool, error) {
	key := fmt.Sprintf("post:%d", id)
	
	result, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check post existence in cache: %w", err)
	}

	return result > 0, nil
}

// GetTTL returns the remaining TTL for a cached post
func (r *RedisCache) GetTTL(id int) (time.Duration, error) {
	key := fmt.Sprintf("post:%d", id)
	
	ttl, err := r.client.TTL(r.ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL for cached post: %w", err)
	}

	return ttl, nil
}

// FlushAll clears all cached data (useful for testing)
func (r *RedisCache) FlushAll() error {
	err := r.client.FlushAll(r.ctx).Err()
	if err != nil {
		return fmt.Errorf("failed to flush cache: %w", err)
	}

	return nil
}

// GetStats returns basic Redis statistics
func (r *RedisCache) GetStats() (map[string]string, error) {
	info, err := r.client.Info(r.ctx, "stats").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get Redis stats: %w", err)
	}

	stats := make(map[string]string)
	stats["info"] = info
	
	return stats, nil
}
