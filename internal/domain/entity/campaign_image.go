package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CampaignImage struct {
	ID         uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CampaignID uuid.UUID      `json:"campaign_id" gorm:"type:uuid;not null"`
	FileName   string         `json:"file_name" gorm:"not null" validate:"required"`
	IsPrimary  bool           `json:"is_primary" gorm:"default:false"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Campaign Campaign `json:"campaign,omitempty" gorm:"foreignKey:CampaignID"`
}

func (ci *CampaignImage) BeforeCreate(tx *gorm.DB) (err error) {
	if ci.ID == uuid.Nil {
		ci.ID = uuid.New()
	}
	return
}

func (CampaignImage) TableName() string {
	return "campaign_images"
}
