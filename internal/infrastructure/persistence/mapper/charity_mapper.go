package mapper

import (
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/infrastructure/persistence/models"
)

// ToEntity converts CharityModel to entity.Charity
func ToEntity(m *models.CharityModel) *entity.Charity {
	charity := &entity.Charity{
		ID:               m.ID,
		Name:             m.Name,
		Description:      m.Description,
		Image:            m.Image,
		ShortDescription: m.ShortDescription,
		GoalAmount:       m.GoalAmount,
		CurrentAmount:    m.CurrentAmount,
		Status:           m.Status,
		StartDate:        m.StartDate,
		EndDate:          m.EndDate,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}

	// Convert category from model to entity
	if m.Category != nil {
		charity.Category = m.Category.Name
	} else {
		// Fallback jika category tidak di-preload
		charity.Category = "Unknown"
	}

	// Convert galleries if they exist
	if len(m.Galleries) > 0 {
		charity.Galleries = make([]*entity.CharityGalleries, len(m.Galleries))
		for i, gallery := range m.Galleries {
			charity.Galleries[i] = ToEntityGallery(gallery)
		}
	}

	return charity
}

// FromEntity converts entity.Charity to CharityModel
func FromEntity(charity *entity.Charity) *models.CharityModel {
	m := &models.CharityModel{}
	m.ID = charity.ID
	m.Name = charity.Name
	m.Description = charity.Description
	m.Image = charity.Image
	m.ShortDescription = charity.ShortDescription
	m.GoalAmount = charity.GoalAmount
	m.CurrentAmount = charity.CurrentAmount
	m.Status = charity.Status
	m.StartDate = charity.StartDate
	m.EndDate = charity.EndDate
	m.CreatedAt = charity.CreatedAt
	m.UpdatedAt = charity.UpdatedAt

	// Note: CategoryId should be set separately when creating/updating
	// This is because entity only has category name, not ID
	// You might need to look up the category ID by name

	return m
}

// ToEntitySlice converts slice of CharityModel to slice of entity.Charity
func ToEntitySlice(models []*models.CharityModel) []*entity.Charity {
	entities := make([]*entity.Charity, len(models))
	for i, model := range models {
		entities[i] = ToEntity(model)
	}
	return entities
}

// FromEntitySlice converts slice of entity.Charity to slice of CharityModel
func FromEntitySlice(entities []*entity.Charity) []*models.CharityModel {
	models := make([]*models.CharityModel, len(entities))
	for i, entity := range entities {
		models[i] = FromEntity(entity)
	}
	return models
}
