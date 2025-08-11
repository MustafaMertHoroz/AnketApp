package config

import (
	"fmt"
	"os"
	storage_go "github.com/supabase-community/storage-go"
)

type SupabaseConfig struct {
	URL       string
	APIKey    string
	BucketName string
}

func GetSupabaseConfig() SupabaseConfig {
	return SupabaseConfig{
		URL:        os.Getenv("SUPABASE_URL"),
		APIKey:     os.Getenv("SUPABASE_API_KEY"),
		BucketName: getEnvWithDefault("SUPABASE_BUCKET_NAME", "anketapp-images"),
	}
}

func InitSupabaseStorage() (*storage_go.Client, error) {
	config := GetSupabaseConfig()
	
	fmt.Printf("DEBUG: Initializing Supabase Storage\n")
	fmt.Printf("  URL: %s\n", config.URL)
	fmt.Printf("  API Key exists: %v (length: %d)\n", config.APIKey != "", len(config.APIKey))
	fmt.Printf("  Bucket: %s\n", config.BucketName)
	
	if config.URL == "" || config.APIKey == "" {
		fmt.Println("WARNING: Supabase not configured - will use local storage")
		fmt.Println("  Missing URL:", config.URL == "")
		fmt.Println("  Missing API Key:", config.APIKey == "")
		// Return nil if Supabase is not configured
		return nil, nil
	}
	
	client := storage_go.NewClient(
		config.URL+"/storage/v1",
		config.APIKey,
		nil,
	)
	
	return client, nil
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}