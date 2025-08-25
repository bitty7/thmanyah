package repo

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
)

type GORMUserInteractionRepository struct {
	db *gorm.DB
}

func NewGORMUserInteractionRepository(db *gorm.DB) ports.UserInteractionRepository {
	return &GORMUserInteractionRepository{db: db}
}

func (r *GORMUserInteractionRepository) Create(ctx context.Context, interaction *domain.UserInteraction) error {
	result := r.db.WithContext(ctx).Create(interaction)
	if result.Error != nil {
		return fmt.Errorf("failed to create user interaction: %w", result.Error)
	}
	return nil
}

func (r *GORMUserInteractionRepository) GetByContentRefID(ctx context.Context, contentRefID string) ([]*domain.UserInteraction, error) {
	var interactions []*domain.UserInteraction
	result := r.db.WithContext(ctx).Where("content_ref_id = ?", contentRefID).Order("created_at DESC").Find(&interactions)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get user interactions: %w", result.Error)
	}
	return interactions, nil
}

func (r *GORMUserInteractionRepository) Update(ctx context.Context, interaction *domain.UserInteraction) error {
	result := r.db.WithContext(ctx).Save(interaction)
	if result.Error != nil {
		return fmt.Errorf("failed to update user interaction: %w", result.Error)
	}
	return nil
}

func (r *GORMUserInteractionRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&domain.UserInteraction{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete user interaction: %w", result.Error)
	}
	return nil
}
