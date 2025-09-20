package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Charity represents the business entity for charity
type Charity struct {
	ID               uuid.UUID           `json:"id"`
	Name             string              `json:"name" validate:"required,min=2,max=100"`
	Description      string              `json:"description" validate:"required,min=2,max=100"`
	Image            string              `json:"image,omitempty"`
	ShortDescription string              `json:"short_description" validate:"required,min=2,max=100"`
	Category         string              `json:"category" validate:"required,min=2,max=50"`
	GoalAmount       int                 `json:"goal_amount" validate:"required,min=0"`
	CurrentAmount    int                 `json:"current_amount" validate:"required,min=0"`
	Status           string              `json:"status" validate:"required,min=2,max=100"`
	StartDate        time.Time           `json:"start_date" validate:"required"`
	EndDate          time.Time           `json:"end_date" validate:"required"`
	CreatedAt        time.Time           `json:"created_at"`
	UpdatedAt        time.Time           `json:"updated_at"`
	Galleries        []*CharityGalleries `json:"galleries,omitempty"`
}

// Business methods

// IsActive checks if the charity is currently active
func (c *Charity) IsActive() bool {
	return c.Status == "active"
}

// IsExpired checks if the charity has expired
func (c *Charity) IsExpired() bool {
	return time.Now().After(c.EndDate)
}

// ProgressPercentage calculates the progress percentage of the charity
func (c *Charity) ProgressPercentage() float64 {
	if c.GoalAmount == 0 {
		return 0
	}
	return float64(c.CurrentAmount) / float64(c.GoalAmount) * 100
}

// CanAcceptDonation checks if the charity can accept donations
func (c *Charity) CanAcceptDonation() bool {
	return c.IsActive() && !c.IsExpired() && c.ProgressPercentage() < 100
}

// UpdateProgress updates the current amount and returns error if invalid
func (c *Charity) UpdateProgress(amount int) error {
	if !c.CanAcceptDonation() {
		return ErrCharityCannotAcceptDonation
	}
	if amount <= 0 {
		return ErrInvalidAmount
	}
	c.CurrentAmount += amount
	return nil
}

// IsCompleted checks if the charity has reached its goal
func (c *Charity) IsCompleted() bool {
	return c.CurrentAmount >= c.GoalAmount
}

// DaysRemaining calculates the number of days remaining
func (c *Charity) DaysRemaining() int {
	if c.IsExpired() {
		return 0
	}
	remaining := time.Until(c.EndDate)
	return int(remaining.Hours() / 24)
}

// Validation errors
var (
	ErrCharityCannotAcceptDonation = errors.New("charity cannot accept donations")
	ErrInvalidAmount               = errors.New("invalid amount")
)
