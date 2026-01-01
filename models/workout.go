package models

import (
	"time"

	"gorm.io/gorm"
)

type WorkoutPlan struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	UserID      uint   `gorm:"not null" json:"user_id"`
	Name        string `gorm:"not null" json:"name" binding:"required"`
	Description string `json:"description"`
	DaysPerWeek int    `json:"days_per_week"`
	Duration    int    `json:"duration"` // in weeks

	// Relations
	Exercises []Exercise `gorm:"many2many:workout_plan_exercises;" json:"exercises,omitempty"`
}

type Exercise struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Name        string `gorm:"not null" json:"name" binding:"required"`
	Description string `json:"description"`
	Category    string `json:"category"` // cardio, strength, flexibility, etc
	MuscleGroup string `json:"muscle_group"` // chest, back, legs, etc
	Difficulty  string `json:"difficulty"` // beginner, intermediate, advanced

	// Exercise details
	Sets        int     `json:"sets"`
	Reps        int     `json:"reps"`
	Duration    int     `json:"duration"` // in seconds
	RestTime    int     `json:"rest_time"` // in seconds
	CaloriesBurn float64 `json:"calories_burn"`
}

type WorkoutLog struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	UserID      uint      `gorm:"not null" json:"user_id"`
	ExerciseID  uint      `gorm:"not null" json:"exercise_id"`
	WorkoutDate time.Time `json:"workout_date"`

	SetsCompleted int     `json:"sets_completed"`
	RepsCompleted int     `json:"reps_completed"`
	Duration      int     `json:"duration"` // in seconds
	CaloriesBurned float64 `json:"calories_burned"`
	Notes         string  `json:"notes"`

	// Relations
	Exercise Exercise `json:"exercise,omitempty"`
}
