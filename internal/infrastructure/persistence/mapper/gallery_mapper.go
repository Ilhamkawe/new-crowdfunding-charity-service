package mapper

import (
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/infrastructure/persistence/models"
)

func ToEntityGallery(m *models.CharityGalleriesModel) *entity.CharityGalleries {
	return &entity.CharityGalleries{
		ID:        m.ID,
		CharityID: m.CharityID,
		ImageUrl:  m.ImageUrl,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func FromEntityGallery(e *entity.CharityGalleries) *models.CharityGalleriesModel {
	return &models.CharityGalleriesModel{
		ID:        e.ID,
		CharityID: e.CharityID,
		ImageUrl:  e.ImageUrl,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func ToEntityGallerySlice(m []*models.CharityGalleriesModel) []*entity.CharityGalleries {
	entities := make([]*entity.CharityGalleries, len(m))
	for i, model := range m {
		entities[i] = ToEntityGallery(model)
	}
	return entities
}

func FromEntityGallerySlice(e []*entity.CharityGalleries) []*models.CharityGalleriesModel {
	models := make([]*models.CharityGalleriesModel, len(e))
	for i, entity := range e {
		models[i] = FromEntityGallery(entity)
	}
	return models
}
