package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CharityModel represents the database model for charity
type CharityModel struct {
	ID               uuid.UUID                `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name             string                   `gorm:"not null;size:100"`
	Description      string                   `gorm:"not null;type:text"`
	Image            string                   `gorm:"size:255"`
	ShortDescription string                   `gorm:"not null;size:200"`
	CategoryId       uuid.UUID                `gorm:"not null"`
	GoalAmount       int                      `gorm:"not null"`
	CurrentAmount    int                      `gorm:"not null"`
	Status           string                   `gorm:"not null;size:50"`
	StartDate        time.Time                `gorm:"not null"`
	EndDate          time.Time                `gorm:"not null"`
	CreatedAt        time.Time                `gorm:"autoCreateTime"`
	UpdatedAt        time.Time                `gorm:"autoUpdateTime"`
	DeletedAt        gorm.DeletedAt           `gorm:"index"`
	Category         *CategoriesModel         `gorm:"foreignKey:CategoryId"`
	Galleries        []*CharityGalleriesModel `gorm:"foreignKey:CharityID"`
}

// TableName returns the table name for CharityModel
func (CharityModel) TableName() string {
	return "charity.charities"
}

// BeforeCreate hook for GORM
func (u *CharityModel) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return
}
