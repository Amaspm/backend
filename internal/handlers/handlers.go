package handlers

import (
	"database/sql"
	"golang-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	Auth *AuthHandler
	DMS  *DMSHandler
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		Auth: NewAuthHandler(db),
		DMS:  NewDMSHandler(db),
	}
}

func SetupRoutes(h *Handler) *gin.Engine {
	r := gin.Default()

	// CORS middleware
	r.Use(middleware.CORSMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "dms-backend"})
	})

	// API routes
	api := r.Group("/api")
	{
		// Auth routes (public)
		api.POST("/login", h.Auth.Login)
		api.POST("/register", h.Auth.Register)
		api.POST("/admin/login", h.Auth.AdminLogin)

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// Profile
			protected.GET("/profile", h.Auth.GetProfile)
			
			// Drivers
			protected.GET("/drivers", h.DMS.GetDrivers)
			protected.GET("/drivers/:id", h.DMS.GetDriverById)
			protected.PUT("/drivers/:id", h.DMS.UpdateDriver)
			protected.PATCH("/drivers/:id", h.DMS.UpdateDriver)
			protected.DELETE("/drivers/:id", h.DMS.DeleteDriver)
			protected.PUT("/drivers/:id/status", h.DMS.UpdateDriverStatus)
			
			// Dashboard
			protected.GET("/dashboard/stats", h.DMS.GetDashboardStats)
			protected.GET("/driver/statistics", h.DMS.GetDriverStatistics)
			
			// Driver specific endpoints
			protected.GET("/my-profile", h.DMS.GetMyDriverProfile)
		}
	}

	return r
}

