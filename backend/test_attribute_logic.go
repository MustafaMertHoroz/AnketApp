package main

import (
	"fmt"
	"log"
	"anketapp/internal/config"
	"anketapp/internal/database"
	"anketapp/internal/models"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Get user 'asd'
	var user models.User
	if err := database.DB.Where("username = ?", "asd").First(&user).Error; err != nil {
		log.Fatal("User not found:", err)
	}

	fmt.Printf("Testing attribute logic for user: %s (ID: %d)\n\n", user.Username, user.ID)

	// Simulate setting attributes for the first time
	fmt.Println("=== STEP 1: Setting initial attributes ===")
	
	// Start transaction
	tx := database.DB.Begin()
	
	// Simulate attributes from 3 categories
	testAttributes := []struct {
		CategoryID  uint
		AttributeID uint
	}{
		{CategoryID: 1, AttributeID: 1},  // Profession
		{CategoryID: 2, AttributeID: 10}, // Age
		{CategoryID: 3, AttributeID: 20}, // Hobby
	}

	// Delete existing (should be none)
	categoryIDs := []uint{1, 2, 3}
	fmt.Printf("Deleting from categories: %v\n", categoryIDs)
	result := tx.Where("user_id = ? AND category_id IN ?", user.ID, categoryIDs).Delete(&models.UserAttribute{})
	fmt.Printf("Deleted %d records\n", result.RowsAffected)

	// Insert new
	for _, attr := range testAttributes {
		userAttr := models.UserAttribute{
			UserID:      user.ID,
			CategoryID:  attr.CategoryID,
			AttributeID: attr.AttributeID,
		}
		if err := tx.Create(&userAttr).Error; err != nil {
			tx.Rollback()
			log.Printf("Error creating attribute: %v", err)
			return
		}
		fmt.Printf("Created attribute: CategoryID=%d, AttributeID=%d\n", attr.CategoryID, attr.AttributeID)
	}

	tx.Commit()

	// Check what's in DB
	var count1 int64
	database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Count(&count1)
	fmt.Printf("\nAfter Step 1: User has %d attributes\n\n", count1)

	// Simulate updating only one category
	fmt.Println("=== STEP 2: Updating only Category 1 ===")
	
	tx2 := database.DB.Begin()
	
	// Frontend sends only category 1
	updateCategories := []uint{1}
	fmt.Printf("Deleting from categories: %v\n", updateCategories)
	result2 := tx2.Where("user_id = ? AND category_id IN ?", user.ID, updateCategories).Delete(&models.UserAttribute{})
	fmt.Printf("Deleted %d records\n", result2.RowsAffected)

	// Insert new value for category 1
	userAttr := models.UserAttribute{
		UserID:      user.ID,
		CategoryID:  1,
		AttributeID: 2, // Changed from 1 to 2
	}
	if err := tx2.Create(&userAttr).Error; err != nil {
		tx2.Rollback()
		log.Printf("Error creating attribute: %v", err)
		return
	}
	fmt.Printf("Created new attribute: CategoryID=%d, AttributeID=%d\n", 1, 2)

	tx2.Commit()

	// Check what's in DB
	var count2 int64
	database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Count(&count2)
	fmt.Printf("\nAfter Step 2: User has %d attributes\n", count2)

	// List all attributes
	var allAttrs []models.UserAttribute
	database.DB.Where("user_id = ?", user.ID).Find(&allAttrs)
	fmt.Println("\nCurrent attributes:")
	for _, attr := range allAttrs {
		fmt.Printf("- CategoryID: %d, AttributeID: %d\n", attr.CategoryID, attr.AttributeID)
	}

	fmt.Println("\n=== ANALYSIS ===")
	fmt.Println("The problem: When updating only some categories, other categories remain unchanged.")
	fmt.Println("This means if a user deselects all attributes from a category, those remain in the DB.")
	
	// Clean up test data
	fmt.Println("\n=== CLEANUP ===")
	database.DB.Where("user_id = ?", user.ID).Delete(&models.UserAttribute{})
	fmt.Println("Cleaned up test data")
}