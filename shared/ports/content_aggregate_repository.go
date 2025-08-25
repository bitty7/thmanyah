package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type ContentAggregateRepository interface {
	GetContentByID(ctx context.Context, id string) (*domain.Content, error)
	GetContentByExternalID(ctx context.Context, externalID, sourceType string) (*domain.Content, error)
	ListContent(ctx context.Context, limit, offset int) ([]*domain.Content, error)
}
