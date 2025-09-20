package repository

import (
	"context"
	"crowdfunding-be/internal/domain/entity"

	"github.com/google/uuid"
)

type CharityMessageRepository interface {
	GetAll(ctx context.Context) ([]*entity.CharityMessage, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.CharityMessage, error)
	GetByCharityID(ctx context.Context, charityID uuid.UUID) ([]*entity.CharityMessage, error)
	GetByDonationID(ctx context.Context, donationID uuid.UUID) ([]*entity.CharityMessage, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.CharityMessage, error)
	Create(ctx context.Context, charityMessage *entity.CharityMessage) error
	Update(ctx context.Context, charityMessage *entity.CharityMessage) error
	Delete(ctx context.Context, id uuid.UUID) error
}
