package router

import (
	"crowdfunding-be/internal/infrastructure/http/handler"
	"crowdfunding-be/internal/infrastructure/http/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	charityHandler *handler.CharityHandler
	jwtSecret      string
	userServiceURL string
}

func NewRouter(charityHandler *handler.CharityHandler, jwtSecret, userServiceURL string) *Router {
	return &Router{
		charityHandler: charityHandler,
		jwtSecret:      jwtSecret,
		userServiceURL: userServiceURL,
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

	v1 := router.Group("/api/v1")
	{
		// Public routes (no auth required)
		v1.GET("/charities", r.charityHandler.GetCharitiesWithFilter)
		v1.GET("/charities/:id", r.charityHandler.GetCharityByID)

		// Protected routes (auth required)
		protected := v1.Group("")
		protected.Use(middleware.MicroserviceAuthMiddleware(r.userServiceURL))
		{
			protected.POST("/charities", r.charityHandler.CreateCharity)
			protected.PUT("/charities/:id", r.charityHandler.UpdateCharity)
			protected.DELETE("/charities/:id", r.charityHandler.DeleteCharity)
		}
	}

	return router
}
