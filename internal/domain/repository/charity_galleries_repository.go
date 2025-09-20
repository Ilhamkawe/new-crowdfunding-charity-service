package repository

import (
	"context"
	"crowdfunding-be/internal/domain/entity"

	"github.com/google/uuid"
)

type CharityGalleriesRepository interface {
	GetAll(ctx context.Context) ([]*entity.CharityGalleries, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.CharityGalleries, error)
	GetByCharityID(ctx context.Context, charityID uuid.UUID) ([]*entity.CharityGalleries, error)
	Create(ctx context.Context, charityGalleries *entity.CharityGalleries) error
	Update(ctx context.Context, charityGalleries *entity.CharityGalleries) error
	Delete(ctx context.Context, id uuid.UUID) error
}
