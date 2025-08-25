package ports

import (
	"context"
	"thmanyah/shared/domain"
)

type BusinessLogicRepository interface {
	Create(ctx context.Context, logic *domain.BusinessLogic) error
	GetByContentRefID(ctx context.Context, contentRefID string) (*domain.BusinessLogic, error)
	Update(ctx context.Context, logic *domain.BusinessLogic) error
	Delete(ctx context.Context, id string) error
}
