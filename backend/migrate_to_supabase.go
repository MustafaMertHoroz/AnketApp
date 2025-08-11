package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"regexp"
	
	"github.com/joho/godotenv"
	storage_go "github.com/supabase-community/storage-go"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Username  string
	AvatarURL string `gorm:"column:avatar_url"`
}

func (User) TableName() string {
	return "users"
}

type Post struct {
	ID       uint   `gorm:"primaryKey"`
	ImageURL string `gorm:"column:image_url"`
}

func (Post) TableName() string {
	return "posts"
}

type Poll struct {
	ID       uint   `gorm:"primaryKey"`
	ImageURL string `gorm:"column:image_url"`
}

func (Poll) TableName() string {
	return "polls"
}

// Clean filename for Supabase
func cleanFilename(filename string) string {
	// Remove Turkish characters and special chars
	replacements := map[string]string{
		"ı": "i", "İ": "I", "ğ": "g", "Ğ": "G",
		"ü": "u", "Ü": "U", "ş": "s", "Ş": "S",
		"ö": "o", "Ö": "O", "ç": "c", "Ç": "C",
		" ": "_", ",": "_", "(": "_", ")": "_",
	}
	
	result := filename
	for old, new := range replacements {
		result = strings.ReplaceAll(result, old, new)
	}
	
	// Remove any remaining non-alphanumeric characters except dots, dashes and underscores
	reg := regexp.MustCompile(`[^a-zA-Z0-9._-]`)
	result = reg.ReplaceAllString(result, "_")
	
	// Remove multiple underscores
	reg = regexp.MustCompile(`_+`)
	result = reg.ReplaceAllString(result, "_")
	
	return result
}

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize Supabase client
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_API_KEY")
	bucketName := os.Getenv("SUPABASE_BUCKET_NAME")

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("Supabase credentials not found in .env")
	}

	client := storage_go.NewClient(
		supabaseURL+"/storage/v1",
		supabaseKey,
		nil,
	)

	// Connect to database - use actual DB name
	dbName := "social_media_db"
	
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		dbName,
		os.Getenv("DB_PORT"),
	)
	
	fmt.Printf("Connecting to database: %s\n", dbName)
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Migrate avatars
	fmt.Println("Migrating user avatars...")
	migrateAvatars(db, client, bucketName)

	// Migrate post images
	fmt.Println("\nMigrating post images...")
	migratePostImages(db, client, bucketName)

	// Migrate poll images
	fmt.Println("\nMigrating poll images...")
	migratePollImages(db, client, bucketName)

	fmt.Println("\nMigration completed!")
}

func migrateAvatars(db *gorm.DB, client *storage_go.Client, bucketName string) {
	var users []User
	db.Where("avatar_url LIKE ?", "/uploads/avatars/%").Find(&users)

	for _, user := range users {
		localPath := "." + user.AvatarURL
		filename := cleanFilename(filepath.Base(user.AvatarURL))
		supabasePath := "avatars/" + filename

		if err := uploadFile(client, bucketName, localPath, supabasePath); err != nil {
			log.Printf("Failed to upload avatar for user %s: %v", user.Username, err)
			continue
		}

		// Update database with new URL
		newURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", 
			os.Getenv("SUPABASE_URL"), bucketName, supabasePath)
		
		db.Model(&User{}).Where("id = ?", user.ID).Update("avatar_url", newURL)
		fmt.Printf("✓ Migrated avatar for user: %s\n", user.Username)
	}
}

func migratePostImages(db *gorm.DB, client *storage_go.Client, bucketName string) {
	var posts []Post
	db.Where("image_url LIKE ?", "/uploads/posts/%").Find(&posts)

	for _, post := range posts {
		localPath := "." + post.ImageURL
		filename := cleanFilename(filepath.Base(post.ImageURL))
		supabasePath := "posts/" + filename

		if err := uploadFile(client, bucketName, localPath, supabasePath); err != nil {
			log.Printf("Failed to upload image for post %d: %v", post.ID, err)
			continue
		}

		// Update database with new URL
		newURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", 
			os.Getenv("SUPABASE_URL"), bucketName, supabasePath)
		
		db.Model(&Post{}).Where("id = ?", post.ID).Update("image_url", newURL)
		fmt.Printf("✓ Migrated image for post ID: %d\n", post.ID)
	}
}

func migratePollImages(db *gorm.DB, client *storage_go.Client, bucketName string) {
	var polls []Poll
	db.Where("image_url LIKE ?", "/uploads/polls/%").Find(&polls)

	for _, poll := range polls {
		localPath := "." + poll.ImageURL
		filename := cleanFilename(filepath.Base(poll.ImageURL))
		supabasePath := "polls/" + filename

		if err := uploadFile(client, bucketName, localPath, supabasePath); err != nil {
			log.Printf("Failed to upload image for poll %d: %v", poll.ID, err)
			continue
		}

		// Update database with new URL
		newURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", 
			os.Getenv("SUPABASE_URL"), bucketName, supabasePath)
		
		db.Model(&Poll{}).Where("id = ?", poll.ID).Update("image_url", newURL)
		fmt.Printf("✓ Migrated image for poll ID: %d\n", poll.ID)
	}
}

func uploadFile(client *storage_go.Client, bucketName, localPath, supabasePath string) error {
	// Check if file exists
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", localPath)
	}

	// Open file
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Upload to Supabase
	_, err = client.UploadFile(bucketName, supabasePath, file)
	if err != nil {
		// If file already exists, it's okay
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return err
	}

	return nil
}