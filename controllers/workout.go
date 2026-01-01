package controllers

import (
	"fitness-backend/config"
	"fitness-backend/models"
	"fitness-backend/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Get all exercises
func GetExercises(c *gin.Context) {
	var exercises []models.Exercise

	category := c.Query("category")
	muscleGroup := c.Query("muscle_group")

	query := config.DB

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if muscleGroup != "" {
		query = query.Where("muscle_group = ?", muscleGroup)
	}

	if err := query.Find(&exercises).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch exercises", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Exercises retrieved successfully", exercises)
}

// Get single exercise
func GetExercise(c *gin.Context) {
	id := c.Param("id")

	var exercise models.Exercise
	if err := config.DB.First(&exercise, id).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Exercise not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Exercise retrieved successfully", exercise)
}

// Get workout plans for user
func GetWorkoutPlans(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	var workoutPlans []models.WorkoutPlan
	if err := config.DB.Where("user_id = ?", userID).Preload("Exercises").Find(&workoutPlans).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch workout plans", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Workout plans retrieved successfully", workoutPlans)
}

// Create workout plan
func CreateWorkoutPlan(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	var input models.WorkoutPlan
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	input.UserID = userID.(uint)

	if err := config.DB.Create(&input).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create workout plan", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Workout plan created successfully", input)
}

// Get workout logs for user
func GetWorkoutLogs(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	limit := 50
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	var workoutLogs []models.WorkoutLog
	if err := config.DB.Where("user_id = ?", userID).
		Preload("Exercise").
		Order("workout_date DESC").
		Limit(limit).
		Find(&workoutLogs).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch workout logs", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Workout logs retrieved successfully", workoutLogs)
}

// Create workout log
func CreateWorkoutLog(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	var input models.WorkoutLog
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid input", err)
		return
	}

	input.UserID = userID.(uint)

	if err := config.DB.Create(&input).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create workout log", err)
		return
	}

	// Load the exercise data
	config.DB.Preload("Exercise").First(&input, input.ID)

	utils.SuccessResponse(c, http.StatusCreated, "Workout log created successfully", input)
}
