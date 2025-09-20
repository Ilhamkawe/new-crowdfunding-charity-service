package usecase

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/service"
)

type CharityUsecase interface {
	GetCharitiesWithFilter(ctx context.Context, filter *entity.CharityFilter) (*entity.CharityResponse, error)
	GetCharityByID(ctx context.Context, id string) (*entity.Charity, error)
	CreateCharity(ctx context.Context, charity *entity.Charity) error
	UpdateCharity(ctx context.Context, charity *entity.Charity) error
	DeleteCharity(ctx context.Context, id string) error
}

type charityUsecase struct {
	charityService service.CharityService
}

func NewCharityUsecase(charityService service.CharityService) CharityUsecase {
	return &charityUsecase{
		charityService: charityService,
	}
}

func (u *charityUsecase) GetCharitiesWithFilter(ctx context.Context, filter *entity.CharityFilter) (*entity.CharityResponse, error) {
	return u.charityService.GetCharitiesWithFilter(ctx, filter)
}

func (u *charityUsecase) GetCharityByID(ctx context.Context, id string) (*entity.Charity, error) {
	return u.charityService.GetCharityByID(ctx, id)
}

func (u *charityUsecase) CreateCharity(ctx context.Context, charity *entity.Charity) error {
	return u.charityService.CreateCharity(ctx, charity)
}

func (u *charityUsecase) UpdateCharity(ctx context.Context, charity *entity.Charity) error {
	return u.charityService.UpdateCharity(ctx, charity)
}

func (u *charityUsecase) DeleteCharity(ctx context.Context, id string) error {
	return u.charityService.DeleteCharity(ctx, id)
}
