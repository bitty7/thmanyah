package ports

import (
	"context"
	"time"
)

type ImportService interface {
	ImportFromSource(ctx context.Context, sourceType string, limit int) error
	ImportFromYouTube(ctx context.Context) (*ImportResult, error)
	GetImportStatus(ctx context.Context) (map[string]interface{}, error)
	RunScheduledImport(ctx context.Context) error
}

type ImportResult struct {
	TotalVideos    int                    `json:"total_videos"`
	SuccessCount   int                    `json:"success_count"`
	SkippedCount   int                    `json:"skipped_count"`
	ErrorCount     int                    `json:"error_count"`
	Errors         []string               `json:"errors,omitempty"`
	ContentResults []*ContentImportResult `json:"content_results,omitempty"`
	ImportTime     time.Time              `json:"import_time"`
}

type ContentImportResult struct {
	ExternalID string `json:"external_id"`
	Success    bool   `json:"success"`
	Error      error  `json:"error,omitempty"`
}
