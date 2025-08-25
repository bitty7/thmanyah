package cache

import (
	"fmt"
	"thmanyah/shared/config"
)

type CacheFactory struct {
	RedisAdapter *RedisAdapter
}

func NewCacheFactory(cfg *config.Config) (*CacheFactory, error) {
	redisAdapter, err := NewRedisAdapter(
		cfg.Redis.Address,
		cfg.Redis.Password,
		cfg.Redis.DB,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Redis adapter: %w", err)
	}

	return &CacheFactory{
		RedisAdapter: redisAdapter,
	}, nil
}

func (cf *CacheFactory) GetCacheStore() *RedisAdapter {
	return cf.RedisAdapter
}

func (cf *CacheFactory) Close() error {
	if cf.RedisAdapter != nil {
		return cf.RedisAdapter.Close()
	}
	return nil
}
