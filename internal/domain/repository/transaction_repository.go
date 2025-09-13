package repository

import (
	"context"

	"crowdfunding-be/internal/domain/entity"

	"github.com/google/uuid"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction *entity.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Transaction, error)
	GetByCode(ctx context.Context, code string) (*entity.Transaction, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Transaction, error)
	GetByCampaignID(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]*entity.Transaction, error)
	Update(ctx context.Context, transaction *entity.Transaction) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAll(ctx context.Context, limit, offset int) ([]*entity.Transaction, error)
	Count(ctx context.Context) (int64, error)
}
