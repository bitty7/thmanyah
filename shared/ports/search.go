package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type SearchIndex interface {
	SearchContent(ctx context.Context, query string, filters map[string]interface{}, limit, offset int) ([]*domain.Content, error)
	IndexContent(ctx context.Context, content *domain.Content) error
	RemoveFromIndex(ctx context.Context, contentID string) error
	UpdateIndex(ctx context.Context, content *domain.Content) error
}
