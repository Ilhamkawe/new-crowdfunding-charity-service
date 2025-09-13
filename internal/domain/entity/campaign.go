package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Campaign struct {
	ID               uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID           uuid.UUID      `json:"user_id" gorm:"type:uuid;not null"`
	Name             string         `json:"name" gorm:"not null" validate:"required,min=3,max=100"`
	ShortDescription string         `json:"short_description" gorm:"not null" validate:"required,min=10,max=200"`
	Description      string         `json:"description" gorm:"type:text;not null" validate:"required,min=20"`
	GoalAmount       int            `json:"goal_amount" gorm:"not null" validate:"required,min=1"`
	CurrentAmount    int            `json:"current_amount" gorm:"default:0"`
	Perks            string         `json:"perks,omitempty"`
	BackerCount      int            `json:"backer_count" gorm:"default:0"`
	Status           string         `json:"status" gorm:"default:active" validate:"oneof=active inactive completed"`
	Slug             string         `json:"slug" gorm:"uniqueIndex;not null"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	User           User            `json:"user,omitempty" gorm:"foreignKey:UserID"`
	CampaignImages []CampaignImage `json:"campaign_images,omitempty" gorm:"foreignKey:CampaignID"`
	Transactions   []Transaction   `json:"transactions,omitempty" gorm:"foreignKey:CampaignID"`
}

func (c *Campaign) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}

func (Campaign) TableName() string {
	return "campaigns"
}
