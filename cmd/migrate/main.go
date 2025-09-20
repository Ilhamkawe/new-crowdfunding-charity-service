package main

import (
	"log"

	"crowdfunding-be/config"
	"crowdfunding-be/internal/infrastructure/persistence/models"
	"crowdfunding-be/pkg/database"

	"gorm.io/gorm"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migration
	if err := migrateDatabase(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database migration completed successfully!")
}

func migrateDatabase(db *gorm.DB) error {
	// Create charity schema if it doesn't exist
	if err := db.Exec("CREATE SCHEMA IF NOT EXISTS charity").Error; err != nil {
		return err
	}

	// Set search path to charity schema
	if err := db.Exec("SET search_path TO charity, public").Error; err != nil {
		return err
	}

	// Check if charities table exists and has old structure
	var tableExists bool
	err := db.Raw(`
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'charity' 
			AND table_name = 'charities'
		)
	`).Scan(&tableExists).Error
	if err != nil {
		return err
	}

	if tableExists {
		// Check if old category column exists
		var columnExists bool
		err := db.Raw(`
			SELECT EXISTS (
				SELECT FROM information_schema.columns 
				WHERE table_schema = 'charity' 
				AND table_name = 'charities' 
				AND column_name = 'category'
			)
		`).Scan(&columnExists).Error
		if err != nil {
			return err
		}

		if columnExists {
			log.Println("Found old category column, migrating...")

			// Add category_id column if it doesn't exist
			if err := db.Exec(`
				ALTER TABLE charity.charities 
				ADD COLUMN IF NOT EXISTS category_id UUID
			`).Error; err != nil {
				return err
			}

			// Create a default category first
			var defaultCategory models.CategoriesModel
			err := db.Where("name = ?", "General").First(&defaultCategory).Error
			if err != nil {
				// Create default category
				defaultCategory = models.CategoriesModel{
					Name: "General",
				}
				if err := db.Create(&defaultCategory).Error; err != nil {
					return err
				}
			}

			// Update existing records to use default category
			if err := db.Exec(`
				UPDATE charity.charities 
				SET category_id = ? 
				WHERE category_id IS NULL
			`, defaultCategory.ID).Error; err != nil {
				return err
			}

			// Make category_id NOT NULL
			if err := db.Exec(`
				ALTER TABLE charity.charities 
				ALTER COLUMN category_id SET NOT NULL
			`).Error; err != nil {
				return err
			}

			// Drop old category column
			if err := db.Exec(`
				ALTER TABLE charity.charities 
				DROP COLUMN IF EXISTS category
			`).Error; err != nil {
				return err
			}

			log.Println("Migration completed successfully!")
		}
	}

	// Run auto migration for all models
	err = db.AutoMigrate(
		&models.CharityModel{},
		&models.CharityGalleriesModel{},
		&models.CategoriesModel{},
		&models.CharityMessageModel{},
	)
	if err != nil {
		return err
	}

	return nil
}
