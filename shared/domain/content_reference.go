package domain

import (
	"time"

	"gorm.io/gorm"
)

type ContentReference struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ExternalID  string         `json:"external_id" gorm:"not null;type:text;uniqueIndex:idx_external_id_source_type"`
	SourceType  string         `json:"source_type" gorm:"not null;type:varchar(50);check:source_type IN ('youtube', 'apple_podcasts', 'spotify');uniqueIndex:idx_external_id_source_type"`
	URL         string         `json:"url" gorm:"not null;type:text"`
	ImportDate  time.Time      `json:"import_date" gorm:"not null;default:CURRENT_TIMESTAMP"`
	LastUpdated time.Time      `json:"last_updated" gorm:"not null;default:CURRENT_TIMESTAMP"`
	
	CreatedAt   time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	
	CustomMetadata  *CustomMetadata  `json:"custom_metadata,omitempty" gorm:"foreignKey:ContentRefID;constraint:OnDelete:CASCADE"`
	BusinessLogic   *BusinessLogic   `json:"business_logic,omitempty" gorm:"foreignKey:ContentRefID;constraint:OnDelete:CASCADE"`
	UserInteractions []*UserInteraction `json:"user_interactions,omitempty" gorm:"foreignKey:ContentRefID;constraint:OnDelete:CASCADE"`
}

func (ContentReference) TableName() string {
	return "content_references"
}
