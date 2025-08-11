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

	// Check all constraints on user_attributes
	fmt.Println("=== All Constraints on user_attributes ===")
	
	var constraints []struct {
		ConstraintName string
		ConstraintType string
		TableName      string
	}
	
	database.DB.Raw(`
		SELECT constraint_name, constraint_type, table_name
		FROM information_schema.table_constraints
		WHERE table_name = 'user_attributes'
		ORDER BY constraint_type, constraint_name
	`).Scan(&constraints)
	
	for _, c := range constraints {
		fmt.Printf("Type: %-20s Name: %-40s Table: %s\n", c.ConstraintType, c.ConstraintName, c.TableName)
	}

	// Check all indexes
	fmt.Println("\n=== All Indexes on user_attributes ===")
	
	var indexes []struct {
		IndexName string
		ColumnName string
	}
	
	database.DB.Raw(`
		SELECT indexname, indexdef
		FROM pg_indexes
		WHERE tablename = 'user_attributes'
	`).Scan(&indexes)
	
	for _, idx := range indexes {
		fmt.Printf("Index: %s - Definition: %s\n", idx.IndexName, idx.ColumnName)
	}

	// Let's manually create the missing unique constraint
	fmt.Println("\n=== Creating Missing Unique Constraint ===")
	
	// First check if the constraint exists
	var constraintExists bool
	database.DB.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.table_constraints 
			WHERE table_name = 'user_attributes' 
			AND constraint_name = 'idx_user_category'
			AND constraint_type = 'UNIQUE'
		)
	`).Scan(&constraintExists)
	
	if !constraintExists {
		fmt.Println("Creating unique index idx_user_category...")
		if err := database.DB.Exec(`
			CREATE UNIQUE INDEX idx_user_category ON user_attributes(user_id, category_id)
		`).Error; err != nil {
			fmt.Printf("Error creating index: %v\n", err)
		} else {
			fmt.Println("Index created successfully!")
		}
	} else {
		fmt.Println("Unique constraint idx_user_category already exists")
	}
}