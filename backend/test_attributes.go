package main

import (
	"fmt"
	"log"
	"anketapp/internal/database"
	"anketapp/internal/models"
)

func main() {
	// Database configuration
	cfg := database.Config{
		Host:     "localhost",
		Port:     "3306",
		User:     "root",
		Password: "123456",
		Database: "social_media_db",
	}

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Check user 'asd'
	var user models.User
	if err := database.DB.Where("username = ?", "asd").First(&user).Error; err != nil {
		log.Fatal("User not found:", err)
	}

	fmt.Printf("User: %s (ID: %d)\n", user.Username, user.ID)
	fmt.Printf("HasSetAttributes: %v\n", user.HasSetAttributes)

	// Get user attributes
	var userAttributes []models.UserAttribute
	if err := database.DB.Preload("Category").Preload("Attribute").
		Where("user_id = ?", user.ID).Find(&userAttributes).Error; err != nil {
		log.Fatal("Failed to fetch attributes:", err)
	}

	fmt.Printf("\nFound %d attributes:\n", len(userAttributes))
	for _, ua := range userAttributes {
		fmt.Printf("- Category: %s, Attribute: %s\n", ua.Category.Name, ua.Attribute.Name)
	}

	// Check attribute categories
	var categories []models.AttributeCategory
	if err := database.DB.Find(&categories).Error; err != nil {
		log.Fatal("Failed to fetch categories:", err)
	}

	fmt.Printf("\nTotal attribute categories: %d\n", len(categories))
	
	// Check total attributes
	var attributes []models.Attribute
	if err := database.DB.Find(&attributes).Error; err != nil {
		log.Fatal("Failed to fetch attributes:", err)
	}
	
	fmt.Printf("Total attributes in database: %d\n", len(attributes))
}