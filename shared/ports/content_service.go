package ports

import (
	"context"
	"thmanyah/shared/domain"
	"thmanyah/components/cms/http/dto/request"
)

type ContentService interface {
	CreateContent(ctx context.Context, req request.CreateContentRequest) error
	GetContent(ctx context.Context, id string) (*domain.Content, error)
	ListContent(ctx context.Context, req request.ListContentRequest) ([]*domain.Content, error)
	SearchContent(ctx context.Context, req request.SearchContentRequest) ([]*domain.Content, error)
	DeleteContent(ctx context.Context, id string) error
}
