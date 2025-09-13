package usecase

import (
	"context"
	"fmt"
	"strings"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"

	"github.com/google/uuid"
)

type CampaignUsecase interface {
	CreateCampaign(ctx context.Context, campaign *entity.Campaign) error
	GetCampaign(ctx context.Context, id uuid.UUID) (*entity.Campaign, error)
	GetCampaignBySlug(ctx context.Context, slug string) (*entity.Campaign, error)
	GetCampaigns(ctx context.Context, limit, offset int) ([]*entity.Campaign, int64, error)
	GetCampaignsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Campaign, error)
	UpdateCampaign(ctx context.Context, campaign *entity.Campaign) error
	DeleteCampaign(ctx context.Context, id uuid.UUID) error
	SearchCampaigns(ctx context.Context, query string, limit, offset int) ([]*entity.Campaign, error)
}

type campaignUsecase struct {
	campaignRepo repository.CampaignRepository
	userRepo     repository.UserRepository
}

func NewCampaignUsecase(campaignRepo repository.CampaignRepository, userRepo repository.UserRepository) CampaignUsecase {
	return &campaignUsecase{
		campaignRepo: campaignRepo,
		userRepo:     userRepo,
	}
}

func (c *campaignUsecase) CreateCampaign(ctx context.Context, campaign *entity.Campaign) error {
	// Verify user exists
	_, err := c.userRepo.GetByID(ctx, campaign.UserID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Generate slug
	campaign.Slug = c.generateSlug(campaign.Name)

	// Ensure slug is unique
	for i := 1; ; i++ {
		existingCampaign, _ := c.campaignRepo.GetBySlug(ctx, campaign.Slug)
		if existingCampaign == nil {
			break
		}
		campaign.Slug = fmt.Sprintf("%s-%d", c.generateSlug(campaign.Name), i)
	}

	return c.campaignRepo.Create(ctx, campaign)
}

func (c *campaignUsecase) GetCampaign(ctx context.Context, id uuid.UUID) (*entity.Campaign, error) {
	return c.campaignRepo.GetByID(ctx, id)
}

func (c *campaignUsecase) GetCampaignBySlug(ctx context.Context, slug string) (*entity.Campaign, error) {
	return c.campaignRepo.GetBySlug(ctx, slug)
}

func (c *campaignUsecase) GetCampaigns(ctx context.Context, limit, offset int) ([]*entity.Campaign, int64, error) {
	campaigns, err := c.campaignRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := c.campaignRepo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	return campaigns, count, nil
}

func (c *campaignUsecase) GetCampaignsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Campaign, error) {
	return c.campaignRepo.GetByUserID(ctx, userID, limit, offset)
}

func (c *campaignUsecase) UpdateCampaign(ctx context.Context, campaign *entity.Campaign) error {
	existingCampaign, err := c.campaignRepo.GetByID(ctx, campaign.ID)
	if err != nil {
		return err
	}

	// Update allowed fields
	existingCampaign.Name = campaign.Name
	existingCampaign.ShortDescription = campaign.ShortDescription
	existingCampaign.Description = campaign.Description
	existingCampaign.GoalAmount = campaign.GoalAmount
	existingCampaign.Perks = campaign.Perks
	existingCampaign.Status = campaign.Status

	// Update slug if name changed
	if existingCampaign.Name != campaign.Name {
		existingCampaign.Slug = c.generateSlug(campaign.Name)
	}

	return c.campaignRepo.Update(ctx, existingCampaign)
}

func (c *campaignUsecase) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	return c.campaignRepo.Delete(ctx, id)
}

func (c *campaignUsecase) SearchCampaigns(ctx context.Context, query string, limit, offset int) ([]*entity.Campaign, error) {
	return c.campaignRepo.Search(ctx, query, limit, offset)
}

func (c *campaignUsecase) generateSlug(name string) string {
	// Convert to lowercase and replace spaces with hyphens
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")

	// Remove special characters except hyphens
	var result strings.Builder
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}

	return result.String()
}
