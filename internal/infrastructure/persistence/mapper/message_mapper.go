package mapper

import (
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/infrastructure/persistence/models"
)

func ToEntityMessage(m *models.CharityMessageModel) *entity.CharityMessage {
	return &entity.CharityMessage{
		ID:         m.ID,
		CharityID:  m.CharityID,
		DonationID: m.DonationID,
		Message:    m.Message,
	}
}

func FromEntityMessage(e *entity.CharityMessage) *models.CharityMessageModel {
	return &models.CharityMessageModel{
		ID:         e.ID,
		CharityID:  e.CharityID,
		DonationID: e.DonationID,
		Message:    e.Message,
	}
}

func ToEntityMessageSlice(m []*models.CharityMessageModel) []*entity.CharityMessage {
	entities := make([]*entity.CharityMessage, len(m))
	for i, model := range m {
		entities[i] = ToEntityMessage(model)
	}
	return entities
}

func FromEntityMessageSlice(e []*entity.CharityMessage) []*models.CharityMessageModel {
	models := make([]*models.CharityMessageModel, len(e))
	for i, entity := range e {
		models[i] = FromEntityMessage(entity)
	}
	return models
}
