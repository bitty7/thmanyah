package repo

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
)

type GORMCustomMetadataRepository struct {
	db *gorm.DB
}

func NewGORMCustomMetadataRepository(db *gorm.DB) ports.CustomMetadataRepository {
	return &GORMCustomMetadataRepository{db: db}
}

func (r *GORMCustomMetadataRepository) Create(ctx context.Context, metadata *domain.CustomMetadata) error {
	result := r.db.WithContext(ctx).Create(metadata)
	if result.Error != nil {
		return fmt.Errorf("failed to create custom metadata: %w", result.Error)
	}
	return nil
}

func (r *GORMCustomMetadataRepository) GetByContentRefID(ctx context.Context, contentRefID string) (*domain.CustomMetadata, error) {
	var metadata domain.CustomMetadata
	result := r.db.WithContext(ctx).Where("content_ref_id = ?", contentRefID).First(&metadata)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("custom metadata not found: %s", contentRefID)
		}
		return nil, fmt.Errorf("failed to get custom metadata: %w", result.Error)
	}
	return &metadata, nil
}

func (r *GORMCustomMetadataRepository) Update(ctx context.Context, metadata *domain.CustomMetadata) error {
	result := r.db.WithContext(ctx).Save(metadata)
	if result.Error != nil {
		return fmt.Errorf("failed to update custom metadata: %w", result.Error)
	}
	return nil
}

func (r *GORMCustomMetadataRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&domain.CustomMetadata{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete custom metadata: %w", result.Error)
	}
	return nil
}
