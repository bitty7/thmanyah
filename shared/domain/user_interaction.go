package domain

import (
	"time"

	"gorm.io/gorm"
)

type UserInteraction struct {
	ID              string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ContentRefID    string         `json:"content_ref_id" gorm:"not null;type:uuid;index"`
	UserID          string         `json:"user_id" gorm:"not null;type:varchar(255);index"`
	InteractionType string         `json:"interaction_type" gorm:"not null;type:varchar(50);check:interaction_type IN ('view', 'like', 'favorite', 'share', 'comment');index"`
	Rating          *int           `json:"rating" gorm:"type:integer;check:rating >= 1 AND rating <= 5"`
	WatchProgress   *int           `json:"watch_progress" gorm:"type:integer;check:watch_progress >= 0 AND watch_progress <= 100"`
	FavoriteNote    string         `json:"favorite_note" gorm:"type:text"`
	
	CreatedAt       time.Time      `json:"created_at" gorm:"autoCreateTime;index"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	
	ContentReference *ContentReference `json:"content_reference,omitempty" gorm:"foreignKey:ContentRefID;constraint:OnDelete:CASCADE"`
}

func (UserInteraction) TableName() string {
	return "user_interactions"
}
