package services

import (
	"context"
	"fmt"
	"time"

	"thmanyah/shared/domain"
	"thmanyah/shared/ports"
	"thmanyah/infrastructure/adapters/sources"
)

type ImportService struct {
	contentRefRepo    ports.ContentReferenceRepository
	contentAggregateRepo ports.ContentAggregateRepository
	youtubeAdapter     *sources.YouTubeAdapter
}

func NewImportService(
	contentRefRepo ports.ContentReferenceRepository,
	contentAggregateRepo ports.ContentAggregateRepository,
	youtubeAdapter *sources.YouTubeAdapter,
) *ImportService {
	return &ImportService{
		contentRefRepo:     contentRefRepo,
		contentAggregateRepo: contentAggregateRepo,
		youtubeAdapter:     youtubeAdapter,
	}
}

func (s *ImportService) ImportFromYouTube(ctx context.Context) (*ports.ImportResult, error) {
	if err := s.youtubeAdapter.ValidateConfiguration(); err != nil {
		return nil, fmt.Errorf("YouTube adapter configuration invalid: %w", err)
	}

	contents, err := s.youtubeAdapter.ImportContent(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to import content from YouTube: %w", err)
	}

	var results []*ports.ContentImportResult
	var errors []string
	var skippedCount int

	for _, content := range contents {
		result := s.processImportedContent(ctx, content)
		results = append(results, result)

		if result.Error != nil {
			errors = append(errors, fmt.Sprintf("Video %s: %v", content.Reference.ExternalID, result.Error))
		} else if !result.Success {
			skippedCount++
		}
	}

	successCount := len(results) - len(errors) - skippedCount
	importResult := &ports.ImportResult{
		TotalVideos:    len(contents),
		SuccessCount:   successCount,
		SkippedCount:   skippedCount,
		ErrorCount:     len(errors),
		Errors:         errors,
		ContentResults: results,
		ImportTime:     time.Now(),
	}

	return importResult, nil
}

func (s *ImportService) ImportSpecificVideo(ctx context.Context, youtubeID string) (*ports.ContentImportResult, error) {
	existing, err := s.contentRefRepo.GetByExternalID(ctx, youtubeID, domain.SourceTypeYouTube)
	if err == nil && existing != nil {
		return &ports.ContentImportResult{
			ExternalID: youtubeID,
			Success:    false,
			Error:      fmt.Errorf("video already exists"),
		}, nil
	}

	content, err := s.youtubeAdapter.GetContentByID(ctx, youtubeID)
	if err != nil {
		return &ports.ContentImportResult{
			ExternalID: youtubeID,
			Success:    false,
			Error:      err,
		}, nil
	}

	result := s.processImportedContent(ctx, content)
	return result, nil
}

func (s *ImportService) ImportFromSource(ctx context.Context, sourceType string, limit int) error {
	switch sourceType {
	case "youtube":
		_, err := s.ImportFromYouTube(ctx)
		return err
	default:
		return fmt.Errorf("unsupported source type: %s", sourceType)
	}
}

func (s *ImportService) processImportedContent(ctx context.Context, content *domain.Content) *ports.ContentImportResult {
	result := &ports.ContentImportResult{
		ExternalID: content.Reference.ExternalID,
		Success:    true,
		Error:      nil,
	}

	existingContent, err := s.contentRefRepo.GetByExternalID(ctx, content.Reference.ExternalID, content.Reference.SourceType)
	if err == nil && existingContent != nil {
		result.Success = false
		return result
	}

	if err := s.contentRefRepo.Create(ctx, content.Reference); err != nil {
		result.Success = false
		result.Error = err
		return result
	}

	return result
}

func (s *ImportService) GetImportHistory(ctx context.Context, limit, offset int) ([]*ports.ImportResult, error) {
	return []*ports.ImportResult{}, nil
}

func (s *ImportService) GetImportStatus(ctx context.Context) (map[string]interface{}, error) {
	status := map[string]interface{}{
		"last_import_time": time.Now().Add(-1 * time.Hour),
		"status":           "idle",
		"total_imported":   0,
		"last_error":       nil,
		"next_scheduled":   time.Now().Add(24 * time.Hour),
	}

	return status, nil
}

func (s *ImportService) RunScheduledImport(ctx context.Context) error {
	_, err := s.ImportFromYouTube(ctx)
	if err != nil {
		return err
	}

	return nil
}
