# Quick Domain Addition Checklist

Use this checklist when adding a new domain service to ensure you don't miss any steps.

## ✅ Checklist for Adding New Domain (e.g., Article Service)

### Phase 1: Domain Layer
- [ ] **Create Entity** - `internal/domain/entity/[name].go`
  - [ ] Define struct with proper GORM tags
  - [ ] Add validation tags
  - [ ] Implement `BeforeCreate` if needed
  - [ ] Define `TableName()` method
  - [ ] Add relationships if any

- [ ] **Create Repository Interface** - `internal/domain/repository/[name]_repository.go`
  - [ ] Define all CRUD operations
  - [ ] Add domain-specific methods (search, filter, etc.)
  - [ ] Use context for all methods

### Phase 2: Use Case Layer
- [ ] **Create Use Case** - `internal/usecase/[name]_usecase.go`
  - [ ] Define interface with business methods
  - [ ] Implement business logic
  - [ ] Add validation and error handling
  - [ ] Implement any business rules (slug generation, permissions, etc.)

### Phase 3: Infrastructure Layer
- [ ] **Implement Repository** - `internal/infrastructure/persistence/[name]_repository.go`
  - [ ] Implement all interface methods
  - [ ] Add proper GORM queries
  - [ ] Handle relationships and preloading
  - [ ] Add error handling

- [ ] **Create Handler** - `internal/infrastructure/http/handler/[name]_handler.go`
  - [ ] Define request/response structs
  - [ ] Implement all CRUD endpoints
  - [ ] Add validation
  - [ ] Handle authentication/authorization
  - [ ] Implement pagination for list endpoints

### Phase 4: Integration
- [ ] **Update Database Migration** - `pkg/database/postgres.go`
  - [ ] Add entity to AutoMigrate function

- [ ] **Update Router** - `internal/infrastructure/http/router/router.go`
  - [ ] Add handler to Router struct
  - [ ] Update NewRouter constructor
  - [ ] Define routes (public and protected)
  - [ ] Add to SetupRoutes method

- [ ] **Update Main Application** - `cmd/api/main.go`
  - [ ] Initialize repository
  - [ ] Initialize use case
  - [ ] Initialize handler
  - [ ] Pass to router constructor

### Phase 5: Testing & Documentation
- [ ] **Test Endpoints**
  - [ ] Test with Postman/curl
  - [ ] Verify CRUD operations
  - [ ] Test authentication
  - [ ] Test validation errors

- [ ] **Write Tests** (Optional but recommended)
  - [ ] Unit tests for use case
  - [ ] Unit tests for repository
  - [ ] Integration tests for handlers

- [ ] **Update Documentation**
  - [ ] Update README with new endpoints
  - [ ] Add API examples
  - [ ] Document any special requirements

## Quick Commands

```bash
# Create entity
touch internal/domain/entity/[name].go

# Create repository interface
touch internal/domain/repository/[name]_repository.go

# Create use case
touch internal/usecase/[name]_usecase.go

# Create repository implementation
touch internal/infrastructure/persistence/[name]_repository.go

# Create handler
touch internal/infrastructure/http/handler/[name]_handler.go

# Run the application
make run

# Test the API
curl -X GET http://localhost:8080/api/v1/[endpoints]
```

## Common Patterns

### Standard CRUD Endpoints
```
GET    /api/v1/[resource]           # List all (public)
GET    /api/v1/[resource]/:id       # Get by ID/slug (public)
POST   /api/v1/[resource]           # Create (protected)
PUT    /api/v1/[resource]/:id       # Update (protected)
DELETE /api/v1/[resource]/:id       # Delete (protected)
GET    /api/v1/users/[resource]     # Get user's items (protected)
```

### Search & Filter Endpoints
```
GET /api/v1/[resource]?search=query    # Search
GET /api/v1/[resource]?status=active   # Filter by status
GET /api/v1/[resource]?page=1&limit=10 # Pagination
```

## File Templates

Save these as templates for quick copy-paste:

### Basic Entity Template
```go
package entity

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type [Name] struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	// Add your fields here
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relations
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (n *[Name]) BeforeCreate(tx *gorm.DB) (err error) {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	return
}

func ([Name]) TableName() string {
	return "[table_name]"
}
```

### Basic Repository Interface Template
```go
package repository

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"github.com/google/uuid"
)

type [Name]Repository interface {
	Create(ctx context.Context, item *entity.[Name]) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.[Name], error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.[Name], error)
	Update(ctx context.Context, item *entity.[Name]) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAll(ctx context.Context, limit, offset int) ([]*entity.[Name], error)
	Count(ctx context.Context) (int64, error)
}
```

### Basic Use Case Template
```go
package usecase

import (
	"context"
	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"
	"github.com/google/uuid"
)

type [Name]Usecase interface {
	Create[Name](ctx context.Context, item *entity.[Name]) error
	Get[Name](ctx context.Context, id uuid.UUID) (*entity.[Name], error)
	Get[Name]s(ctx context.Context, limit, offset int) ([]*entity.[Name], int64, error)
	Get[Name]sByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.[Name], error)
	Update[Name](ctx context.Context, item *entity.[Name]) error
	Delete[Name](ctx context.Context, id uuid.UUID) error
}

type [name]Usecase struct {
	[name]Repo repository.[Name]Repository
	userRepo   repository.UserRepository
}

func New[Name]Usecase([name]Repo repository.[Name]Repository, userRepo repository.UserRepository) [Name]Usecase {
	return &[name]Usecase{
		[name]Repo: [name]Repo,
		userRepo:   userRepo,
	}
}
```

## Troubleshooting

### Common Issues:

1. **Import cycle error**: Make sure dependencies flow inward only
2. **Database migration fails**: Check entity definitions and GORM tags
3. **Handler not found**: Verify router setup and endpoint registration
4. **Authentication errors**: Ensure middleware is applied correctly
5. **Validation errors**: Check struct tags and validator setup

### Debug Commands:
```bash
# Check Go modules
go mod tidy

# Check for syntax errors
go build ./...

# Run with verbose logging
GIN_MODE=debug go run cmd/api/main.go

# Check database connection
# (Add test endpoint or check logs)
```

