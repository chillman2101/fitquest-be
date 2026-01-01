package main

import (
	"fitness-backend/config"
	"fitness-backend/middleware"
	"fitness-backend/models"
	"fitness-backend/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Connect to database
	config.ConnectDatabase()

	// Run migrations
	models.Migrate(config.DB)

	// Initialize Gin router
	r := gin.Default()

	// Setup middleware
	r.Use(middleware.CORSMiddleware())

	// Setup routes
	routes.SetupRoutes(r)

	// Get port from environment or use default
	port := config.GetEnv("PORT", "8080")

	log.Printf("Server starting on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
