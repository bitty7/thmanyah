package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"thmanyah/shared/domain"
)

type YouTubeAdapter struct {
	apiKey     string
	channelID  string
	maxResults int
	httpClient *http.Client
}

type YouTubeVideo struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishedAt string `json:"publishedAt"`
	Thumbnail   struct {
		Default struct {
			URL string `json:"url"`
		} `json:"default"`
	} `json:"thumbnails"`
	Statistics struct {
		ViewCount    string `json:"viewCount"`
		LikeCount    string `json:"likeCount"`
		CommentCount string `json:"commentCount"`
	} `json:"statistics"`
	Duration string `json:"duration"`
	Tags     []string `json:"tags"`
}

type YouTubeSearchResponse struct {
	Items []struct {
		ID struct {
			VideoID string `json:"videoId"`
		} `json:"id"`
		Snippet struct {
			Title       string    `json:"title"`
			Description string    `json:"description"`
			PublishedAt time.Time `json:"publishedAt"`
			Thumbnails  struct {
				Default struct {
					URL string `json:"url"`
				} `json:"default"`
			} `json:"thumbnails"`
			Tags []string `json:"tags"`
		} `json:"snippet"`
	} `json:"items"`
	NextPageToken string `json:"nextPageToken"`
}

type YouTubeVideoResponse struct {
	Items []struct {
		ID          string `json:"id"`
		Snippet     struct {
			Title       string    `json:"title"`
			Description string    `json:"description"`
			PublishedAt time.Time `json:"publishedAt"`
			Thumbnails  struct {
				Default struct {
					URL string `json:"url"`
				} `json:"default"`
			} `json:"thumbnails"`
			Tags []string `json:"tags"`
		} `json:"snippet"`
		Statistics struct {
			ViewCount    string `json:"viewCount"`
			LikeCount    string `json:"likeCount"`
			CommentCount string `json:"commentCount"`
		} `json:"statistics"`
		ContentDetails struct {
			Duration string `json:"duration"`
		} `json:"contentDetails"`
	} `json:"items"`
}

func NewYouTubeAdapter(apiKey, channelID string, maxResults int) *YouTubeAdapter {
	return &YouTubeAdapter{
		apiKey:     apiKey,
		channelID:  channelID,
		maxResults: maxResults,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (y *YouTubeAdapter) ImportContent(ctx context.Context) ([]*domain.Content, error) {
	videos, err := y.getChannelVideos(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get channel videos: %w", err)
	}

	var contents []*domain.Content
	for _, video := range videos {
		content := y.createContentReference(video)
		contents = append(contents, content)
	}

	return contents, nil
}

func (y *YouTubeAdapter) GetContentByID(ctx context.Context, externalID string) (*domain.Content, error) {
	video, err := y.getVideoDetails(ctx, externalID)
	if err != nil {
		return nil, fmt.Errorf("failed to get video details: %w", err)
	}

	content := y.createContentReference(video)
	return content, nil
}

func (y *YouTubeAdapter) GetYouTubeData(ctx context.Context, externalID string) (*domain.YouTubeData, error) {
	video, err := y.getVideoDetails(ctx, externalID)
	if err != nil {
		return nil, fmt.Errorf("failed to get video details: %w", err)
	}

	return y.convertToYouTubeData(video), nil
}

func (y *YouTubeAdapter) createContentReference(video *YouTubeVideo) *domain.Content {
	contentRef := &domain.ContentReference{
		ExternalID:  video.ID,
		SourceType:  domain.SourceTypeYouTube,
		URL:         fmt.Sprintf("https://www.youtube.com/watch?v=%s", video.ID),
		ImportDate:  time.Now(),
		LastUpdated: time.Now(),
	}

	content := domain.NewContent(contentRef)

	return content
}

func (y *YouTubeAdapter) convertToYouTubeData(video *YouTubeVideo) *domain.YouTubeData {
	viewCount := int64(0)
	if video.Statistics.ViewCount != "" {
		if count, err := strconv.ParseInt(video.Statistics.ViewCount, 10, 64); err == nil {
			viewCount = count
		}
	}

	likeCount := int64(0)
	if video.Statistics.LikeCount != "" {
		if count, err := strconv.ParseInt(video.Statistics.LikeCount, 10, 64); err == nil {
			likeCount = count
		}
	}

	commentCount := int64(0)
	if video.Statistics.CommentCount != "" {
		if count, err := strconv.ParseInt(video.Statistics.CommentCount, 10, 64); err == nil {
			commentCount = count
		}
	}

	publishedAt := time.Now()
	if video.PublishedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, video.PublishedAt); err == nil {
			publishedAt = parsed
		}
	}

	youtubeData := &domain.YouTubeData{
		VideoID:      video.ID,
		Title:        video.Title,
		Description:  video.Description,
		PublishedAt:  publishedAt,
		ThumbnailURL: video.Thumbnail.Default.URL,
		ViewCount:    viewCount,
		LikeCount:    likeCount,
		CommentCount: commentCount,
		Duration:     video.Duration,
		Tags:         video.Tags,
		Category:     "Education",
		Language:     "ar",
		Definition:   "HD",
		ShareCount:   0,
		LastUpdated:  time.Now(),
	}

	return youtubeData
}

func (y *YouTubeAdapter) getChannelVideos(ctx context.Context) ([]*YouTubeVideo, error) {
	var videos []*YouTubeVideo
	nextPageToken := ""

	isTestingMode := y.maxResults <= 10

	for {
		searchURL := fmt.Sprintf(
			"https://www.googleapis.com/youtube/v3/search?part=snippet&channelId=%s&maxResults=%d&order=date&type=video&key=%s",
			y.channelID,
			y.maxResults,
			y.apiKey,
		)

		if nextPageToken != "" {
			searchURL += "&pageToken=" + nextPageToken
		}

		req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create search request: %w", err)
		}

		resp, err := y.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to execute search request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("YouTube API error: %s - %s", resp.Status, string(body))
		}

		var searchResponse YouTubeSearchResponse
		if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
			return nil, fmt.Errorf("failed to decode search response: %w", err)
		}

		for _, item := range searchResponse.Items {
			video, err := y.getVideoDetails(ctx, item.ID.VideoID)
			if err != nil {
				continue
			}

			if isTestingMode && len(videos) >= y.maxResults {
				break
			}

			videos = append(videos, video)
		}

		if isTestingMode && len(videos) >= y.maxResults {
			break
		}

		if searchResponse.NextPageToken == "" {
			break
		}

		nextPageToken = searchResponse.NextPageToken
	}

	return videos, nil
}

func (y *YouTubeAdapter) getVideoDetails(ctx context.Context, videoID string) (*YouTubeVideo, error) {
	url := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/videos?part=snippet,statistics,contentDetails&id=%s&key=%s",
		videoID,
		y.apiKey,
	)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create video request: %w", err)
	}

	resp, err := y.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute video request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("YouTube API error: %s - %s", resp.Status, string(body))
	}

	var videoResponse YouTubeVideoResponse
	if err := json.NewDecoder(resp.Body).Decode(&videoResponse); err != nil {
		return nil, fmt.Errorf("failed to decode video response: %w", err)
	}

	if len(videoResponse.Items) == 0 {
		return nil, fmt.Errorf("video not found: %s", videoID)
	}

	item := videoResponse.Items[0]
	video := &YouTubeVideo{
		ID:          item.ID,
		Title:       item.Snippet.Title,
		Description: item.Snippet.Description,
		PublishedAt: item.Snippet.PublishedAt.Format(time.RFC3339),
		Thumbnail: struct {
			Default struct {
				URL string `json:"url"`
			} `json:"default"`
		}{
			Default: struct {
				URL string `json:"url"`
			}{
				URL: item.Snippet.Thumbnails.Default.URL,
			},
		},
		Statistics: struct {
			ViewCount    string `json:"viewCount"`
			LikeCount    string `json:"likeCount"`
			CommentCount string `json:"commentCount"`
		}{
			ViewCount:    item.Statistics.ViewCount,
			LikeCount:    item.Statistics.LikeCount,
			CommentCount: item.Statistics.CommentCount,
		},
		Duration: item.ContentDetails.Duration,
		Tags:     item.Snippet.Tags,
	}

	return video, nil
}

func (y *YouTubeAdapter) ValidateConfiguration() error {
	if y.apiKey == "" {
		return fmt.Errorf("YouTube API key is required")
	}
	if y.channelID == "" {
		return fmt.Errorf("YouTube channel ID is required")
	}
	if y.maxResults <= 0 {
		return fmt.Errorf("max results must be greater than 0")
	}
	return nil
}
