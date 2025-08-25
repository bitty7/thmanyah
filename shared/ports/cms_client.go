package ports

import (
	"context"
	"thmanyah/components/discovery/http/dto/request"
	"thmanyah/components/discovery/http/dto/response"
)

type CMSClient interface {
	GetContent(ctx context.Context, req request.GetContentRequest) (*response.ContentResponse, error)
	SearchContent(ctx context.Context, req request.SearchContentRequest) (*response.SearchResultResponse, error)
	GetContentByExternalID(ctx context.Context, req request.GetContentByExternalIDRequest) (*response.ContentResponse, error)
	IsHealthy(ctx context.Context) (bool, error)
}
