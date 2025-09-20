package main

import (
	"context"
	"log"
	"time"

	"crowdfunding-be/config"
	"crowdfunding-be/internal/infrastructure/persistence/models"
	"crowdfunding-be/pkg/database"

	"github.com/google/uuid"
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

	// Run migrations
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Run seeder
	if err := seedDatabase(db); err != nil {
		log.Fatalf("Failed to seed database: %v", err)
	}

	log.Println("Database seeded successfully!")
}

func seedDatabase(db *gorm.DB) error {
	ctx := context.Background()

	// Seed categories first
	if err := seedCategories(ctx, db); err != nil {
		return err
	}

	// Seed charities
	if err := seedCharities(ctx, db); err != nil {
		return err
	}

	// Seed galleries
	if err := seedGalleries(ctx, db); err != nil {
		return err
	}

	return nil
}

func seedCategories(ctx context.Context, db *gorm.DB) error {
	categories := []models.CategoriesModel{
		{
			ID:   uuid.New(),
			Name: "Education",
		},
		{
			ID:   uuid.New(),
			Name: "Healthcare",
		},
		{
			ID:   uuid.New(),
			Name: "Environment",
		},
		{
			ID:   uuid.New(),
			Name: "Disaster Relief",
		},
		{
			ID:   uuid.New(),
			Name: "Animal Welfare",
		},
		{
			ID:   uuid.New(),
			Name: "Community Development",
		},
		{
			ID:   uuid.New(),
			Name: "Technology",
		},
		{
			ID:   uuid.New(),
			Name: "Arts & Culture",
		},
	}

	for _, category := range categories {
		if err := db.WithContext(ctx).Create(&category).Error; err != nil {
			log.Printf("Failed to create category %s: %v", category.Name, err)
		} else {
			log.Printf("Created category: %s", category.Name)
		}
	}

	return nil
}

func seedCharities(ctx context.Context, db *gorm.DB) error {
	// Get category IDs
	var categories []models.CategoriesModel
	if err := db.WithContext(ctx).Find(&categories).Error; err != nil {
		return err
	}

	if len(categories) == 0 {
		return nil
	}

	charities := []models.CharityModel{
		{
			ID:               uuid.New(),
			Name:             "Build a School in Rural Area",
			Description:      "Help us build a modern school in a remote village to provide quality education for 200 children. The school will include classrooms, library, computer lab, and playground facilities.",
			Image:            "https://images.unsplash.com/photo-1523050854058-8df90110c9f1?w=500",
			ShortDescription: "Building a school for 200 children in rural area",
			CategoryId:       categories[0].ID, // Education
			GoalAmount:       50000000,
			CurrentAmount:    15000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -30),
			EndDate:          time.Now().AddDate(0, 2, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Medical Equipment for Hospital",
			Description:      "Support our local hospital by providing essential medical equipment including ventilators, X-ray machines, and surgical tools to improve healthcare services for the community.",
			Image:            "https://images.unsplash.com/photo-1576091160399-112ba8d25d1f?w=500",
			ShortDescription: "Providing medical equipment for better healthcare",
			CategoryId:       categories[1].ID, // Healthcare
			GoalAmount:       75000000,
			CurrentAmount:    25000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -15),
			EndDate:          time.Now().AddDate(0, 3, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Ocean Cleanup Project",
			Description:      "Join our mission to clean up plastic waste from our oceans. We need funding for boats, equipment, and volunteer coordination to make a real impact on marine life protection.",
			Image:            "https://images.unsplash.com/photo-1559827260-dc66d52bef19?w=500",
			ShortDescription: "Cleaning plastic waste from oceans",
			CategoryId:       categories[2].ID, // Environment
			GoalAmount:       100000000,
			CurrentAmount:    30000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -7),
			EndDate:          time.Now().AddDate(0, 6, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Flood Relief Fund",
			Description:      "Emergency relief fund for families affected by recent flooding. Your donations will provide food, clean water, shelter, and medical supplies to those in need.",
			Image:            "https://images.unsplash.com/photo-1584464491033-06628f3a6b7b?w=500",
			ShortDescription: "Emergency aid for flood victims",
			CategoryId:       categories[3].ID, // Disaster Relief
			GoalAmount:       30000000,
			CurrentAmount:    12000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -3),
			EndDate:          time.Now().AddDate(0, 1, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Animal Shelter Renovation",
			Description:      "Help us renovate our animal shelter to provide better care for rescued dogs and cats. We need to expand kennels, add medical facilities, and create play areas.",
			Image:            "https://images.unsplash.com/photo-1601758228041-f3b2795255f1?w=500",
			ShortDescription: "Renovating shelter for rescued animals",
			CategoryId:       categories[4].ID, // Animal Welfare
			GoalAmount:       25000000,
			CurrentAmount:    8000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -20),
			EndDate:          time.Now().AddDate(0, 4, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Community Garden Project",
			Description:      "Create a sustainable community garden that will provide fresh vegetables for local families and teach children about healthy eating and environmental responsibility.",
			Image:            "https://images.unsplash.com/photo-1416879595882-3373a0480b5b?w=500",
			ShortDescription: "Building sustainable community garden",
			CategoryId:       categories[5].ID, // Community Development
			GoalAmount:       15000000,
			CurrentAmount:    5000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -10),
			EndDate:          time.Now().AddDate(0, 2, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Coding Bootcamp for Youth",
			Description:      "Provide free coding education for underprivileged youth. We'll teach programming languages, web development, and digital skills to help them secure better job opportunities.",
			Image:            "https://images.unsplash.com/photo-1516321318423-f06f85e504b3?w=500",
			ShortDescription: "Free coding education for youth",
			CategoryId:       categories[6].ID, // Technology
			GoalAmount:       40000000,
			CurrentAmount:    18000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -5),
			EndDate:          time.Now().AddDate(0, 3, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Traditional Arts Preservation",
			Description:      "Support local artisans and preserve traditional crafts by providing materials, workshops, and market access. Help keep cultural heritage alive for future generations.",
			Image:            "https://images.unsplash.com/photo-1513475382585-d06e58bcb0e0?w=500",
			ShortDescription: "Preserving traditional arts and crafts",
			CategoryId:       categories[7].ID, // Arts & Culture
			GoalAmount:       20000000,
			CurrentAmount:    7000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -12),
			EndDate:          time.Now().AddDate(0, 5, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Clean Water Initiative",
			Description:      "Install water filtration systems in villages without access to clean water. This project will improve health and quality of life for over 1000 families.",
			Image:            "https://images.unsplash.com/photo-1544966503-7cc5ac882d5f?w=500",
			ShortDescription: "Providing clean water access",
			CategoryId:       categories[2].ID, // Environment
			GoalAmount:       60000000,
			CurrentAmount:    22000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -8),
			EndDate:          time.Now().AddDate(0, 4, 0),
		},
		{
			ID:               uuid.New(),
			Name:             "Mental Health Support Program",
			Description:      "Establish a community mental health center offering counseling, therapy, and support groups. Help reduce stigma and provide accessible mental health care.",
			Image:            "https://images.unsplash.com/photo-1559757148-5c350d0d3c56?w=500",
			ShortDescription: "Mental health support for community",
			CategoryId:       categories[1].ID, // Healthcare
			GoalAmount:       35000000,
			CurrentAmount:    10000000,
			Status:           "active",
			StartDate:        time.Now().AddDate(0, 0, -18),
			EndDate:          time.Now().AddDate(0, 6, 0),
		},
	}

	for _, charity := range charities {
		if err := db.WithContext(ctx).Create(&charity).Error; err != nil {
			log.Printf("Failed to create charity %s: %v", charity.Name, err)
		} else {
			log.Printf("Created charity: %s", charity.Name)
		}
	}

	return nil
}

func seedGalleries(ctx context.Context, db *gorm.DB) error {
	// Get charity IDs
	var charities []models.CharityModel
	if err := db.WithContext(ctx).Find(&charities).Error; err != nil {
		return err
	}

	if len(charities) == 0 {
		return nil
	}

	// Sample gallery images
	galleryImages := []string{
		"https://images.unsplash.com/photo-1523050854058-8df90110c9f1?w=500",
		"https://images.unsplash.com/photo-1576091160399-112ba8d25d1f?w=500",
		"https://images.unsplash.com/photo-1559827260-dc66d52bef19?w=500",
		"https://images.unsplash.com/photo-1584464491033-06628f3a6b7b?w=500",
		"https://images.unsplash.com/photo-1601758228041-f3b2795255f1?w=500",
		"https://images.unsplash.com/photo-1416879595882-3373a0480b5b?w=500",
		"https://images.unsplash.com/photo-1516321318423-f06f85e504b3?w=500",
		"https://images.unsplash.com/photo-1513475382585-d06e58bcb0e0?w=500",
		"https://images.unsplash.com/photo-1544966503-7cc5ac882d5f?w=500",
		"https://images.unsplash.com/photo-1559757148-5c350d0d3c56?w=500",
	}

	for i, charity := range charities {
		// Add 2-3 gallery images per charity
		numGalleries := 2 + (i % 2) // 2 or 3 galleries per charity

		for j := 0; j < numGalleries; j++ {
			gallery := models.CharityGalleriesModel{
				ID:        uuid.New(),
				CharityID: charity.ID,
				ImageUrl:  galleryImages[(i+j)%len(galleryImages)],
			}

			if err := db.WithContext(ctx).Create(&gallery).Error; err != nil {
				log.Printf("Failed to create gallery for charity %s: %v", charity.Name, err)
			} else {
				log.Printf("Created gallery for charity: %s", charity.Name)
			}
		}
	}

	return nil
}
