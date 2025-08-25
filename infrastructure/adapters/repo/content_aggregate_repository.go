package repo

import (
	"context"
	"fmt"

	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
)

type GORMContentAggregateRepository struct {
	contentRefRepo    ports.ContentReferenceRepository
	customMetadataRepo ports.CustomMetadataRepository
	businessLogicRepo  ports.BusinessLogicRepository
	userInteractionRepo ports.UserInteractionRepository
}

func NewGORMContentAggregateRepository(
	contentRefRepo ports.ContentReferenceRepository,
	customMetadataRepo ports.CustomMetadataRepository,
	businessLogicRepo ports.BusinessLogicRepository,
	userInteractionRepo ports.UserInteractionRepository,
) ports.ContentAggregateRepository {
	return &GORMContentAggregateRepository{
		contentRefRepo:     contentRefRepo,
		customMetadataRepo: customMetadataRepo,
		businessLogicRepo:  businessLogicRepo,
		userInteractionRepo: userInteractionRepo,
	}
}

func (r *GORMContentAggregateRepository) GetContentByID(ctx context.Context, id string) (*domain.Content, error) {
	ref, err := r.contentRefRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get content reference: %w", err)
	}

	content := domain.NewContent(ref)

	metadata, err := r.customMetadataRepo.GetByContentRefID(ctx, id)
	if err == nil {
		content.AddCustomMetadata(metadata)
	}

	logic, err := r.businessLogicRepo.GetByContentRefID(ctx, id)
	if err == nil {
		content.AddBusinessLogic(logic)
	}

	interactions, err := r.userInteractionRepo.GetByContentRefID(ctx, id)
	if err == nil {
		for _, interaction := range interactions {
			content.AddUserInteraction(interaction)
		}
	}

	return content, nil
}

func (r *GORMContentAggregateRepository) GetContentByExternalID(ctx context.Context, externalID, sourceType string) (*domain.Content, error) {
	ref, err := r.contentRefRepo.GetByExternalID(ctx, externalID, sourceType)
	if err != nil {
		return nil, fmt.Errorf("failed to get content reference: %w", err)
	}

	content := domain.NewContent(ref)

	metadata, err := r.customMetadataRepo.GetByContentRefID(ctx, ref.ID)
	if err == nil {
		content.AddCustomMetadata(metadata)
	}

	logic, err := r.businessLogicRepo.GetByContentRefID(ctx, ref.ID)
	if err == nil {
		content.AddBusinessLogic(logic)
	}

	interactions, err := r.userInteractionRepo.GetByContentRefID(ctx, ref.ID)
	if err == nil {
		for _, interaction := range interactions {
			content.AddUserInteraction(interaction)
		}
	}

	return content, nil
}

func (r *GORMContentAggregateRepository) ListContent(ctx context.Context, limit, offset int) ([]*domain.Content, error) {
	contentRefs, err := r.contentRefRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list content references: %w", err)
	}

	var contents []*domain.Content
	for _, ref := range contentRefs {
		content, err := r.GetContentByID(ctx, ref.ID)
		if err != nil {
			continue
		}
		contents = append(contents, content)
	}

	return contents, nil
}
