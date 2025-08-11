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

	// Check user 'asd'
	var user models.User
	if err := database.DB.Where("username = ?", "asd").First(&user).Error; err != nil {
		log.Fatal("User not found:", err)
	}

	fmt.Printf("=== User Information ===\n")
	fmt.Printf("ID: %d\n", user.ID)
	fmt.Printf("Username: %s\n", user.Username)
	fmt.Printf("HasSetAttributes: %v\n", user.HasSetAttributes)
	fmt.Printf("Bio: %s\n", user.Bio)
	fmt.Printf("Avatar: %s\n", user.AvatarURL)
	fmt.Printf("Created: %v\n", user.CreatedAt)
	fmt.Printf("Updated: %v\n", user.UpdatedAt)

	// Check raw user_attributes table
	var rawCount int64
	database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Count(&rawCount)
	fmt.Printf("\n=== Raw UserAttributes Count ===\n")
	fmt.Printf("Total records in user_attributes for user_id %d: %d\n", user.ID, rawCount)

	// Check with deleted_at condition
	var activeCount int64
	database.DB.Table("user_attributes").Where("user_id = ? AND deleted_at IS NULL", user.ID).Count(&activeCount)
	fmt.Printf("Active records (deleted_at IS NULL): %d\n", activeCount)

	// Get all raw records
	type RawUserAttribute struct {
		ID          uint
		UserID      uint
		CategoryID  uint
		AttributeID uint
		CreatedAt   string
		UpdatedAt   string
		DeletedAt   *string
	}
	var rawAttrs []RawUserAttribute
	database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Scan(&rawAttrs)
	
	fmt.Printf("\n=== All UserAttribute Records ===\n")
	for _, ra := range rawAttrs {
		deletedStr := "NULL"
		if ra.DeletedAt != nil {
			deletedStr = *ra.DeletedAt
		}
		fmt.Printf("ID: %d, UserID: %d, CategoryID: %d, AttributeID: %d, Created: %s, Updated: %s, Deleted: %s\n",
			ra.ID, ra.UserID, ra.CategoryID, ra.AttributeID, ra.CreatedAt, ra.UpdatedAt, deletedStr)
	}

	// Get user attributes using GORM
	var userAttributes []models.UserAttribute
	if err := database.DB.Preload("Category").Preload("Attribute").
		Where("user_id = ?", user.ID).Find(&userAttributes).Error; err != nil {
		log.Printf("Error fetching user attributes: %v", err)
	}

	fmt.Printf("\n=== UserAttributes via GORM ===\n")
	fmt.Printf("Found %d attributes\n", len(userAttributes))
	for _, ua := range userAttributes {
		fmt.Printf("- Category: %s, Attribute: %s (CategoryID: %d, AttributeID: %d)\n",
			ua.Category.Name, ua.Attribute.Name, ua.CategoryID, ua.AttributeID)
	}

	// Check if soft deletes are enabled
	fmt.Printf("\n=== Soft Delete Check ===\n")
	var deletedCount int64
	database.DB.Table("user_attributes").Where("user_id = ? AND deleted_at IS NOT NULL", user.ID).Count(&deletedCount)
	fmt.Printf("Soft-deleted records: %d\n", deletedCount)

	// Check all users with attributes
	fmt.Printf("\n=== All Users with Attributes ===\n")
	var userCounts []struct {
		UserID uint
		Count  int64
	}
	database.DB.Table("user_attributes").
		Select("user_id, COUNT(*) as count").
		Where("deleted_at IS NULL").
		Group("user_id").
		Scan(&userCounts)
	
	for _, uc := range userCounts {
		var u models.User
		database.DB.First(&u, uc.UserID)
		fmt.Printf("User %s (ID: %d): %d attributes\n", u.Username, uc.UserID, uc.Count)
	}
}