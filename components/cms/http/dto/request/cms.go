package request

import (
	"thmanyah/components/cms/http/dto/common"
)

type CreateContentRequest struct {
	ExternalID string `json:"external_id" binding:"required"`
	SourceType string `json:"source_type" binding:"required,oneof=youtube apple_podcasts spotify"`
	URL        string `json:"url" binding:"required,url"`
}

type ListContentRequest struct {
	common.PaginationRequest
	Status     string `form:"status,omitempty"`
	Category   string `form:"category,omitempty"`
	Language   string `form:"language,omitempty"`
	SourceType string `form:"source_type,omitempty"`
}

type SearchContentRequest struct {
	common.PaginationRequest
	Query      string            `form:"q,omitempty"`
	Filters    map[string]string `form:"filters,omitempty"`
	SortBy     string            `form:"sort_by,omitempty" binding:"omitempty,oneof=relevance date views likes"`
	SortOrder  string            `form:"sort_order,omitempty" binding:"omitempty,oneof=asc desc"`
	Category   string            `form:"category,omitempty"`
	Language   string            `form:"language,omitempty"`
	SourceType string            `form:"source_type,omitempty"`
}
