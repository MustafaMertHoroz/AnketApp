package main

import (
	"fmt"
	"log"
	"anketapp/internal/config"
	"anketapp/internal/database"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	if err := database.Connect(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Check user_attributes table schema
	fmt.Println("=== user_attributes Table Schema ===")
	
	type ColumnInfo struct {
		ColumnName string
		DataType   string
		IsNullable string
	}
	
	var columns []ColumnInfo
	database.DB.Raw(`
		SELECT column_name, data_type, is_nullable 
		FROM information_schema.columns 
		WHERE table_name = 'user_attributes' 
		ORDER BY ordinal_position
	`).Scan(&columns)
	
	for _, col := range columns {
		fmt.Printf("Column: %-20s Type: %-20s Nullable: %s\n", col.ColumnName, col.DataType, col.IsNullable)
	}

	// Check for unique constraints
	fmt.Println("\n=== Unique Constraints ===")
	type ConstraintInfo struct {
		ConstraintName string
		ColumnName     string
	}
	
	var constraints []ConstraintInfo
	database.DB.Raw(`
		SELECT tc.constraint_name, kcu.column_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
		ON tc.constraint_name = kcu.constraint_name
		WHERE tc.table_name = 'user_attributes'
		AND tc.constraint_type = 'UNIQUE'
		ORDER BY tc.constraint_name, kcu.ordinal_position
	`).Scan(&constraints)
	
	for _, con := range constraints {
		fmt.Printf("Constraint: %-40s Column: %s\n", con.ConstraintName, con.ColumnName)
	}

	// Check all data in user_attributes
	fmt.Println("\n=== All user_attributes Data ===")
	type UserAttributeData struct {
		ID          uint
		UserID      uint
		CategoryID  uint
		AttributeID uint
		CreatedAt   string
		UpdatedAt   string
	}
	
	var allData []UserAttributeData
	database.DB.Table("user_attributes").Scan(&allData)
	
	fmt.Printf("Total records: %d\n", len(allData))
	for _, data := range allData {
		fmt.Printf("ID: %d, UserID: %d, CategoryID: %d, AttributeID: %d, Created: %s, Updated: %s\n",
			data.ID, data.UserID, data.CategoryID, data.AttributeID, data.CreatedAt, data.UpdatedAt)
	}

	// Check users table for has_set_attributes
	fmt.Println("\n=== Users with has_set_attributes = true ===")
	type UserInfo struct {
		ID                uint
		Username          string
		HasSetAttributes bool
	}
	
	var users []UserInfo
	database.DB.Table("users").Select("id, username, has_set_attributes").Where("has_set_attributes = ?", true).Scan(&users)
	
	for _, user := range users {
		var attrCount int64
		database.DB.Table("user_attributes").Where("user_id = ?", user.ID).Count(&attrCount)
		fmt.Printf("User: %-15s (ID: %d) - Attributes in DB: %d\n", user.Username, user.ID, attrCount)
	}
}