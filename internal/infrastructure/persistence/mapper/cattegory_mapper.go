package mapper

import (
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/infrastructure/persistence/models"
)

func ToEntityCategory(m *models.CategoriesModel) *entity.Categories {
	return &entity.Categories{
		ID:        m.ID,
		Name:      m.Name,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func FromEntityCategory(e *entity.Categories) *models.CategoriesModel {
	return &models.CategoriesModel{
		ID:        e.ID,
		Name:      e.Name,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
