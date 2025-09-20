package repository

import (
	"context"
	"crowdfunding-be/internal/domain/entity"

	"github.com/google/uuid"
)

type CharityRepository interface {
	Create(ctx context.Context, charity *entity.Charity) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Charity, error)
	GetAll(ctx context.Context, limit, offset int) ([]*entity.Charity, error)
	Update(ctx context.Context, charity *entity.Charity) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAllByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Charity, error)
	Count(ctx context.Context) (int64, error)
	Filter(ctx context.Context, filter *entity.Charity) ([]*entity.Charity, error)
	// New methods for advanced filtering
	GetWithFilter(ctx context.Context, filter *entity.CharityFilter) ([]*entity.Charity, error)
	CountWithFilter(ctx context.Context, filter *entity.CharityFilter) (int64, error)
	// Methods with galleries
	GetByIDWithGalleries(ctx context.Context, id uuid.UUID) (*entity.Charity, error)
	GetAllWithGalleries(ctx context.Context, limit, offset int) ([]*entity.Charity, error)
	GetWithFilterAndGalleries(ctx context.Context, filter *entity.CharityFilter) ([]*entity.Charity, error)
}
