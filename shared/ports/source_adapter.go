package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type SourceAdapter interface {
	ImportContent(ctx context.Context) ([]*domain.Content, error)
	GetContentByID(ctx context.Context, externalID string) (*domain.Content, error)
	ValidateConfiguration() error
}
