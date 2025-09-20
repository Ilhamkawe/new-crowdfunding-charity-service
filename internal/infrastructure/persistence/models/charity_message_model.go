package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CharityMessageModel struct {
	ID         uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID     uuid.UUID      `json:"user_id" gorm:"type:uuid;not null"`
	CharityID  uuid.UUID      `json:"charity_id" gorm:"type:uuid;not null"`
	DonationID uuid.UUID      `json:"donation_id" gorm:"type:uuid;not null"`
	Message    string         `json:"message" gorm:"not null" validate:"required,min=2,max=100"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *CharityMessageModel) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}

func (CharityMessageModel) TableName() string {
	return "charity.charity_messages"
}
