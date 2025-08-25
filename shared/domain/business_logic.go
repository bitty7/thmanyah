package domain

import (
	"time"

	"gorm.io/gorm"
)

type BusinessLogic struct {
	ID            string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ContentRefID  string         `json:"content_ref_id" gorm:"not null;type:uuid;uniqueIndex"`
	
	Status        string         `json:"status" gorm:"not null;type:varchar(50);default:'draft';check:status IN ('draft', 'published', 'featured', 'archived')"`
	PublishDate   *time.Time     `json:"publish_date" gorm:"type:timestamp with time zone"`
	FeaturedUntil *time.Time     `json:"featured_until" gorm:"type:timestamp with time zone"`
	
	AccessControl string         `json:"access_control" gorm:"not null;type:varchar(50);default:'public';check:access_control IN ('public', 'premium', 'restricted')"`
	
	PriorityScore int            `json:"priority_score" gorm:"not null;default:0;check:priority_score >= 0 AND priority_score <= 100"`
	ContentOwner  string         `json:"content_owner" gorm:"type:varchar(255)"`
	
	ApprovalStatus string        `json:"approval_status" gorm:"not null;type:varchar(50);default:'pending';check:approval_status IN ('pending', 'approved', 'rejected')"`
	
	CreatedAt     time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	
	ContentReference *ContentReference `json:"content_reference,omitempty" gorm:"foreignKey:ContentRefID;constraint:OnDelete:CASCADE"`
}

func (BusinessLogic) TableName() string {
	return "business_logic"
}
