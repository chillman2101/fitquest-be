package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Email     string `gorm:"uniqueIndex;not null" json:"email" binding:"required,email"`
	Password  string `gorm:"not null" json:"-"`
	Name      string `gorm:"not null" json:"name" binding:"required"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	Height    float64 `json:"height"` // in cm
	Weight    float64 `json:"weight"` // in kg

	// Fitness goals
	FitnessGoal string `json:"fitness_goal"` // lose_weight, gain_muscle, maintain, etc
	ActivityLevel string `json:"activity_level"` // sedentary, light, moderate, active, very_active

	// Relations
	WorkoutPlans []WorkoutPlan `json:"workout_plans,omitempty"`
	WorkoutLogs  []WorkoutLog  `json:"workout_logs,omitempty"`
}

// BeforeCreate hook to hash password
func (u *User) BeforeCreate(tx *gorm.DB) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// CheckPassword compares password with hash
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// BeforeUpdate hook to hash password if changed
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	if tx.Statement.Changed("Password") {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}
	return nil
}
