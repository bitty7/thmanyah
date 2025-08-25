package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type CustomMetadataRepository interface {
	Create(ctx context.Context, metadata *domain.CustomMetadata) error
	GetByContentRefID(ctx context.Context, contentRefID string) (*domain.CustomMetadata, error)
	Update(ctx context.Context, metadata *domain.CustomMetadata) error
	Delete(ctx context.Context, id string) error
}
