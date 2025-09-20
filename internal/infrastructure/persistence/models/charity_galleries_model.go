package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CharityGalleriesModel struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	CharityID uuid.UUID      `json:"charity_id" gorm:"type:uuid;not null"`
	ImageUrl  string         `json:"image_url" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *CharityGalleriesModel) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}

func (CharityGalleriesModel) TableName() string {
	return "charity.charity_galleries"
}
