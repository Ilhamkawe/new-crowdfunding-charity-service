package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID         uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CampaignID uuid.UUID      `json:"campaign_id" gorm:"type:uuid;not null"`
	UserID     uuid.UUID      `json:"user_id" gorm:"type:uuid;not null"`
	Amount     int            `json:"amount" gorm:"not null" validate:"required,min=1"`
	Status     string         `json:"status" gorm:"default:pending" validate:"oneof=pending paid cancelled"`
	Code       string         `json:"code" gorm:"uniqueIndex;not null"`
	PaymentURL string         `json:"payment_url,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	Campaign Campaign `json:"campaign,omitempty" gorm:"foreignKey:CampaignID"`
	User     User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return
}

func (Transaction) TableName() string {
	return "transactions"
}
