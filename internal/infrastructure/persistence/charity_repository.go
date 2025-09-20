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

type charityRepository struct {
	db *gorm.DB
}

func NewCharityRepository(db *gorm.DB) repository.CharityRepository {
	return &charityRepository{
		db: db,
	}
}

func (r *charityRepository) Create(ctx context.Context, charity *entity.Charity) error {
	model := mapper.FromEntity(charity)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return err
	}

	// Update entity with generated fields
	charity.ID = model.ID
	charity.CreatedAt = model.CreatedAt
	charity.UpdatedAt = model.UpdatedAt

	return nil
}

func (r *charityRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Charity, error) {
	var model models.CharityModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error
	if err != nil {
		return nil, err
	}
	return mapper.ToEntity(&model), nil
}

func (r *charityRepository) GetAll(ctx context.Context, limit, offset int) ([]*entity.Charity, error) {
	var models []*models.CharityModel
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	// Convert models to entities
	entities := mapper.ToEntitySlice(models)
	return entities, nil
}

func (r *charityRepository) Update(ctx context.Context, charity *entity.Charity) error {
	model := mapper.FromEntity(charity)

	if err := r.db.WithContext(ctx).Save(model).Error; err != nil {
		return err
	}

	// Update entity with generated fields
	charity.UpdatedAt = model.UpdatedAt

	return nil
}

func (r *charityRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.CharityModel{}, id).Error
}

func (r *charityRepository) GetAllByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Charity, error) {
	var models []*models.CharityModel
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	// Convert models to entities
	entities := mapper.ToEntitySlice(models)
	return entities, nil
}

func (r *charityRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.CharityModel{}).Count(&count).Error
	return count, err
}

func (r *charityRepository) Filter(ctx context.Context, filter *entity.Charity) ([]*entity.Charity, error) {
	var models []*models.CharityModel
	query := r.db.WithContext(ctx)

	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	err := query.Find(&models).Error
	if err != nil {
		return nil, err
	}
	// Convert models to entities
	entities := mapper.ToEntitySlice(models)
	return entities, nil
}

func (r *charityRepository) GetWithFilter(ctx context.Context, filter *entity.CharityFilter) ([]*entity.Charity, error) {
	var models []*models.CharityModel
	query := r.db.WithContext(ctx)

	// Apply filters
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	// Apply sorting
	if filter.SortBy != "" {
		orderClause := filter.SortBy
		if filter.SortDir == "desc" {
			orderClause += " DESC"
		} else {
			orderClause += " ASC"
		}
		query = query.Order(orderClause)
	}

	// Apply pagination
	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&models).Error
	if err != nil {
		return nil, err
	}
	// Convert models to entities
	entities := mapper.ToEntitySlice(models)
	return entities, nil
}

func (r *charityRepository) CountWithFilter(ctx context.Context, filter *entity.CharityFilter) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.CharityModel{})

	// Apply filters
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	err := query.Count(&count).Error
	return count, err
}

// GetByIDWithGalleries retrieves a charity by ID with its galleries
func (r *charityRepository) GetByIDWithGalleries(ctx context.Context, id uuid.UUID) (*entity.Charity, error) {
	var model models.CharityModel
	err := r.db.WithContext(ctx).
		Preload("Galleries").
		Preload("Category").
		Where("id = ?", id).
		First(&model).Error
	if err != nil {
		return nil, err
	}
	return mapper.ToEntity(&model), nil
}

// GetAllWithGalleries retrieves all charities with their galleries
func (r *charityRepository) GetAllWithGalleries(ctx context.Context, limit, offset int) ([]*entity.Charity, error) {
	var models []*models.CharityModel
	err := r.db.WithContext(ctx).
		Preload("Galleries").
		Preload("Category").
		Limit(limit).
		Offset(offset).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	// Convert models to entities
	entities := mapper.ToEntitySlice(models)
	return entities, nil
}

// GetWithFilterAndGalleries retrieves charities with filter and galleries
func (r *charityRepository) GetWithFilterAndGalleries(ctx context.Context, filter *entity.CharityFilter) ([]*entity.Charity, error) {
	var models []*models.CharityModel
	query := r.db.WithContext(ctx).Preload("Galleries").Preload("Category")

	// Apply filters
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	// Apply sorting
	if filter.SortBy != "" {
		orderClause := filter.SortBy
		if filter.SortDir == "desc" {
			orderClause += " DESC"
		} else {
			orderClause += " ASC"
		}
		query = query.Order(orderClause)
	}

	// Apply pagination
	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&models).Error
	if err != nil {
		return nil, err
	}

	// Convert models to entities
	entities := mapper.ToEntitySlice(models)
	return entities, nil
}

// getCategoryIDByName looks up category ID by name
func (r *charityRepository) getCategoryIDByName(ctx context.Context, categoryName string) (uuid.UUID, error) {
	var category models.CategoriesModel
	err := r.db.WithContext(ctx).
		Where("name = ?", categoryName).
		First(&category).Error
	if err != nil {
		return uuid.Nil, err
	}
	return category.ID, nil
}
