package domain

import "time"

type YouTubeData struct {
	VideoID      string    `json:"video_id"`
	ChannelID    string    `json:"channel_id"`
	ChannelTitle string    `json:"channel_title"`
	
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Tags         []string  `json:"tags"`
	Category     string    `json:"category"`
	Language     string    `json:"language"`
	
	ThumbnailURL string    `json:"thumbnail_url"`
	Duration     string    `json:"duration"`
	Definition   string    `json:"definition"`
	
	ViewCount    int64     `json:"view_count"`
	LikeCount    int64     `json:"like_count"`
	CommentCount int64     `json:"comment_count"`
	ShareCount   int64     `json:"share_count"`
	
	PublishedAt  time.Time `json:"published_at"`
	LastUpdated  time.Time `json:"last_updated"`
	
	PrivacyStatus string   `json:"privacy_status"`
	Embeddable    bool     `json:"embeddable"`
	License       string   `json:"license"`
	
	CountryRestriction []string `json:"country_restriction,omitempty"`
	ContentRating      string   `json:"content_rating,omitempty"`
}

func (y *YouTubeData) IsAvailable() bool {
	return y.PrivacyStatus == "public" && y.Embeddable
}

func (y *YouTubeData) IsRecent() bool {
	return time.Since(y.PublishedAt) < 30*24*time.Hour
}

func (y *YouTubeData) GetEngagementRate() float64 {
	if y.ViewCount == 0 {
		return 0
	}
	return float64(y.LikeCount+y.CommentCount) / float64(y.ViewCount) * 100
}
