package ports

import (
	"context"
	"thmanyah/components/discovery/http/dto/request"
	"thmanyah/components/discovery/http/dto/response"
)

type DiscoveryService interface {
	SearchContent(ctx context.Context, req request.SearchContentRequest) (*response.SearchResultResponse, error)
	GetContent(ctx context.Context, req request.GetContentRequest) (*response.ContentResponse, error)
	GetContentByExternalID(ctx context.Context, req request.GetContentByExternalIDRequest) (*response.ContentResponse, error)
	
	GetCachedSearchResults(ctx context.Context, cacheKey string) (*response.SearchResultResponse, error)
	SetCachedSearchResults(ctx context.Context, cacheKey string, results *response.SearchResultResponse, ttl int) error
	InvalidateSearchCache(ctx context.Context, pattern string) error
}
