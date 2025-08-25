package sources

import (
	"thmanyah/shared/config"
)

type SourceAdapterFactory struct {
	YouTubeAdapter *YouTubeAdapter
}

func NewSourceAdapterFactory(cfg *config.Config) *SourceAdapterFactory {
	youtubeAdapter := NewYouTubeAdapter(
		cfg.YouTube.APIKey,
		cfg.YouTube.ChannelID,
		cfg.YouTube.MaxResults,
	)

	return &SourceAdapterFactory{
		YouTubeAdapter: youtubeAdapter,
	}
}
