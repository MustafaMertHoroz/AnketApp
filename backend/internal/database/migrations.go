package database

import (
	"log"
	"gorm.io/gorm"
)

// RunMigrations runs custom migrations
func RunMigrations(db *gorm.DB) error {
	log.Println("Running custom migrations...")
	
	// Check if quote_content column exists
	var columnExists bool
	err := db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'posts' 
			AND column_name = 'quote_content'
		)
	`).Scan(&columnExists).Error
	
	if err != nil {
		log.Printf("Error checking column existence: %v", err)
		return err
	}
	
	if !columnExists {
		log.Println("Adding quote_content column to posts table...")
		err = db.Exec("ALTER TABLE posts ADD COLUMN quote_content TEXT DEFAULT ''").Error
		if err != nil {
			log.Printf("Error adding column: %v", err)
			return err
		}
		log.Println("quote_content column added successfully")
		
		// Update existing retweets
		err = db.Exec("UPDATE posts SET quote_content = '' WHERE quote_content IS NULL AND original_post_id IS NOT NULL").Error
		if err != nil {
			log.Printf("Error updating existing retweets: %v", err)
		}
	} else {
		log.Println("quote_content column already exists")
	}
	
	// Check if community_id column exists
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'posts' 
			AND column_name = 'community_id'
		)
	`).Scan(&columnExists).Error
	
	if err != nil {
		log.Printf("Error checking community_id column existence: %v", err)
		return err
	}
	
	if !columnExists {
		log.Println("Adding community_id column to posts table...")
		err = db.Exec("ALTER TABLE posts ADD COLUMN community_id BIGINT UNSIGNED NULL").Error
		if err != nil {
			log.Printf("Error adding community_id column: %v", err)
			return err
		}
		
		// Add foreign key constraint
		err = db.Exec("ALTER TABLE posts ADD CONSTRAINT fk_posts_community FOREIGN KEY (community_id) REFERENCES communities(id) ON DELETE SET NULL").Error
		if err != nil {
			log.Printf("Error adding foreign key constraint: %v", err)
			// Not critical, continue
		}
		
		log.Println("community_id column added successfully")
	} else {
		log.Println("community_id column already exists")
	}
	
	// Check if is_private column exists in polls table
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'polls' 
			AND column_name = 'is_private'
		)
	`).Scan(&columnExists).Error
	
	if err != nil {
		log.Printf("Error checking is_private column existence: %v", err)
		return err
	}
	
	if !columnExists {
		log.Println("Adding is_private column to polls table...")
		err = db.Exec("ALTER TABLE polls ADD COLUMN is_private BOOLEAN DEFAULT FALSE").Error
		if err != nil {
			log.Printf("Error adding is_private column: %v", err)
			return err
		}
		log.Println("is_private column added successfully")
	} else {
		log.Println("is_private column already exists")
	}

	// Check if share_link column exists in polls table
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'polls' 
			AND column_name = 'share_link'
		)
	`).Scan(&columnExists).Error
	
	if err != nil {
		log.Printf("Error checking share_link column existence: %v", err)
		return err
	}
	
	if !columnExists {
		log.Println("Adding share_link column to polls table...")
		err = db.Exec("ALTER TABLE polls ADD COLUMN share_link VARCHAR(100) UNIQUE").Error
		if err != nil {
			log.Printf("Error adding share_link column: %v", err)
			return err
		}
		log.Println("share_link column added successfully")
	} else {
		log.Println("share_link column already exists")
	}
	
	// Check if community_id column exists in polls table
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'polls' 
			AND column_name = 'community_id'
		)
	`).Scan(&columnExists).Error
	
	if err != nil {
		log.Printf("Error checking community_id column existence in polls: %v", err)
		return err
	}
	
	if !columnExists {
		log.Println("Adding community_id column to polls table...")
		err = db.Exec("ALTER TABLE polls ADD COLUMN community_id BIGINT UNSIGNED NULL").Error
		if err != nil {
			log.Printf("Error adding community_id column to polls: %v", err)
			return err
		}
		
		// Add foreign key constraint
		err = db.Exec("ALTER TABLE polls ADD CONSTRAINT fk_polls_community FOREIGN KEY (community_id) REFERENCES communities(id) ON DELETE SET NULL").Error
		if err != nil {
			log.Printf("Error adding foreign key constraint: %v", err)
			// Not critical, continue
		}
		
		log.Println("community_id column added to polls successfully")
	} else {
		log.Println("community_id column already exists in polls")
	}
	
	return nil
}