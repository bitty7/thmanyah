package domain

import (
	"time"

	"gorm.io/gorm"
)

type CustomMetadata struct {
	ID                string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ContentRefID      string         `json:"content_ref_id" gorm:"not null;type:uuid;uniqueIndex"`
	
	EditorTitle       string         `json:"editor_title" gorm:"type:varchar(500)"`
	EditorDescription string         `json:"editor_description" gorm:"type:text"`
	EditorTags        []string       `json:"editor_tags" gorm:"type:text[]"`
	EditorCategory    string         `json:"editor_category" gorm:"type:varchar(100)"`
	LanguageOverride  string         `json:"language_override" gorm:"type:varchar(10);check:language_override IN ('ar', 'en', 'ar-en')"`
	EditorThumbnail   string         `json:"editor_thumbnail" gorm:"type:text"`
	
	CreatedAt         time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt         gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	
	ContentReference  *ContentReference `json:"content_reference,omitempty" gorm:"foreignKey:ContentRefID;constraint:OnDelete:CASCADE"`
}

func (CustomMetadata) TableName() string {
	return "custom_metadata"
}
