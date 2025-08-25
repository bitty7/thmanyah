package services

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"time"

	"thmanyah/shared/ports"
	"thmanyah/components/discovery/http/dto/request"
	"thmanyah/components/discovery/http/dto/response"
)

type DiscoveryService struct {
	cmsClient   ports.CMSClient
	cacheStore  ports.CacheStore
	cacheTTL   time.Duration
}

func NewDiscoveryService(cmsClient ports.CMSClient, cacheStore ports.CacheStore) *DiscoveryService {
	return &DiscoveryService{
		cmsClient:  cmsClient,
		cacheStore: cacheStore,
		cacheTTL:  5 * time.Minute,
	}
}

func (s *DiscoveryService) SearchContent(ctx context.Context, req request.SearchContentRequest) (*response.SearchResultResponse, error) {
	cacheKey := s.generateCacheKey(req)
	
	if cached, err := s.GetCachedSearchResults(ctx, cacheKey); err == nil && cached != nil {
		return cached, nil
	}

	searchReq := request.SearchContentRequest{
		PaginationRequest: req.PaginationRequest,
		Query:             req.Query,
		Filters:           req.Filters,
		SortBy:            req.SortBy,
		SortOrder:         req.SortOrder,
		Category:          req.Category,
		Language:          req.Language,
		SourceType:        req.SourceType,
	}
	
	results, err := s.cmsClient.SearchContent(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("failed to get content from CMS: %w", err)
	}

	results.Facets = s.generateFacets(results.Results)

	if err := s.SetCachedSearchResults(ctx, cacheKey, results, int(s.cacheTTL.Seconds())); err != nil {
		fmt.Printf("Warning: failed to cache search results: %v\n", err)
	}

	return results, nil
}

func (s *DiscoveryService) GetContent(ctx context.Context, req request.GetContentRequest) (*response.ContentResponse, error) {
	cacheKey := fmt.Sprintf("content:%s", req.ID)
	
	if cached, err := s.cacheStore.Get(ctx, cacheKey); err == nil && cached != nil {
		var content response.ContentResponse
		if jsonData, ok := cached.(string); ok {
			if err := json.Unmarshal([]byte(jsonData), &content); err == nil {
				return &content, nil
			}
		}
	}

	content, err := s.cmsClient.GetContent(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get content from CMS: %w", err)
	}

	jsonData, _ := json.Marshal(content)
	if err := s.cacheStore.Set(ctx, cacheKey, string(jsonData), s.cacheTTL); err != nil {
		fmt.Printf("Warning: failed to cache content: %v\n", err)
	}

	return content, nil
}

func (s *DiscoveryService) GetContentByExternalID(ctx context.Context, req request.GetContentByExternalIDRequest) (*response.ContentResponse, error) {
	cacheKey := fmt.Sprintf("content:ext:%s:%s", req.SourceType, req.ExternalID)
	
	if cached, err := s.cacheStore.Get(ctx, cacheKey); err == nil && cached != nil {
		var content response.ContentResponse
		if jsonData, ok := cached.(string); ok {
			if err := json.Unmarshal([]byte(jsonData), &content); err == nil {
				return &content, nil
			}
		}
	}

	content, err := s.cmsClient.GetContentByExternalID(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get content from CMS: %w", err)
	}

	jsonData, _ := json.Marshal(content)
	if err := s.cacheStore.Set(ctx, cacheKey, string(jsonData), s.cacheTTL); err != nil {
		fmt.Printf("Warning: failed to cache content: %v\n", err)
	}

	return content, nil
}

func (s *DiscoveryService) GetCachedSearchResults(ctx context.Context, cacheKey string) (*response.SearchResultResponse, error) {
	cached, err := s.cacheStore.GetSearchResults(ctx, cacheKey)
	if err != nil || cached == nil {
		return nil, nil
	}

	var results response.SearchResultResponse
	if jsonData, ok := cached.(string); ok {
		if err := json.Unmarshal([]byte(jsonData), &results); err == nil {
			return &results, nil
		}
	}

	return nil, nil
}

func (s *DiscoveryService) SetCachedSearchResults(ctx context.Context, cacheKey string, results *response.SearchResultResponse, ttl int) error {
	jsonData, err := json.Marshal(results)
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	return s.cacheStore.SetSearchResults(ctx, cacheKey, string(jsonData), time.Duration(ttl)*time.Second)
}

func (s *DiscoveryService) InvalidateSearchCache(ctx context.Context, pattern string) error {
	return s.cacheStore.InvalidatePattern(ctx, pattern)
}

func (s *DiscoveryService) generateCacheKey(req request.SearchContentRequest) string {
	data := fmt.Sprintf("%d-%d-%s-%s-%s-%s", 
		req.Limit, req.Offset, req.Query, req.Category, req.Language, req.SourceType)
	
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("search:%x", hash)
}

func (s *DiscoveryService) generateFacets(results []response.ContentResponse) map[string]int {
	facets := make(map[string]int)
	
	for _, content := range results {
		facets["source_type:"+content.SourceType]++
		
		if content.CustomMetadata != nil && content.CustomMetadata.EditorCategory != "" {
			facets["category:"+content.CustomMetadata.EditorCategory]++
		}
		
		if content.CustomMetadata != nil && content.CustomMetadata.LanguageOverride != "" {
			facets["language:"+content.CustomMetadata.LanguageOverride]++
		}
	}
	
	return facets
}
