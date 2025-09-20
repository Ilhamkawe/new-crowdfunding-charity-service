package database

import (
	"fmt"
	"log"

	"crowdfunding-be/config"
	"crowdfunding-be/internal/infrastructure/persistence/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgresConnection(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test connection
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	// Set default schema to charity
	if err := db.Exec("SET search_path TO charity, public").Error; err != nil {
		return nil, fmt.Errorf("failed to set schema: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database with charity schema")
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	// Create charity schema if it doesn't exist
	if err := CreateSchema(db, "charity"); err != nil {
		return err
	}

	// Set search path to charity schema
	if err := SetSchema(db, "charity"); err != nil {
		return err
	}

	// Migrate tables to charity schema
	err := db.AutoMigrate(
		&models.CharityModel{},
		&models.CharityGalleriesModel{},
		&models.CategoriesModel{},
		&models.CharityMessageModel{},
	)
	if err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	log.Println("Database migration completed successfully in charity schema")
	return nil
}

// SetSchema sets the search path to the specified schema
func SetSchema(db *gorm.DB, schemaName string) error {
	query := fmt.Sprintf("SET search_path TO %s, public", schemaName)
	if err := db.Exec(query).Error; err != nil {
		return fmt.Errorf("failed to set schema to %s: %w", schemaName, err)
	}
	return nil
}

// CreateSchema creates a schema if it doesn't exist
func CreateSchema(db *gorm.DB, schemaName string) error {
	query := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schemaName)
	if err := db.Exec(query).Error; err != nil {
		return fmt.Errorf("failed to create schema %s: %w", schemaName, err)
	}
	return nil
}
