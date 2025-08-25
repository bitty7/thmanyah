package repo

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
)

type GORMContentReferenceRepository struct {
	db *gorm.DB
}

func NewGORMContentReferenceRepository(db *gorm.DB) ports.ContentReferenceRepository {
	return &GORMContentReferenceRepository{db: db}
}

func (r *GORMContentReferenceRepository) Create(ctx context.Context, ref *domain.ContentReference) error {
	result := r.db.WithContext(ctx).Create(ref)
	if result.Error != nil {
		return fmt.Errorf("failed to create content reference: %w", result.Error)
	}
	return nil
}

func (r *GORMContentReferenceRepository) GetByID(ctx context.Context, id string) (*domain.ContentReference, error) {
	var ref domain.ContentReference
	result := r.db.WithContext(ctx).First(&ref, "id = ?", id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("content reference not found: %s", id)
		}
		return nil, fmt.Errorf("failed to get content reference: %w", result.Error)
	}
	return &ref, nil
}

func (r *GORMContentReferenceRepository) GetByExternalID(ctx context.Context, externalID, sourceType string) (*domain.ContentReference, error) {
	var ref domain.ContentReference
	result := r.db.WithContext(ctx).Where("external_id = ? AND source_type = ?", externalID, sourceType).First(&ref)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("content reference not found: %s:%s", sourceType, externalID)
		}
		return nil, fmt.Errorf("failed to get content reference: %w", result.Error)
	}
	return &ref, nil
}

func (r *GORMContentReferenceRepository) Update(ctx context.Context, ref *domain.ContentReference) error {
	result := r.db.WithContext(ctx).Save(ref)
	if result.Error != nil {
		return fmt.Errorf("failed to update content reference: %w", result.Error)
	}
	return nil
}

func (r *GORMContentReferenceRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&domain.ContentReference{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete content reference: %w", result.Error)
	}
	return nil
}

func (r *GORMContentReferenceRepository) List(ctx context.Context, limit, offset int) ([]*domain.ContentReference, error) {
	var refs []*domain.ContentReference
	result := r.db.WithContext(ctx).Order("import_date DESC").Limit(limit).Offset(offset).Find(&refs)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to list content references: %w", result.Error)
	}
	return refs, nil
}
