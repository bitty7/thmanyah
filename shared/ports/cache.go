package ports

import (
	"context"
	"time"
)

type CacheStore interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	
	GetSearchResults(ctx context.Context, key string) (interface{}, error)
	SetSearchResults(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	
	InvalidatePattern(ctx context.Context, pattern string) error
	Close() error
	GetStats() map[string]interface{}
}
