package repo

import (
	"thmanyah/shared/ports"
	"gorm.io/gorm"
)

type RepositoryFactory struct {
	ContentReferenceRepo    ports.ContentReferenceRepository
	CustomMetadataRepo      ports.CustomMetadataRepository
	BusinessLogicRepo       ports.BusinessLogicRepository
	UserInteractionRepo     ports.UserInteractionRepository
	ContentAggregateRepo    ports.ContentAggregateRepository
}

func NewRepositoryFactory(db *gorm.DB) *RepositoryFactory {
	contentRefRepo := NewGORMContentReferenceRepository(db)
	customMetadataRepo := NewGORMCustomMetadataRepository(db)
	businessLogicRepo := NewGORMBusinessLogicRepository(db)
	userInteractionRepo := NewGORMUserInteractionRepository(db)

	contentAggregateRepo := NewGORMContentAggregateRepository(
		contentRefRepo,
		customMetadataRepo,
		businessLogicRepo,
		userInteractionRepo,
	)

	return &RepositoryFactory{
		ContentReferenceRepo:    contentRefRepo,
		CustomMetadataRepo:      customMetadataRepo,
		BusinessLogicRepo:       businessLogicRepo,
		UserInteractionRepo:     userInteractionRepo,
		ContentAggregateRepo:    contentAggregateRepo,
	}
}
