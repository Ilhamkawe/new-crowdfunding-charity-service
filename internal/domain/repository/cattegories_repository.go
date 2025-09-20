package repository

import (
	"context"
	"crowdfunding-be/internal/domain/entity"

	"github.com/google/uuid"
)

type CategoriesRepository interface {
	GetAll(ctx context.Context) ([]*entity.Categories, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Categories, error)
	Create(ctx context.Context, categories *entity.Categories) error
	Update(ctx context.Context, categories *entity.Categories) error
	Delete(ctx context.Context, id uuid.UUID) error
}
