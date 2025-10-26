package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache wraps the Redis client
type RedisCache struct {
	Client *redis.Client
	ctx    context.Context
}

// ConnectRedis establishes a connection to Redis without authentication
func ConnectRedis(addr string) (*RedisCache, error) {
	return ConnectRedisWithAuth(addr, "")
}

// ConnectRedisWithAuth establishes a connection to Redis with optional authentication
func ConnectRedisWithAuth(addr, password string) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           0, // use default DB
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	ctx := context.Background()

	// Test the connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisCache{
		Client: client,
		ctx:    ctx,
	}, nil
}

// Close closes the Redis connection
func (r *RedisCache) Close() error {
	return r.Client.Close()
}

// GetCachedPrediction retrieves a cached prediction score by key
func (r *RedisCache) GetCachedPrediction(key string) (float64, bool, error) {
	val, err := r.Client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		// Key does not exist
		return 0, false, nil
	} else if err != nil {
		return 0, false, fmt.Errorf("failed to get cached prediction: %w", err)
	}

	var score float64
	if err := json.Unmarshal([]byte(val), &score); err != nil {
		return 0, false, fmt.Errorf("failed to unmarshal cached score: %w", err)
	}

	return score, true, nil
}

// SetCachedPrediction stores a prediction score in cache with TTL
func (r *RedisCache) SetCachedPrediction(key string, score float64, ttl time.Duration) error {
	data, err := json.Marshal(score)
	if err != nil {
		return fmt.Errorf("failed to marshal score: %w", err)
	}

	err = r.Client.Set(r.ctx, key, data, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set cached prediction: %w", err)
	}

	return nil
}

// DeleteCachedPrediction removes a cached prediction
func (r *RedisCache) DeleteCachedPrediction(key string) error {
	err := r.Client.Del(r.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete cached prediction: %w", err)
	}
	return nil
}

// GetCacheStats returns cache statistics
func (r *RedisCache) GetCacheStats() (map[string]interface{}, error) {
	info, err := r.Client.Info(r.ctx, "stats").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get cache stats: %w", err)
	}

	dbSize, err := r.Client.DBSize(r.ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get db size: %w", err)
	}

	stats := map[string]interface{}{
		"db_size": dbSize,
		"info":    info,
	}

	return stats, nil
}

// FlushCache clears all cached data (use with caution)
func (r *RedisCache) FlushCache() error {
	err := r.Client.FlushDB(r.ctx).Err()
	if err != nil {
		return fmt.Errorf("failed to flush cache: %w", err)
	}
	return nil
}

// HealthCheck verifies Redis connectivity
func (r *RedisCache) HealthCheck() error {
	return r.Client.Ping(r.ctx).Err()
}

// IncrementCounter increments a counter (useful for metrics)
func (r *RedisCache) IncrementCounter(key string) error {
	return r.Client.Incr(r.ctx, key).Err()
}

// GetCounter retrieves a counter value
func (r *RedisCache) GetCounter(key string) (int64, error) {
	val, err := r.Client.Get(r.ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return val, err
}

// SetWithExpiry sets a key-value pair with expiration
func (r *RedisCache) SetWithExpiry(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return r.Client.Set(r.ctx, key, data, ttl).Err()
}

// Get retrieves a value by key
func (r *RedisCache) Get(key string, dest interface{}) (bool, error) {
	val, err := r.Client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	} else if err != nil {
		return false, err
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return false, fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return true, nil
}
