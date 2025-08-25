package domain

import "time"

type Content struct {
	Reference       *ContentReference   `json:"reference"`
	CustomMetadata  *CustomMetadata     `json:"custom_metadata,omitempty"`
	BusinessLogic   *BusinessLogic      `json:"business_logic,omitempty"`
	UserInteractions []*UserInteraction `json:"user_interactions,omitempty"`
	YouTubeData     *YouTubeData       `json:"youtube_data,omitempty"`
}

func NewContent(reference *ContentReference) *Content {
	return &Content{
		Reference:       reference,
		UserInteractions: []*UserInteraction{},
	}
}

func (c *Content) AddCustomMetadata(metadata *CustomMetadata) {
	c.CustomMetadata = metadata
}

func (c *Content) AddBusinessLogic(logic *BusinessLogic) {
	c.BusinessLogic = logic
}

func (c *Content) AddUserInteraction(interaction *UserInteraction) {
	c.UserInteractions = append(c.UserInteractions, interaction)
}

func (c *Content) SetYouTubeData(data *YouTubeData) {
	c.YouTubeData = data
}

func (c *Content) GetEffectiveTitle() string {
	if c.CustomMetadata != nil && c.CustomMetadata.EditorTitle != "" {
		return c.CustomMetadata.EditorTitle
	}
	if c.YouTubeData != nil {
		return c.YouTubeData.Title
	}
	return "Untitled Content"
}

func (c *Content) GetEffectiveDescription() string {
	if c.CustomMetadata != nil && c.CustomMetadata.EditorDescription != "" {
		return c.CustomMetadata.EditorDescription
	}
	if c.YouTubeData != nil {
		return c.YouTubeData.Description
	}
	return "No description available"
}

func (c *Content) GetEffectiveTags() []string {
	if c.CustomMetadata != nil && len(c.CustomMetadata.EditorTags) > 0 {
		return c.CustomMetadata.EditorTags
	}
	if c.YouTubeData != nil {
		return c.YouTubeData.Tags
	}
	return []string{}
}

func (c *Content) GetEffectiveThumbnail() string {
	if c.CustomMetadata != nil && c.CustomMetadata.EditorThumbnail != "" {
		return c.CustomMetadata.EditorThumbnail
	}
	if c.YouTubeData != nil {
		return c.YouTubeData.ThumbnailURL
	}
	return ""
}

func (c *Content) IsPublished() bool {
	if c.BusinessLogic == nil {
		return false
	}
	return c.BusinessLogic.Status == ContentStatusPublished
}

func (c *Content) IsFeatured() bool {
	if c.BusinessLogic == nil {
		return false
	}
	return c.BusinessLogic.Status == ContentStatusFeatured
}

func (c *Content) HasAccessControl() bool {
	if c.BusinessLogic == nil {
		return false
	}
	return c.BusinessLogic.AccessControl != AccessControlPublic
}

func (c *Content) GetLastActivity() time.Time {
	var lastActivity time.Time
	
	if c.Reference != nil && c.Reference.LastUpdated.After(lastActivity) {
		lastActivity = c.Reference.LastUpdated
	}
	
	if c.CustomMetadata != nil && c.CustomMetadata.UpdatedAt.After(lastActivity) {
		lastActivity = c.CustomMetadata.UpdatedAt
	}
	
	if c.BusinessLogic != nil && c.BusinessLogic.UpdatedAt.After(lastActivity) {
		lastActivity = c.BusinessLogic.UpdatedAt
	}
	
	for _, interaction := range c.UserInteractions {
		if interaction.CreatedAt.After(lastActivity) {
			lastActivity = interaction.CreatedAt
		}
	}
	
	return lastActivity
}
