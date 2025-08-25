package repo

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
)

type GORMBusinessLogicRepository struct {
	db *gorm.DB
}

func NewGORMBusinessLogicRepository(db *gorm.DB) ports.BusinessLogicRepository {
	return &GORMBusinessLogicRepository{db: db}
}

func (r *GORMBusinessLogicRepository) Create(ctx context.Context, logic *domain.BusinessLogic) error {
	result := r.db.WithContext(ctx).Create(logic)
	if result.Error != nil {
		return fmt.Errorf("failed to create business logic: %w", result.Error)
	}
	return nil
}

func (r *GORMBusinessLogicRepository) GetByContentRefID(ctx context.Context, contentRefID string) (*domain.BusinessLogic, error) {
	var logic domain.BusinessLogic
	result := r.db.WithContext(ctx).Where("content_ref_id = ?", contentRefID).First(&logic)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("business logic not found: %s", contentRefID)
		}
		return nil, fmt.Errorf("failed to get business logic: %w", result.Error)
	}
	return &logic, nil
}

func (r *GORMBusinessLogicRepository) Update(ctx context.Context, logic *domain.BusinessLogic) error {
	result := r.db.WithContext(ctx).Save(logic)
	if result.Error != nil {
		return fmt.Errorf("failed to update business logic: %w", result.Error)
	}
	return nil
}

func (r *GORMBusinessLogicRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&domain.BusinessLogic{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete business logic: %w", result.Error)
	}
	return nil
}
