package router

import (
	"crowdfunding-be/internal/infrastructure/http/handler"
	"crowdfunding-be/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	userHandler     *handler.UserHandler
	campaignHandler *handler.CampaignHandler
	jwtSecret       string
}

func NewRouter(userHandler *handler.UserHandler, campaignHandler *handler.CampaignHandler, jwtSecret string) *Router {
	return &Router{
		userHandler:     userHandler,
		campaignHandler: campaignHandler,
		jwtSecret:       jwtSecret,
	}
}

func (r *Router) SetupRoutes() *gin.Engine {
	router := gin.New()

	// Global middlewares
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(gin.Recovery())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Crowdfunding API is running",
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Public routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.userHandler.Register)
			auth.POST("/login", r.userHandler.Login)
		}

		// Public campaign routes
		campaigns := api.Group("/campaigns")
		{
			campaigns.GET("/", r.campaignHandler.GetCampaigns)
			campaigns.GET("/:id", r.campaignHandler.GetCampaign)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(r.jwtSecret))
		{
			// User routes
			users := protected.Group("/users")
			{
				users.GET("/profile", r.userHandler.GetProfile)
				users.PUT("/profile", r.userHandler.UpdateProfile)
				users.PUT("/password", r.userHandler.ChangePassword)
				users.GET("/campaigns", r.campaignHandler.GetUserCampaigns)
			}

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware())
			{
				admin.GET("/users", r.userHandler.GetUsers)
			}

			// Campaign management routes
			campaignManagement := protected.Group("/campaigns")
			{
				campaignManagement.POST("/", r.campaignHandler.CreateCampaign)
				campaignManagement.PUT("/:id", r.campaignHandler.UpdateCampaign)
				campaignManagement.DELETE("/:id", r.campaignHandler.DeleteCampaign)
			}
		}
	}

	return router
}
