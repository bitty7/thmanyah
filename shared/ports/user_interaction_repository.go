package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type UserInteractionRepository interface {
	Create(ctx context.Context, interaction *domain.UserInteraction) error
	GetByContentRefID(ctx context.Context, contentRefID string) ([]*domain.UserInteraction, error)
	Update(ctx context.Context, interaction *domain.UserInteraction) error
	Delete(ctx context.Context, id string) error
}
