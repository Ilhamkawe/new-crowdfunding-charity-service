# Entity dan Model Separation - Clean Architecture

## Overview
Dokumentasi ini menjelaskan pemisahan antara Entity (Domain Layer) dan Model (Infrastructure Layer) yang telah diimplementasikan dalam proyek charity service.

## Struktur Sebelum (Monolithic)
```
internal/domain/entity/charity.go
├── GORM tags (database concerns)
├── JSON tags (API concerns)  
├── Validation tags (validation concerns)
└── Business logic (domain concerns)
```

## Struktur Sesudah (Clean Architecture)

### 1. Entity (Domain Layer)
**Lokasi**: `internal/domain/entity/charity.go`

```go
type Charity struct {
    ID               uuid.UUID `json:"id"`
    Name             string    `json:"name" validate:"required,min=2,max=100"`
    Description      string    `json:"description" validate:"required,min=2,max=100"`
    // ... fields tanpa GORM tags
}

// Business methods
func (c *Charity) IsActive() bool
func (c *Charity) ProgressPercentage() float64
func (c *Charity) CanAcceptDonation() bool
```

**Karakteristik**:
- ✅ **Pure business logic** - Tidak bergantung pada framework
- ✅ **JSON tags** - Untuk API response
- ✅ **Validation tags** - Untuk input validation
- ✅ **Business methods** - Domain logic
- ❌ **Tidak ada GORM tags** - Tidak bergantung pada database

### 2. Model (Infrastructure Layer)
**Lokasi**: `internal/infrastructure/persistence/models/charity_model.go`

```go
type CharityModel struct {
    ID               uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    Name             string         `gorm:"not null;size:100"`
    Description      string         `gorm:"not null;type:text"`
    // ... fields dengan GORM tags
}

func (CharityModel) TableName() string {
    return "charities"
}
```

**Karakteristik**:
- ✅ **Database mapping** - GORM tags untuk database
- ✅ **Table configuration** - TableName, indexes, constraints
- ✅ **Database hooks** - BeforeCreate, AfterCreate, dll
- ❌ **Tidak ada business logic** - Hanya data structure

### 3. Mapper (Infrastructure Layer)
**Lokasi**: `internal/infrastructure/persistence/models/charity_mapper.go`

```go
// Convert model to entity
func (m *CharityModel) ToEntity() *entity.Charity

// Convert entity to model  
func (m *CharityModel) FromEntity(charity *entity.Charity)

// Convert slice of models to slice of entities
func ToEntitySlice(models []*CharityModel) []*entity.Charity
```

**Karakteristik**:
- ✅ **Bidirectional mapping** - Entity ↔ Model
- ✅ **Slice conversion** - Untuk bulk operations
- ✅ **Type safety** - Compile-time checking

## Repository Pattern

### Repository Interface (Domain)
```go
type CharityRepository interface {
    Create(ctx context.Context, charity *entity.Charity) error
    GetByID(ctx context.Context, id uuid.UUID) (*entity.Charity, error)
    GetWithFilter(ctx context.Context, filter *entity.CharityFilter) ([]*entity.Charity, error)
    // ... methods menggunakan entity
}
```

### Repository Implementation (Infrastructure)
```go
func (r *charityRepository) Create(ctx context.Context, charity *entity.Charity) error {
    // 1. Convert entity to model
    model := &models.CharityModel{}
    model.FromEntity(charity)
    
    // 2. Save to database
    if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
        return err
    }
    
    // 3. Update entity with generated fields
    charity.ID = model.ID
    charity.CreatedAt = model.CreatedAt
    charity.UpdatedAt = model.UpdatedAt
    
    return nil
}
```

## Keuntungan Pemisahan Ini

### 1. **Separation of Concerns**
- **Entity**: Business logic dan domain rules
- **Model**: Database mapping dan persistence
- **Mapper**: Conversion antara keduanya

### 2. **Dependency Inversion**
- Domain layer tidak bergantung pada GORM
- Repository interface di domain, implementasi di infrastructure
- Business logic bisa di-test tanpa database

### 3. **Testability**
```go
// Unit test business logic tanpa database
func TestCharity_ProgressPercentage(t *testing.T) {
    charity := &entity.Charity{
        GoalAmount:    1000000,
        CurrentAmount: 250000,
    }
    
    expected := 25.0
    actual := charity.ProgressPercentage()
    
    assert.Equal(t, expected, actual)
}
```

### 4. **Flexibility**
- Bisa ganti ORM tanpa mengubah business logic
- Bisa ganti database tanpa mengubah domain
- Bisa ganti API framework tanpa mengubah business logic

### 5. **Maintainability**
- Business logic terpusat di entity
- Database concerns terpisah di model
- Perubahan database tidak mempengaruhi business logic

## File Structure

```
internal/
├── domain/
│   └── entity/
│       ├── charity.go              # Business entity + logic
│       └── charity_filter.go       # Filter structure
├── infrastructure/
│   └── persistence/
│       └── models/
│           ├── charity_model.go    # Database model
│           └── charity_mapper.go   # Mapping functions
└── usecase/
    └── charity_usecase.go          # Application logic
```

## Migration dari Monolithic ke Clean Architecture

### Before
```go
// Entity dengan GORM tags
type Charity struct {
    ID uuid.UUID `gorm:"type:uuid;primary_key"`
    // ... business logic
}
```

### After
```go
// Entity - pure business logic
type Charity struct {
    ID uuid.UUID
    // ... business methods
}

// Model - database mapping
type CharityModel struct {
    ID uuid.UUID `gorm:"type:uuid;primary_key"`
    // ... database fields
}
```

## Best Practices

### 1. **Entity Rules**
- ✅ Hanya business logic dan domain rules
- ✅ JSON tags untuk API response
- ✅ Validation tags untuk input validation
- ❌ Tidak ada GORM tags
- ❌ Tidak ada database concerns

### 2. **Model Rules**
- ✅ Hanya database mapping
- ✅ GORM tags untuk database
- ✅ Table configuration
- ❌ Tidak ada business logic
- ❌ Tidak ada API concerns

### 3. **Mapper Rules**
- ✅ Bidirectional conversion
- ✅ Type safety
- ✅ Error handling
- ❌ Tidak ada business logic
- ❌ Tidak ada database operations

## Testing Strategy

### Unit Tests (Entity)
```go
func TestCharity_IsActive(t *testing.T) {
    charity := &entity.Charity{Status: "active"}
    assert.True(t, charity.IsActive())
}
```

### Integration Tests (Repository)
```go
func TestCharityRepository_Create(t *testing.T) {
    // Test dengan database
    charity := &entity.Charity{Name: "Test Charity"}
    err := repo.Create(ctx, charity)
    assert.NoError(t, err)
}
```

## Kesimpulan

Pemisahan Entity dan Model memberikan:
- **Clean Architecture** yang lebih strict
- **Better testability** untuk business logic
- **Higher flexibility** untuk perubahan teknologi
- **Better maintainability** untuk kode yang kompleks

Implementasi ini cocok untuk proyek yang:
- Memiliki business logic yang kompleks
- Perlu fleksibilitas untuk ganti teknologi
- Fokus pada maintainability jangka panjang
- Memiliki tim yang besar dan terstruktur



