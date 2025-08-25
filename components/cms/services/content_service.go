package services

import (
	"context"
	"fmt"
	"time"

	"thmanyah/shared/domain"
	"thmanyah/components/cms/http/dto/request"
	"thmanyah/shared/ports"
)

type ContentService struct {
	contentRefRepo    ports.ContentReferenceRepository
	contentAggregateRepo ports.ContentAggregateRepository
}

func NewContentService(
	contentRefRepo ports.ContentReferenceRepository,
	contentAggregateRepo ports.ContentAggregateRepository,
) *ContentService {
	return &ContentService{
		contentRefRepo:     contentRefRepo,
		contentAggregateRepo: contentAggregateRepo,
	}
}

func (s *ContentService) CreateContent(ctx context.Context, req request.CreateContentRequest) error {
	contentRef := &domain.ContentReference{
		ExternalID:  req.ExternalID,
		SourceType:  req.SourceType,
		URL:         req.URL,
		ImportDate:  time.Now(),
		LastUpdated: time.Now(),
	}

	if err := s.contentRefRepo.Create(ctx, contentRef); err != nil {
		return fmt.Errorf("failed to create content reference: %w", err)
	}

	return nil
}

func (s *ContentService) GetContent(ctx context.Context, id string) (*domain.Content, error) {
	content, err := s.contentAggregateRepo.GetContentByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}

	return content, nil
}

func (s *ContentService) ListContent(ctx context.Context, req request.ListContentRequest) ([]*domain.Content, error) {
	contents, err := s.contentAggregateRepo.ListContent(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list content: %w", err)
	}

	return contents, nil
}

func (s *ContentService) SearchContent(ctx context.Context, req request.SearchContentRequest) ([]*domain.Content, error) {
	contents, err := s.contentAggregateRepo.ListContent(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search content: %w", err)
	}

	var filteredContents []*domain.Content
	for _, content := range contents {
		if s.matchesSearchCriteria(content, req) {
			filteredContents = append(filteredContents, content)
		}
	}

	return filteredContents, nil
}

func (s *ContentService) matchesSearchCriteria(content *domain.Content, req request.SearchContentRequest) bool {
	if req.Query != "" {
		title := content.GetEffectiveTitle()
		description := content.GetEffectiveDescription()
		tags := content.GetEffectiveTags()
		
		query := req.Query
		if !contains(title, query) && !contains(description, query) && !containsAny(tags, query) {
			return false
		}
	}

	if req.Category != "" && content.CustomMetadata != nil {
		if content.CustomMetadata.EditorCategory != req.Category {
			return false
		}
	}

	if req.Language != "" && content.CustomMetadata != nil {
		if content.CustomMetadata.LanguageOverride != req.Language {
			return false
		}
	}

	if req.SourceType != "" && content.Reference.SourceType != req.SourceType {
		return false
	}

	return true
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func containsAny(slice []string, substr string) bool {
	for _, s := range slice {
		if contains(s, substr) {
			return true
		}
	}
	return false
}

func (s *ContentService) DeleteContent(ctx context.Context, id string) error {
	if _, err := s.contentRefRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("content not found: %w", err)
	}

	if err := s.contentRefRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete content: %w", err)
	}

	return nil
}

