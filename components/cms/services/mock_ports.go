package services

import (
	"context"
	"thmanyah/shared/domain"
)

type MockSearchIndex struct{}

func (m *MockSearchIndex) SearchContent(ctx context.Context, query string, filters map[string]interface{}, limit, offset int) ([]*domain.Content, error) {
	return []*domain.Content{}, nil
}

func (m *MockSearchIndex) IndexContent(ctx context.Context, content *domain.Content) error {
	return nil
}

func (m *MockSearchIndex) RemoveFromIndex(ctx context.Context, contentID string) error {
	return nil
}

func (m *MockSearchIndex) UpdateIndex(ctx context.Context, content *domain.Content) error {
	return nil
}

type MockCacheStore struct{}

func (m *MockCacheStore) Get(ctx context.Context, key string) (interface{}, error) {
	return nil, nil
}

func (m *MockCacheStore) Set(ctx context.Context, key string, value interface{}, ttl interface{}) error {
	return nil
}

func (m *MockCacheStore) Delete(ctx context.Context, key string) error {
	return nil
}

func (m *MockCacheStore) Exists(ctx context.Context, key string) (bool, error) {
	return false, nil
}

func (m *MockCacheStore) GetCachedContent(ctx context.Context, key string) (*domain.Content, error) {
	return nil, nil
}

func (m *MockCacheStore) SetCachedContent(ctx context.Context, key string, content *domain.Content, ttl interface{}) error {
	return nil
}

func (m *MockCacheStore) InvalidateContentCache(ctx context.Context, contentID string) error {
	return nil
}

type MockEventBus struct{}

func (m *MockEventBus) Publish(ctx context.Context, topic string, event interface{}) error {
	return nil
}

func (m *MockEventBus) Subscribe(ctx context.Context, topic string, handler func(event interface{})) error {
	return nil
}

func (m *MockEventBus) Unsubscribe(ctx context.Context, topic string) error {
	return nil
}
