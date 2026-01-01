package routes

import (
	"fitness-backend/controllers"
	"fitness-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Fitness Backend API is running",
		})
	})

	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// User routes
			user := protected.Group("/user")
			{
				user.GET("/profile", controllers.GetProfile)
				user.PUT("/profile", controllers.UpdateProfile)
				user.DELETE("/account", controllers.DeleteAccount)
			}

			// Workout plan routes
			workoutPlans := protected.Group("/workout-plans")
			{
				workoutPlans.GET("", controllers.GetWorkoutPlans)
				workoutPlans.POST("", controllers.CreateWorkoutPlan)
			}

			// Exercise routes
			exercises := protected.Group("/exercises")
			{
				exercises.GET("", controllers.GetExercises)
				exercises.GET("/:id", controllers.GetExercise)
			}

			// Workout log routes
			workoutLogs := protected.Group("/workout-logs")
			{
				workoutLogs.GET("", controllers.GetWorkoutLogs)
				workoutLogs.POST("", controllers.CreateWorkoutLog)
			}
		}
	}
}
