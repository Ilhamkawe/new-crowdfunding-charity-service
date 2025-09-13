package persistence

import (
	"context"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type campaignRepository struct {
	db *gorm.DB
}

func NewCampaignRepository(db *gorm.DB) repository.CampaignRepository {
	return &campaignRepository{db: db}
}

func (r *campaignRepository) Create(ctx context.Context, campaign *entity.Campaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

func (r *campaignRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Campaign, error) {
	var campaign entity.Campaign
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("CampaignImages").
		Where("id = ?", id).
		First(&campaign).Error
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *campaignRepository) GetBySlug(ctx context.Context, slug string) (*entity.Campaign, error) {
	var campaign entity.Campaign
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("CampaignImages").
		Where("slug = ?", slug).
		First(&campaign).Error
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *campaignRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Campaign, error) {
	var campaigns []*entity.Campaign
	err := r.db.WithContext(ctx).
		Preload("CampaignImages").
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&campaigns).Error
	return campaigns, err
}

func (r *campaignRepository) Update(ctx context.Context, campaign *entity.Campaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

func (r *campaignRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Campaign{}).Error
}

func (r *campaignRepository) GetAll(ctx context.Context, limit, offset int) ([]*entity.Campaign, error) {
	var campaigns []*entity.Campaign
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("CampaignImages").
		Limit(limit).
		Offset(offset).
		Find(&campaigns).Error
	return campaigns, err
}

func (r *campaignRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Campaign{}).Count(&count).Error
	return count, err
}

func (r *campaignRepository) Search(ctx context.Context, query string, limit, offset int) ([]*entity.Campaign, error) {
	var campaigns []*entity.Campaign
	searchQuery := "%" + query + "%"
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("CampaignImages").
		Where("name ILIKE ? OR short_description ILIKE ?", searchQuery, searchQuery).
		Limit(limit).
		Offset(offset).
		Find(&campaigns).Error
	return campaigns, err
}
