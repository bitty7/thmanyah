package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type ContentReferenceRepository interface {
	Create(ctx context.Context, ref *domain.ContentReference) error
	GetByID(ctx context.Context, id string) (*domain.ContentReference, error)
	GetByExternalID(ctx context.Context, externalID, sourceType string) (*domain.ContentReference, error)
	Update(ctx context.Context, ref *domain.ContentReference) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*domain.ContentReference, error)
}
