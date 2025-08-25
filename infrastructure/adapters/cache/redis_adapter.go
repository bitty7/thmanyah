package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisAdapter struct {
	client *redis.Client
}

func NewRedisAdapter(addr, password string, db int) (*RedisAdapter, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisAdapter{client: client}, nil
}

func (r *RedisAdapter) Get(ctx context.Context, key string) (interface{}, error) {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get cached value: %w", err)
	}

	var result interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return string(data), nil
	}

	return result, nil
}

func (r *RedisAdapter) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	if err := r.client.Set(ctx, key, jsonData, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cached value: %w", err)
	}

	return nil
}

func (r *RedisAdapter) Delete(ctx context.Context, key string) error {
	if err := r.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete cached value: %w", err)
	}
	return nil
}

func (r *RedisAdapter) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}
	return exists > 0, nil
}

func (r *RedisAdapter) SetCachedContent(ctx context.Context, key string, data interface{}, ttl *time.Duration) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal content data: %w", err)
	}

	defaultTTL := 10 * time.Minute
	if ttl != nil {
		defaultTTL = *ttl
	}

	if err := r.client.Set(ctx, key, jsonData, defaultTTL).Err(); err != nil {
		return fmt.Errorf("failed to set cached content: %w", err)
	}

	return nil
}

func (r *RedisAdapter) GetCachedContent(ctx context.Context, key string, target interface{}) (bool, error) {
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, fmt.Errorf("failed to get cached content: %w", err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return false, fmt.Errorf("failed to unmarshal cached content: %w", err)
	}

	return true, nil
}

func (r *RedisAdapter) InvalidateContentCache(ctx context.Context, pattern string) error {
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
	}

	if len(keys) == 0 {
		return nil
	}

	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("failed to delete cache keys: %w", err)
	}

	return nil
}

func (r *RedisAdapter) SetYouTubeData(ctx context.Context, videoID string, data interface{}) error {
	key := fmt.Sprintf("youtube:video:%s", videoID)
	ttl := 3 * time.Minute
	
	return r.SetCachedContent(ctx, key, data, &ttl)
}

func (r *RedisAdapter) GetYouTubeData(ctx context.Context, videoID string, target interface{}) (bool, error) {
	key := fmt.Sprintf("youtube:video:%s", videoID)
	return r.GetCachedContent(ctx, key, target)
}

func (r *RedisAdapter) SetDiscoveryResponse(ctx context.Context, query string, filters map[string]string, data interface{}) error {
	key := r.createDiscoveryKey(query, filters)
	ttl := 10 * time.Minute
	
	return r.SetCachedContent(ctx, key, data, &ttl)
}

func (r *RedisAdapter) GetDiscoveryResponse(ctx context.Context, query string, filters map[string]string, target interface{}) (bool, error) {
	key := r.createDiscoveryKey(query, filters)
	return r.GetCachedContent(ctx, key, target)
}

func (r *RedisAdapter) createDiscoveryKey(query string, filters map[string]string) string {
	key := fmt.Sprintf("discovery:search:%s", query)
	
	if len(filters) > 0 {
		filterStr := ""
		for k, v := range filters {
			filterStr += fmt.Sprintf(":%s=%s", k, v)
		}
		key += filterStr
	}
	
	return key
}

func (r *RedisAdapter) SetUserInteraction(ctx context.Context, userID, contentID string, data interface{}) error {
	key := fmt.Sprintf("user:interaction:%s:%s", userID, contentID)
	ttl := 1 * time.Hour
	
	return r.SetCachedContent(ctx, key, data, &ttl)
}

func (r *RedisAdapter) GetUserInteraction(ctx context.Context, userID, contentID string, target interface{}) (bool, error) {
	key := fmt.Sprintf("user:interaction:%s:%s", userID, contentID)
	return r.GetCachedContent(ctx, key, target)
}

func (r *RedisAdapter) Close() error {
	return r.client.Close()
}

func (r *RedisAdapter) GetStats() map[string]interface{} {
	ctx := context.Background()
	
	info, err := r.client.Info(ctx, "stats").Result()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}
	}

	stats := make(map[string]interface{})
	lines := strings.Split(info, "\r\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				stats[parts[0]] = parts[1]
			}
		}
	}

	return stats
}

func (r *RedisAdapter) GetSearchResults(ctx context.Context, key string) (interface{}, error) {
	return r.Get(ctx, key)
}

func (r *RedisAdapter) SetSearchResults(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return r.Set(ctx, key, value, ttl)
}

func (r *RedisAdapter) InvalidatePattern(ctx context.Context, pattern string) error {
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
	}

	if len(keys) > 0 {
		if err := r.client.Del(ctx, keys...).Err(); err != nil {
			return fmt.Errorf("failed to delete keys for pattern %s: %w", pattern, err)
		}
	}

	return nil
}

