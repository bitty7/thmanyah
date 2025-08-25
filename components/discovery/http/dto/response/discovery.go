package response

import (
	"time"

	"thmanyah/shared/domain"
	"thmanyah/components/discovery/http/dto/common"
)

type SearchResultResponse struct {
	Results []ContentResponse `json:"results"`
	Facets  map[string]int   `json:"facets"`
	common.PaginationResponse
}

type ContentResponse struct {
	ID                 string                  `json:"id"`
	ExternalID         string                  `json:"external_id"`
	SourceType         string                  `json:"source_type"`
	URL                string                  `json:"url"`
	ImportDate         time.Time               `json:"import_date"`
	LastUpdated        time.Time               `json:"last_updated"`
	CustomMetadata     *CustomMetadataResponse `json:"custom_metadata,omitempty"`
	BusinessLogic      *BusinessLogicResponse  `json:"business_logic,omitempty"`
	YouTubeData        *domain.YouTubeData    `json:"youtube_data,omitempty"`
	EffectiveTitle     string                  `json:"effective_title"`
	EffectiveDescription string                `json:"effective_description"`
	EffectiveTags      []string               `json:"effective_tags"`
	EffectiveThumbnail string                 `json:"effective_thumbnail"`
	IsPublished        bool                   `json:"is_published"`
	IsFeatured         bool                   `json:"is_featured"`
	HasAccessControl   bool                   `json:"has_access_control"`
	LastActivity       time.Time              `json:"last_activity"`
}

type CustomMetadataResponse struct {
	ID                string   `json:"id"`
	EditorTitle       string   `json:"editor_title,omitempty"`
	EditorDescription string   `json:"editor_description,omitempty"`
	EditorTags        []string `json:"editor_tags,omitempty"`
	EditorCategory    string   `json:"editor_category,omitempty"`
	LanguageOverride  string   `json:"language_override,omitempty"`
	EditorThumbnail   string   `json:"editor_thumbnail,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type BusinessLogicResponse struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	PublishDate   *time.Time `json:"publish_date,omitempty"`
	FeaturedUntil *time.Time `json:"featured_until,omitempty"`
	AccessControl string     `json:"access_control"`
	PriorityScore int        `json:"priority_score"`
	ContentOwner  string     `json:"content_owner,omitempty"`
	ApprovalStatus string    `json:"approval_status"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
