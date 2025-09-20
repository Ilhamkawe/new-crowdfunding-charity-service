package persistence

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type charityGalleryRepository struct {
	db *gorm.DB
}

// Create implements repository.CharityGalleriesRepository.
func (c *charityGalleryRepository) Create(ctx context.Context, charityGalleries *entity.CharityGalleries) error {
	panic("unimplemented")
}

// Delete implements repository.CharityGalleriesRepository.
func (c *charityGalleryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	panic("unimplemented")
}

// GetAll implements repository.CharityGalleriesRepository.
func (c *charityGalleryRepository) GetAll(ctx context.Context) ([]*entity.CharityGalleries, error) {
	panic("unimplemented")
}

// GetByCharityID implements repository.CharityGalleriesRepository.
func (c *charityGalleryRepository) GetByCharityID(ctx context.Context, charityID uuid.UUID) ([]*entity.CharityGalleries, error) {
	panic("unimplemented")
}

// GetByID implements repository.CharityGalleriesRepository.
func (c *charityGalleryRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.CharityGalleries, error) {
	panic("unimplemented")
}

// Update implements repository.CharityGalleriesRepository.
func (c *charityGalleryRepository) Update(ctx context.Context, charityGalleries *entity.CharityGalleries) error {
	panic("unimplemented")
}

func NewCharityGalleryRepository(db *gorm.DB) repository.CharityGalleriesRepository {
	return &charityGalleryRepository{db: db}
}
