# Adding a New Domain Service

This guide explains how to add a new domain service (e.g., Article Service) to your Clean Architecture project. We'll use an Article service as an example, but the same principles apply to any new domain.

## Table of Contents

1. [Overview](#overview)
2. [Step-by-Step Implementation](#step-by-step-implementation)
3. [File Structure](#file-structure)
4. [Testing the New Service](#testing-the-new-service)
5. [Best Practices](#best-practices)

## Overview

When adding a new domain service, you need to follow the Clean Architecture layers:

1. **Domain Layer** - Define entities and repository interfaces
2. **Use Case Layer** - Implement business logic
3. **Infrastructure Layer** - Implement data persistence and HTTP handlers
4. **Presentation Layer** - Define routes and wire everything together

## Step-by-Step Implementation

### Step 1: Create the Domain Entity

First, create the entity that represents your domain object.

**File:** `internal/domain/entity/article.go`

```go
package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Article struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID      uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	Title       string    `json:"title" gorm:"not null" validate:"required,min=5,max=200"`
	Slug        string    `json:"slug" gorm:"uniqueIndex;not null"`
	Content     string    `json:"content" gorm:"type:text;not null" validate:"required,min=50"`
	Summary     string    `json:"summary" gorm:"not null" validate:"required,min=20,max=500"`
	Status      string    `json:"status" gorm:"default:draft" validate:"oneof=draft published archived"`
	Tags        string    `json:"tags,omitempty"`
	ViewCount   int       `json:"view_count" gorm:"default:0"`
	LikeCount   int       `json:"like_count" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Relations
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (a *Article) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return
}

func (Article) TableName() string {
	return "articles"
}
```

### Step 2: Create the Repository Interface

Define the contract for data access operations.

**File:** `internal/domain/repository/article_repository.go`

```go
package repository

import (
	"context"

	"crowdfunding-be/internal/domain/entity"
	"github.com/google/uuid"
)

type ArticleRepository interface {
	Create(ctx context.Context, article *entity.Article) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Article, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Article, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Article, error)
	Update(ctx context.Context, article *entity.Article) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAll(ctx context.Context, limit, offset int) ([]*entity.Article, error)
	GetPublished(ctx context.Context, limit, offset int) ([]*entity.Article, error)
	Count(ctx context.Context) (int64, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entity.Article, error)
	IncrementViewCount(ctx context.Context, id uuid.UUID) error
}
```

### Step 3: Implement the Use Case

Create the business logic layer.

**File:** `internal/usecase/article_usecase.go`

```go
package usecase

import (
	"context"
	"fmt"
	"strings"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"
	"github.com/google/uuid"
)

type ArticleUsecase interface {
	CreateArticle(ctx context.Context, article *entity.Article) error
	GetArticle(ctx context.Context, id uuid.UUID) (*entity.Article, error)
	GetArticleBySlug(ctx context.Context, slug string) (*entity.Article, error)
	GetArticles(ctx context.Context, limit, offset int) ([]*entity.Article, int64, error)
	GetPublishedArticles(ctx context.Context, limit, offset int) ([]*entity.Article, error)
	GetArticlesByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Article, error)
	UpdateArticle(ctx context.Context, article *entity.Article) error
	DeleteArticle(ctx context.Context, id uuid.UUID) error
	SearchArticles(ctx context.Context, query string, limit, offset int) ([]*entity.Article, error)
	IncrementViewCount(ctx context.Context, id uuid.UUID) error
}

type articleUsecase struct {
	articleRepo repository.ArticleRepository
	userRepo    repository.UserRepository
}

func NewArticleUsecase(articleRepo repository.ArticleRepository, userRepo repository.UserRepository) ArticleUsecase {
	return &articleUsecase{
		articleRepo: articleRepo,
		userRepo:    userRepo,
	}
}

func (u *articleUsecase) CreateArticle(ctx context.Context, article *entity.Article) error {
	// Verify user exists
	_, err := u.userRepo.GetByID(ctx, article.UserID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Generate slug
	article.Slug = u.generateSlug(article.Title)

	// Ensure slug is unique
	for i := 1; ; i++ {
		existingArticle, _ := u.articleRepo.GetBySlug(ctx, article.Slug)
		if existingArticle == nil {
			break
		}
		article.Slug = fmt.Sprintf("%s-%d", u.generateSlug(article.Title), i)
	}

	return u.articleRepo.Create(ctx, article)
}

func (u *articleUsecase) GetArticle(ctx context.Context, id uuid.UUID) (*entity.Article, error) {
	return u.articleRepo.GetByID(ctx, id)
}

func (u *articleUsecase) GetArticleBySlug(ctx context.Context, slug string) (*entity.Article, error) {
	article, err := u.articleRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// Increment view count
	_ = u.articleRepo.IncrementViewCount(ctx, article.ID)

	return article, nil
}

func (u *articleUsecase) GetArticles(ctx context.Context, limit, offset int) ([]*entity.Article, int64, error) {
	articles, err := u.articleRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := u.articleRepo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	return articles, count, nil
}

func (u *articleUsecase) GetPublishedArticles(ctx context.Context, limit, offset int) ([]*entity.Article, error) {
	return u.articleRepo.GetPublished(ctx, limit, offset)
}

func (u *articleUsecase) GetArticlesByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Article, error) {
	return u.articleRepo.GetByUserID(ctx, userID, limit, offset)
}

func (u *articleUsecase) UpdateArticle(ctx context.Context, article *entity.Article) error {
	existingArticle, err := u.articleRepo.GetByID(ctx, article.ID)
	if err != nil {
		return err
	}

	// Update allowed fields
	existingArticle.Title = article.Title
	existingArticle.Content = article.Content
	existingArticle.Summary = article.Summary
	existingArticle.Status = article.Status
	existingArticle.Tags = article.Tags

	// Update slug if title changed
	if existingArticle.Title != article.Title {
		existingArticle.Slug = u.generateSlug(article.Title)
	}

	return u.articleRepo.Update(ctx, existingArticle)
}

func (u *articleUsecase) DeleteArticle(ctx context.Context, id uuid.UUID) error {
	return u.articleRepo.Delete(ctx, id)
}

func (u *articleUsecase) SearchArticles(ctx context.Context, query string, limit, offset int) ([]*entity.Article, error) {
	return u.articleRepo.Search(ctx, query, limit, offset)
}

func (u *articleUsecase) IncrementViewCount(ctx context.Context, id uuid.UUID) error {
	return u.articleRepo.IncrementViewCount(ctx, id)
}

func (u *articleUsecase) generateSlug(title string) string {
	// Convert to lowercase and replace spaces with hyphens
	slug := strings.ToLower(title)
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
```

### Step 4: Implement the Repository

Create the data persistence implementation.

**File:** `internal/infrastructure/persistence/article_repository.go`

```go
package persistence

import (
	"context"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type articleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) repository.ArticleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) Create(ctx context.Context, article *entity.Article) error {
	return r.db.WithContext(ctx).Create(article).Error
}

func (r *articleRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Article, error) {
	var article entity.Article
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("id = ?", id).
		First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *articleRepository) GetBySlug(ctx context.Context, slug string) (*entity.Article, error) {
	var article entity.Article
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("slug = ?", slug).
		First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *articleRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Article, error) {
	var articles []*entity.Article
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&articles).Error
	return articles, err
}

func (r *articleRepository) Update(ctx context.Context, article *entity.Article) error {
	return r.db.WithContext(ctx).Save(article).Error
}

func (r *articleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Article{}).Error
}

func (r *articleRepository) GetAll(ctx context.Context, limit, offset int) ([]*entity.Article, error) {
	var articles []*entity.Article
	err := r.db.WithContext(ctx).
		Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&articles).Error
	return articles, err
}

func (r *articleRepository) GetPublished(ctx context.Context, limit, offset int) ([]*entity.Article, error) {
	var articles []*entity.Article
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("status = ?", "published").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&articles).Error
	return articles, err
}

func (r *articleRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Article{}).Count(&count).Error
	return count, err
}

func (r *articleRepository) Search(ctx context.Context, query string, limit, offset int) ([]*entity.Article, error) {
	var articles []*entity.Article
	searchQuery := "%" + query + "%"
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("title ILIKE ? OR content ILIKE ? OR tags ILIKE ?", searchQuery, searchQuery, searchQuery).
		Where("status = ?", "published").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&articles).Error
	return articles, err
}

func (r *articleRepository) IncrementViewCount(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&entity.Article{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}
```

### Step 5: Create the HTTP Handler

Implement the HTTP layer.

**File:** `internal/infrastructure/http/handler/article_handler.go`

```go
package handler

import (
	"strconv"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/infrastructure/http/middleware"
	"crowdfunding-be/internal/usecase"
	"crowdfunding-be/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type ArticleHandler struct {
	articleUsecase usecase.ArticleUsecase
	validator      *validator.Validate
}

type CreateArticleRequest struct {
	Title   string `json:"title" validate:"required,min=5,max=200"`
	Content string `json:"content" validate:"required,min=50"`
	Summary string `json:"summary" validate:"required,min=20,max=500"`
	Status  string `json:"status" validate:"oneof=draft published"`
	Tags    string `json:"tags,omitempty"`
}

type UpdateArticleRequest struct {
	Title   string `json:"title" validate:"required,min=5,max=200"`
	Content string `json:"content" validate:"required,min=50"`
	Summary string `json:"summary" validate:"required,min=20,max=500"`
	Status  string `json:"status" validate:"oneof=draft published archived"`
	Tags    string `json:"tags,omitempty"`
}

func NewArticleHandler(articleUsecase usecase.ArticleUsecase) *ArticleHandler {
	return &ArticleHandler{
		articleUsecase: articleUsecase,
		validator:      validator.New(),
	}
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	var req CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	article := &entity.Article{
		UserID:  userID,
		Title:   req.Title,
		Content: req.Content,
		Summary: req.Summary,
		Status:  req.Status,
		Tags:    req.Tags,
	}

	if err := h.articleUsecase.CreateArticle(c.Request.Context(), article); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, "Article created successfully", article)
}

func (h *ArticleHandler) GetArticle(c *gin.Context) {
	idParam := c.Param("id")
	
	// Try to parse as UUID first
	if articleID, err := uuid.Parse(idParam); err == nil {
		article, err := h.articleUsecase.GetArticle(c.Request.Context(), articleID)
		if err != nil {
			response.NotFound(c, "Article not found")
			return
		}
		response.Success(c, "Article retrieved successfully", article)
		return
	}
	
	// If not UUID, treat as slug
	article, err := h.articleUsecase.GetArticleBySlug(c.Request.Context(), idParam)
	if err != nil {
		response.NotFound(c, "Article not found")
		return
	}

	response.Success(c, "Article retrieved successfully", article)
}

func (h *ArticleHandler) GetArticles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")
	published := c.Query("published") == "true"
	
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	
	offset := (page - 1) * limit

	if search != "" {
		articles, err := h.articleUsecase.SearchArticles(c.Request.Context(), search, limit, offset)
		if err != nil {
			response.InternalServerError(c, "Failed to search articles")
			return
		}
		response.Success(c, "Articles retrieved successfully", articles)
		return
	}

	if published {
		articles, err := h.articleUsecase.GetPublishedArticles(c.Request.Context(), limit, offset)
		if err != nil {
			response.InternalServerError(c, "Failed to retrieve articles")
			return
		}
		response.Success(c, "Articles retrieved successfully", articles)
		return
	}

	articles, total, err := h.articleUsecase.GetArticles(c.Request.Context(), limit, offset)
	if err != nil {
		response.InternalServerError(c, "Failed to retrieve articles")
		return
	}

	response.SuccessWithPagination(c, "Articles retrieved successfully", articles, page, limit, total)
}

func (h *ArticleHandler) GetUserArticles(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	
	offset := (page - 1) * limit

	articles, err := h.articleUsecase.GetArticlesByUser(c.Request.Context(), userID, limit, offset)
	if err != nil {
		response.InternalServerError(c, "Failed to retrieve user articles")
		return
	}

	response.Success(c, "User articles retrieved successfully", articles)
}

func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	articleIDParam := c.Param("id")
	articleID, err := uuid.Parse(articleIDParam)
	if err != nil {
		response.BadRequest(c, "Invalid article ID")
		return
	}

	// Check if user owns the article
	existingArticle, err := h.articleUsecase.GetArticle(c.Request.Context(), articleID)
	if err != nil {
		response.NotFound(c, "Article not found")
		return
	}

	if existingArticle.UserID != userID {
		response.Forbidden(c, "You can only update your own articles")
		return
	}

	var req UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	article := &entity.Article{
		ID:      articleID,
		Title:   req.Title,
		Content: req.Content,
		Summary: req.Summary,
		Status:  req.Status,
		Tags:    req.Tags,
	}

	if err := h.articleUsecase.UpdateArticle(c.Request.Context(), article); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, "Article updated successfully", article)
}

func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	articleIDParam := c.Param("id")
	articleID, err := uuid.Parse(articleIDParam)
	if err != nil {
		response.BadRequest(c, "Invalid article ID")
		return
	}

	// Check if user owns the article
	existingArticle, err := h.articleUsecase.GetArticle(c.Request.Context(), articleID)
	if err != nil {
		response.NotFound(c, "Article not found")
		return
	}

	if existingArticle.UserID != userID {
		response.Forbidden(c, "You can only delete your own articles")
		return
	}

	if err := h.articleUsecase.DeleteArticle(c.Request.Context(), articleID); err != nil {
		response.InternalServerError(c, "Failed to delete article")
		return
	}

	response.Success(c, "Article deleted successfully", nil)
}
```

### Step 6: Update the Database Migration

Add the new entity to the auto-migration.

**File:** `pkg/database/postgres.go` (update the AutoMigrate function)

```go
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&entity.User{},
		&entity.Campaign{},
		&entity.CampaignImage{},
		&entity.Transaction{},
		&entity.Article{}, // Add this line
	)
	if err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	log.Println("Database migration completed successfully")
	return nil
}
```

### Step 7: Update the Router

Add routes for the new service.

**File:** `internal/infrastructure/http/router/router.go` (update the SetupRoutes method)

```go
func NewRouter(userHandler *handler.UserHandler, campaignHandler *handler.CampaignHandler, articleHandler *handler.ArticleHandler, jwtSecret string) *Router {
	return &Router{
		userHandler:     userHandler,
		campaignHandler: campaignHandler,
		articleHandler:  articleHandler, // Add this
		jwtSecret:       jwtSecret,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	// ... existing code ...

	// Public article routes
	articles := api.Group("/articles")
	{
		articles.GET("/", r.articleHandler.GetArticles)
		articles.GET("/:id", r.articleHandler.GetArticle)
	}

	// ... existing protected routes ...

	// Article management routes
	articleManagement := protected.Group("/articles")
	{
		articleManagement.POST("/", r.articleHandler.CreateArticle)
		articleManagement.PUT("/:id", r.articleHandler.UpdateArticle)
		articleManagement.DELETE("/:id", r.articleHandler.DeleteArticle)
	}

	// User article routes
	users := protected.Group("/users")
	{
		// ... existing user routes ...
		users.GET("/articles", r.articleHandler.GetUserArticles)
	}

	return router
}
```

### Step 8: Update the Main Application

Wire everything together in the main application.

**File:** `cmd/api/main.go` (update the main function)

```go
func main() {
	// ... existing code ...

	// Initialize repositories
	userRepo := persistence.NewUserRepository(db)
	campaignRepo := persistence.NewCampaignRepository(db)
	articleRepo := persistence.NewArticleRepository(db) // Add this

	// Initialize use cases
	userUsecase := usecase.NewUserUsecase(userRepo, cfg.JWT.SecretKey, cfg.JWT.ExpiresIn)
	campaignUsecase := usecase.NewCampaignUsecase(campaignRepo, userRepo)
	articleUsecase := usecase.NewArticleUsecase(articleRepo, userRepo) // Add this

	// Initialize handlers
	userHandler := handler.NewUserHandler(userUsecase)
	campaignHandler := handler.NewCampaignHandler(campaignUsecase)
	articleHandler := handler.NewArticleHandler(articleUsecase) // Add this

	// Initialize router
	appRouter := router.NewRouter(userHandler, campaignHandler, articleHandler, cfg.JWT.SecretKey) // Update this

	// ... rest of the code ...
}
```

## File Structure

After implementing the article service, your project structure should look like this:

```
crowdfunding-be/
├── internal/
│   ├── domain/
│   │   ├── entity/
│   │   │   ├── user.go
│   │   │   ├── campaign.go
│   │   │   ├── campaign_image.go
│   │   │   ├── transaction.go
│   │   │   └── article.go              ← New
│   │   └── repository/
│   │       ├── user_repository.go
│   │       ├── campaign_repository.go
│   │       ├── transaction_repository.go
│   │       └── article_repository.go   ← New
│   ├── usecase/
│   │   ├── user_usecase.go
│   │   ├── campaign_usecase.go
│   │   └── article_usecase.go          ← New
│   └── infrastructure/
│       ├── persistence/
│       │   ├── user_repository.go
│       │   ├── campaign_repository.go
│       │   ├── transaction_repository.go
│       │   └── article_repository.go   ← New
│       └── http/
│           ├── handler/
│           │   ├── user_handler.go
│           │   ├── campaign_handler.go
│           │   └── article_handler.go  ← New
│           └── router/
│               └── router.go           ← Updated
├── pkg/
│   └── database/
│       └── postgres.go                 ← Updated
├── cmd/
│   └── api/
│       └── main.go                     ← Updated
└── docs/
    └── adding-new-domain.md            ← This file
```

## Testing the New Service

### 1. Start the Application

```bash
make run
# or
go run cmd/api/main.go
```

### 2. Test API Endpoints

**Create an Article:**
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "title": "Getting Started with Clean Architecture",
    "content": "Clean Architecture is a software design philosophy that separates the elements of a design into ring levels...",
    "summary": "Learn the basics of Clean Architecture and how to implement it in your Go projects.",
    "status": "published",
    "tags": "go,architecture,programming"
  }'
```

**Get All Articles:**
```bash
curl http://localhost:8080/api/v1/articles
```

**Get Article by Slug:**
```bash
curl http://localhost:8080/api/v1/articles/getting-started-with-clean-architecture
```

**Search Articles:**
```bash
curl "http://localhost:8080/api/v1/articles?search=clean architecture"
```

### 3. Run Tests

Create unit tests for your new service:

```bash
# Create test files
touch internal/usecase/article_usecase_test.go
touch internal/infrastructure/persistence/article_repository_test.go
touch internal/infrastructure/http/handler/article_handler_test.go

# Run tests
make test
```

## Best Practices

### 1. Follow Clean Architecture Principles

- **Dependencies flow inward** - Inner layers should not depend on outer layers
- **Interfaces in domain layer** - Define contracts in the domain layer
- **Dependency injection** - Use dependency injection for loose coupling

### 2. Error Handling

- Use meaningful error messages
- Handle different types of errors appropriately
- Log errors for debugging

### 3. Validation

- Validate input at the handler level
- Use struct tags for validation rules
- Return proper validation error responses

### 4. Database Operations

- Use transactions for complex operations
- Handle database connection errors
- Use proper indexing for performance

### 5. API Design

- Use RESTful conventions
- Implement proper HTTP status codes
- Support pagination for list endpoints
- Provide search functionality

### 6. Testing

- Write unit tests for all layers
- Use mocks for dependencies
- Test both success and error scenarios
- Maintain good test coverage

### 7. Security

- Validate user permissions
- Sanitize input data
- Use authentication middleware
- Implement rate limiting if needed

## Common Patterns for Different Domain Types

### Blog/Content Management
- Article, Category, Tag, Comment entities
- Publishing workflow (draft → review → published)
- Content versioning
- SEO-friendly URLs (slugs)

### E-commerce
- Product, Order, OrderItem, Payment entities
- Inventory management
- Shopping cart functionality
- Order processing workflow

### Social Media
- Post, Like, Comment, Follow entities
- Feed generation
- Notification system
- Privacy controls

### File Management
- File, Folder, Permission entities
- File upload/download
- Access control
- Version control

Remember to adapt the patterns based on your specific business requirements while maintaining the Clean Architecture principles throughout your implementation.

