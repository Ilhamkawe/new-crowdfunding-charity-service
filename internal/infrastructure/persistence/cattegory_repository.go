package persistence

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"
	"crowdfunding-be/internal/infrastructure/persistence/mapper"
	"crowdfunding-be/internal/infrastructure/persistence/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type categoriesRepository struct {
	db *gorm.DB
}

// Create implements repository.CategoriesRepository.
func (c *categoriesRepository) Create(ctx context.Context, categories *entity.Categories) error {
	model := mapper.FromEntityCategory(categories)
	if err := c.db.WithContext(ctx).Create(model).Error; err != nil {
		return err
	}
	categories.ID = model.ID
	categories.CreatedAt = model.CreatedAt
	categories.UpdatedAt = model.UpdatedAt
	return nil
}

// Delete implements repository.CategoriesRepository.
func (c *categoriesRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := c.db.WithContext(ctx).Delete(&models.CategoriesModel{}, id).Error; err != nil {
		return err
	}
	return nil
}

// GetAll implements repository.CategoriesRepository.
func (c *categoriesRepository) GetAll(ctx context.Context) ([]*entity.Categories, error) {
	var models []*models.CategoriesModel
	if err := c.db.WithContext(ctx).Find(&models).Error; err != nil {
		return nil, err
	}

	entities := make([]*entity.Categories, len(models))
	for i, model := range models {
		entities[i] = mapper.ToEntityCategory(model)
	}
	return entities, nil
}

// GetByID implements repository.CategoriesRepository.
func (c *categoriesRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Categories, error) {
	var model models.CategoriesModel
	if err := c.db.WithContext(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		return nil, err
	}
	return mapper.ToEntityCategory(&model), nil
}

// Update implements repository.CategoriesRepository.
func (c *categoriesRepository) Update(ctx context.Context, categories *entity.Categories) error {
	model := mapper.FromEntityCategory(categories)
	if err := c.db.WithContext(ctx).Save(model).Error; err != nil {
		return err
	}

	// Update entity dengan nilai yang di-generate
	categories.UpdatedAt = model.UpdatedAt
	return nil
}

func NewCategoriesRepository(db *gorm.DB) repository.CategoriesRepository {
	return &categoriesRepository{
		db: db,
	}
}
