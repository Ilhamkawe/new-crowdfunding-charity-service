package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CharityGalleries struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CharityID uuid.UUID      `json:"charity_id" gorm:"type:uuid;not null"`
	ImageUrl  string         `json:"image_url" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
