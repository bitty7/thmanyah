package cms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"thmanyah/components/discovery/http/dto/request"
	"thmanyah/components/discovery/http/dto/response"
)

type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPClient(baseURL string) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *HTTPClient) GetContent(ctx context.Context, req request.GetContentRequest) (*response.ContentResponse, error) {
	url := fmt.Sprintf("%s/api/v1/cms/content/%s", c.baseURL, req.ID)
	
	resp, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}
	defer resp.Body.Close()

	var content response.ContentResponse
	if err := json.NewDecoder(resp.Body).Decode(&content); err != nil {
		return nil, fmt.Errorf("failed to decode content response: %w", err)
	}

	return &content, nil
}

func (c *HTTPClient) GetContentByExternalID(ctx context.Context, req request.GetContentByExternalIDRequest) (*response.ContentResponse, error) {
	url := fmt.Sprintf("%s/api/v1/cms/content/external/%s/%s", c.baseURL, req.SourceType, req.ExternalID)
	
	resp, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get content by external ID: %w", err)
	}
	defer resp.Body.Close()

	var content response.ContentResponse
	if err := json.NewDecoder(resp.Body).Decode(&content); err != nil {
		return nil, fmt.Errorf("failed to decode content response: %w", err)
	}

	return &content, nil
}

func (c *HTTPClient) SearchContent(ctx context.Context, req request.SearchContentRequest) (*response.SearchResultResponse, error) {
	url := fmt.Sprintf("%s/api/v1/cms/content/search", c.baseURL)
	
	queryParams := c.buildSearchQueryParams(req)
	url = fmt.Sprintf("%s?%s", url, queryParams)
	
	resp, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to search content: %w", err)
	}
	defer resp.Body.Close()

	var cmsResponse struct {
		Content []response.ContentResponse `json:"content"`
		Total   int                        `json:"total"`
		Limit   int                        `json:"limit"`
		Offset  int                        `json:"offset"`
		HasMore bool                       `json:"has_more"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&cmsResponse); err != nil {
		return nil, fmt.Errorf("failed to decode CMS response: %w", err)
	}

	discoveryResponse := &response.SearchResultResponse{
		Results: cmsResponse.Content,
		Facets:  make(map[string]int),
	}
	
	discoveryResponse.Total = cmsResponse.Total
	discoveryResponse.Limit = cmsResponse.Limit
	discoveryResponse.Offset = cmsResponse.Offset
	discoveryResponse.HasMore = cmsResponse.HasMore

	return discoveryResponse, nil
}

func (c *HTTPClient) IsHealthy(ctx context.Context) (bool, error) {
	url := fmt.Sprintf("%s/health", c.baseURL)
	
	resp, err := c.makeRequest(ctx, "GET", url, nil)
	if err != nil {
		return false, fmt.Errorf("CMS health check failed: %w", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

func (c *HTTPClient) makeRequest(ctx context.Context, method, url string, body interface{}) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Thmanyah-Discovery/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("CMS API error: %s", resp.Status)
	}

	return resp, nil
}

func (c *HTTPClient) buildSearchQueryParams(req request.SearchContentRequest) string {
	params := fmt.Sprintf("limit=%d&offset=%d", req.Limit, req.Offset)
	
	if req.Query != "" {
		params += fmt.Sprintf("&q=%s", req.Query)
	}
	if req.Category != "" {
		params += fmt.Sprintf("&category=%s", req.Category)
	}
	if req.Language != "" {
		params += fmt.Sprintf("&language=%s", req.Language)
	}
	if req.SourceType != "" {
		params += fmt.Sprintf("&source_type=%s", req.SourceType)
	}
	if req.SortBy != "" {
		params += fmt.Sprintf("&sort_by=%s", req.SortBy)
	}
	if req.SortOrder != "" {
		params += fmt.Sprintf("&sort_order=%s", req.SortOrder)
	}
	
	for key, value := range req.Filters {
		params += fmt.Sprintf("&filters[%s]=%s", key, value)
	}
	
	return params
}
