package persistence

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type charityMessageRepository struct {
	db *gorm.DB
}

// Create implements repository.CharityMessageRepository.
func (c *charityMessageRepository) Create(ctx context.Context, charityMessage *entity.CharityMessage) error {
	panic("unimplemented")
}

// Delete implements repository.CharityMessageRepository.
func (c *charityMessageRepository) Delete(ctx context.Context, id uuid.UUID) error {
	panic("unimplemented")
}

// GetAll implements repository.CharityMessageRepository.
func (c *charityMessageRepository) GetAll(ctx context.Context) ([]*entity.CharityMessage, error) {
	panic("unimplemented")
}

// GetByCharityID implements repository.CharityMessageRepository.
func (c *charityMessageRepository) GetByCharityID(ctx context.Context, charityID uuid.UUID) ([]*entity.CharityMessage, error) {
	panic("unimplemented")
}

// GetByDonationID implements repository.CharityMessageRepository.
func (c *charityMessageRepository) GetByDonationID(ctx context.Context, donationID uuid.UUID) ([]*entity.CharityMessage, error) {
	panic("unimplemented")
}

// GetByID implements repository.CharityMessageRepository.
func (c *charityMessageRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.CharityMessage, error) {
	panic("unimplemented")
}

// GetByUserID implements repository.CharityMessageRepository.
func (c *charityMessageRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.CharityMessage, error) {
	panic("unimplemented")
}

// Update implements repository.CharityMessageRepository.
func (c *charityMessageRepository) Update(ctx context.Context, charityMessage *entity.CharityMessage) error {
	panic("unimplemented")
}

func NewCharityMessageRepository(db *gorm.DB) repository.CharityMessageRepository {
	return &charityMessageRepository{db: db}
}
