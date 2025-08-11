package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"anketapp/internal/database"
	"anketapp/internal/models"
)

// Register godoc
// @Summary Register new user
// @Description Register a new user with username only
// @Tags auth
// @Accept json
// @Produce json
// @Param register body models.RegisterRequest true "Registration data"
// @Success 201 {object} models.RegisterResponse
// @Failure 400 {object} models.RegisterResponse
// @Router /api/v1/auth/register [post]
func Register(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	var existingUser models.User
	if err := database.DB.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "Username already exists",
		})
		return
	}

	// Validate birth date - must be in the past
	if req.BirthDate.After(time.Now()) {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "Birth date cannot be in the future",
		})
		return
	}

	newUser := models.User{
		Username:  req.Username,
		BirthDate: req.BirthDate,
		Gender:    req.Gender,
	}

	if err := database.DB.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusBadRequest, models.RegisterResponse{
			Success: false,
			Message: "Failed to create user",
		})
		return
	}

	// Automatically assign age attribute based on birth date
	age := calculateAge(req.BirthDate)
	fmt.Printf("Calculated age for user %s: %d\n", newUser.Username, age)
	
	var ageCategory models.AttributeCategory
	if err := database.DB.Where("type = ?", "age").First(&ageCategory).Error; err == nil {
		fmt.Printf("Found age category: %+v\n", ageCategory)
		
		var ageAttribute models.Attribute
		ageAttributeName := getAgeAttributeName(age)
		fmt.Printf("Looking for age attribute: %s in category %d\n", ageAttributeName, ageCategory.ID)
		
		if err := database.DB.Where("category_id = ? AND name = ?", ageCategory.ID, ageAttributeName).First(&ageAttribute).Error; err == nil {
			fmt.Printf("Found age attribute: %+v\n", ageAttribute)
			
			userAttribute := models.UserAttribute{
				UserID:      newUser.ID,
				CategoryID:  ageCategory.ID,
				AttributeID: ageAttribute.ID,
			}
			if err := database.DB.Create(&userAttribute).Error; err != nil {
				fmt.Printf("Error creating user attribute: %v\n", err)
			} else {
				fmt.Printf("Successfully created user attribute for user %d\n", newUser.ID)
			}
		} else {
			fmt.Printf("Age attribute not found: %v\n", err)
		}
	} else {
		fmt.Printf("Age category not found: %v\n", err)
	}

	c.JSON(http.StatusCreated, models.RegisterResponse{
		Success: true,
		Message: "User registered successfully",
		User:    &newUser,
	})
}

// Login godoc
// @Summary Login with username
// @Description Login user with username only
// @Tags auth
// @Accept json
// @Produce json
// @Param login body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.LoginResponse
// @Failure 400 {object} models.LoginResponse
// @Failure 404 {object} models.LoginResponse
// @Router /api/v1/auth/login [post]
func Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.LoginResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, models.LoginResponse{
			Success: false,
			Message: "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Success: true,
		Message: "Login successful",
		User:    &user,
		HasSetAttributes: user.HasSetAttributes,
	})
}

func calculateAge(birthDate time.Time) int {
	now := time.Now()
	years := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		years--
	}
	return years
}

func getAgeAttributeName(age int) string {
	switch {
	case age >= 10 && age <= 18:
		return "10-18"
	case age >= 19 && age <= 25:
		return "19-25"
	case age >= 26 && age <= 35:
		return "26-35"
	case age >= 36 && age <= 45:
		return "36-45"
	case age >= 46 && age <= 60:
		return "46-60"
	case age > 60:
		return "60+"
	default:
		return "19-25"
	}
}