package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"crowdfunding-be/config"
	"crowdfunding-be/internal/infrastructure/http/handler"
	"crowdfunding-be/internal/infrastructure/http/router"
	"crowdfunding-be/internal/infrastructure/persistence"
	"crowdfunding-be/internal/usecase"
	"crowdfunding-be/pkg/database"
	"crowdfunding-be/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	logger.Init()
	logger.Info("Starting Crowdfunding API...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Connect to database
	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate database
	if err := database.AutoMigrate(db); err != nil {
		logger.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize repositories
	userRepo := persistence.NewUserRepository(db)
	campaignRepo := persistence.NewCampaignRepository(db)

	// Initialize use cases
	userUsecase := usecase.NewUserUsecase(userRepo, cfg.JWT.SecretKey, cfg.JWT.ExpiresIn)
	campaignUsecase := usecase.NewCampaignUsecase(campaignRepo, userRepo)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userUsecase)
	campaignHandler := handler.NewCampaignHandler(campaignUsecase)

	// Initialize router
	appRouter := router.NewRouter(userHandler, campaignHandler, cfg.JWT.SecretKey)
	routes := appRouter.SetupRoutes()

	// Create HTTP server
	serverAddr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      routes,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in a goroutine
	go func() {
		logger.Infof("Server starting on %s", serverAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited")
}
