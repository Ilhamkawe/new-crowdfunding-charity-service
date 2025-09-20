package service

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"
	"math"

	"github.com/google/uuid"
)

type CharityService interface {
	CreateCharity(ctx context.Context, charity *entity.Charity) error
	GetCharityByID(ctx context.Context, id string) (*entity.Charity, error)
	GetCharitiesWithFilter(ctx context.Context, filter *entity.CharityFilter) (*entity.CharityResponse, error)
	UpdateCharity(ctx context.Context, charity *entity.Charity) error
	DeleteCharity(ctx context.Context, id string) error
}

type charityService struct {
	charityRepo repository.CharityRepository
}

func NewCharityService(charityRepo repository.CharityRepository) CharityService {
	return &charityService{
		charityRepo: charityRepo,
	}
}

func (s *charityService) CreateCharity(ctx context.Context, charity *entity.Charity) error {
	return s.charityRepo.Create(ctx, charity)
}

func (s *charityService) GetCharityByID(ctx context.Context, id string) (*entity.Charity, error) {
	// Parse UUID from string
	uuid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	return s.charityRepo.GetByID(ctx, uuid)
}

func (s *charityService) GetCharitiesWithFilter(ctx context.Context, filter *entity.CharityFilter) (*entity.CharityResponse, error) {
	// Validate and set defaults
	filter.ValidateAndSetDefaults()

	// Get charities with filter
	charities, err := s.charityRepo.GetWithFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Get total count with filter
	total, err := s.charityRepo.CountWithFilter(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Calculate pagination info
	page := (filter.Offset / filter.Limit) + 1
	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))

	response := &entity.CharityResponse{
		Data:       charities,
		Total:      total,
		Page:       page,
		PerPage:    filter.Limit,
		TotalPages: totalPages,
	}

	return response, nil
}

func (s *charityService) UpdateCharity(ctx context.Context, charity *entity.Charity) error {
	return s.charityRepo.Update(ctx, charity)
}

func (s *charityService) DeleteCharity(ctx context.Context, id string) error {
	// Parse UUID from string
	uuid, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	return s.charityRepo.Delete(ctx, uuid)
}
