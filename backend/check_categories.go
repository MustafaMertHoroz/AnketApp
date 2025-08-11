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

	// Get all categories
	var categories []models.AttributeCategory
	database.DB.Find(&categories)
	
	fmt.Println("=== All Attribute Categories ===")
	for _, cat := range categories {
		fmt.Printf("ID: %d, Name: %s, Type: %s\n", cat.ID, cat.Name, cat.Type)
		
		// Get attributes for this category
		var attrs []models.Attribute
		database.DB.Where("category_id = ?", cat.ID).Find(&attrs)
		for _, attr := range attrs {
			fmt.Printf("  - Attribute ID: %d, Name: %s\n", attr.ID, attr.Name)
		}
	}
}