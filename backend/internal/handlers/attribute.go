package handlers

import (
	"fmt"
	"net/http"
	"time"
	"anketapp/internal/database"
	"anketapp/internal/models"

	"github.com/gin-gonic/gin"
)

type AttributeHandler struct{}

func NewAttributeHandler() *AttributeHandler {
	return &AttributeHandler{}
}

// GetAttributeCategories returns all attribute categories with their attributes
func (h *AttributeHandler) GetAttributeCategories(c *gin.Context) {
	var categories []models.AttributeCategory
	
	if err := database.DB.Preload("Attributes").Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
		return
	}

	// Convert to response format
	var response []models.AttributeCategoryResponse
	for _, cat := range categories {
		catResp := models.AttributeCategoryResponse{
			ID:   cat.ID,
			Name: cat.Name,
			Type: cat.Type,
			Attributes: make([]models.AttributeResponse, len(cat.Attributes)),
		}
		
		for i, attr := range cat.Attributes {
			catResp.Attributes[i] = models.AttributeResponse{
				ID:    attr.ID,
				Name:  attr.Name,
				Icon:  attr.Icon,
				Color: attr.Color,
			}
		}
		
		response = append(response, catResp)
	}

	c.JSON(http.StatusOK, response)
}

// GetUserAttributes returns user's selected attributes
func (h *AttributeHandler) GetUserAttributes(c *gin.Context) {
	username := c.Param("username")

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Debug: Check raw user_attributes table
	var rawCount int64
	database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Count(&rawCount)
	fmt.Printf("\nDEBUG: Raw count of user_attributes for user %s (ID: %d): %d\n", username, user.ID, rawCount)

	// Debug: Get raw records
	type RawUserAttribute struct {
		ID         uint
		UserID     uint
		CategoryID uint
		AttributeID uint
		DeletedAt  *time.Time
	}
	var rawAttrs []RawUserAttribute
	database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Find(&rawAttrs)
	fmt.Printf("DEBUG: Raw user_attributes records:\n")
	for _, ra := range rawAttrs {
		fmt.Printf("  - ID: %d, UserID: %d, CategoryID: %d, AttributeID: %d, DeletedAt: %v\n", 
			ra.ID, ra.UserID, ra.CategoryID, ra.AttributeID, ra.DeletedAt)
	}

	var userAttributes []models.UserAttribute
	if err := database.DB.Preload("Category").Preload("Attribute").
		Where("user_id = ?", user.ID).Find(&userAttributes).Error; err != nil {
		fmt.Printf("Error fetching user attributes: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user attributes"})
		return
	}
	
	// Debug log
	fmt.Printf("Found %d attributes for user %s (ID: %d)\n", len(userAttributes), username, user.ID)
	for _, ua := range userAttributes {
		fmt.Printf("  - Category: %s, Attribute: %s\n", ua.Category.Name, ua.Attribute.Name)
	}

	// Convert to response format
	var response []models.UserAttributeResponse
	for _, ua := range userAttributes {
		response = append(response, models.UserAttributeResponse{
			Category:  ua.Category.Name,
			Attribute: ua.Attribute.Name,
			Icon:      ua.Attribute.Icon,
			Color:     ua.Attribute.Color,
		})
	}

	c.JSON(http.StatusOK, response)
}

// SetUserAttributes sets or updates user's attributes
func (h *AttributeHandler) SetUserAttributes(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var req models.SetUserAttributesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start transaction
	tx := database.DB.Begin()

	// Debug: Log what we're about to do
	fmt.Printf("\nDEBUG SetUserAttributes for user %s (ID: %d)\n", user.Username, user.ID)
	fmt.Printf("Received %d attributes in request\n", len(req.Attributes))
	for _, attr := range req.Attributes {
		fmt.Printf("  - CategoryID: %d, AttributeID: %d\n", attr.CategoryID, attr.AttributeID)
	}

	// Get existing attributes before deletion
	var existingAttrs []models.UserAttribute
	database.DB.Where("user_id = ?", user.ID).Find(&existingAttrs)
	fmt.Printf("User currently has %d attributes\n", len(existingAttrs))

	// If no attributes sent, delete all user attributes
	if len(req.Attributes) == 0 {
		if err := tx.Where("user_id = ?", user.ID).Delete(&models.UserAttribute{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update attributes"})
			return
		}
	} else {
		// Collect category IDs from the request
		categoryIDs := make([]uint, 0)
		for _, attr := range req.Attributes {
			categoryIDs = append(categoryIDs, attr.CategoryID)
		}

		fmt.Printf("Will delete attributes from categories: %v\n", categoryIDs)

		// Delete only attributes from the categories being updated
		if len(categoryIDs) > 0 {
			if err := tx.Where("user_id = ? AND category_id IN ?", user.ID, categoryIDs).Delete(&models.UserAttribute{}).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update attributes"})
				return
			}
		}
	}

	// Create new user attributes
	for _, attr := range req.Attributes {
		userAttr := models.UserAttribute{
			UserID:      user.ID,
			CategoryID:  attr.CategoryID,
			AttributeID: attr.AttributeID,
		}
		
		if err := tx.Create(&userAttr).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to set attributes"})
			return
		}
	}

	// Update user's has_set_attributes flag
	if err := tx.Model(&user).Update("has_set_attributes", true).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Attributes updated successfully"})
}

// CheckUserAttributeStatus checks if user has set their attributes
func (h *AttributeHandler) CheckUserAttributeStatus(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"has_set_attributes": user.HasSetAttributes,
	})
}