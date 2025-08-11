package services

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
	
	storage_go "github.com/supabase-community/storage-go"
	"github.com/google/uuid"
	"anketapp/internal/config"
)

type StorageService struct {
	supabaseClient *storage_go.Client
	supabaseConfig config.SupabaseConfig
}

func NewStorageService() (*StorageService, error) {
	client, err := config.InitSupabaseStorage()
	if err != nil {
		return nil, err
	}
	
	return &StorageService{
		supabaseClient: client,
		supabaseConfig: config.GetSupabaseConfig(),
	}, nil
}

// UploadFile uploads a file to either Supabase or local storage
func (s *StorageService) UploadFile(file multipart.File, header *multipart.FileHeader, uploadType string) (string, error) {
	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	filename := fmt.Sprintf("%s_%d_%s%s", uploadType, time.Now().Unix(), uuid.New().String()[:8], ext)
	
	// If Supabase is configured, use it
	if s.supabaseClient != nil {
		fmt.Println("Using Supabase storage for upload")
		return s.uploadToSupabase(file, filename, uploadType)
	}
	
	// Otherwise, use local storage
	fmt.Println("Using local storage for upload")
	return s.uploadToLocal(file, filename, uploadType)
}

func (s *StorageService) uploadToSupabase(file multipart.File, filename string, uploadType string) (string, error) {
	// Create path in bucket
	path := fmt.Sprintf("%s/%s", uploadType, filename)
	
	fmt.Printf("DEBUG: Uploading to Supabase - Bucket: %s, Path: %s\n", s.supabaseConfig.BucketName, path)
	
	// Upload to Supabase
	response, err := s.supabaseClient.UploadFile(s.supabaseConfig.BucketName, path, file)
	if err != nil {
		fmt.Printf("ERROR: Supabase upload failed: %v\n", err)
		return "", fmt.Errorf("failed to upload to Supabase: %w", err)
	}
	
	fmt.Printf("DEBUG: Supabase upload response: %+v\n", response)
	
	// Return public URL
	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", 
		s.supabaseConfig.URL, 
		s.supabaseConfig.BucketName, 
		path)
	
	fmt.Printf("DEBUG: Returning public URL: %s\n", publicURL)
	
	return publicURL, nil
}

func (s *StorageService) uploadToLocal(file multipart.File, filename string, uploadType string) (string, error) {
	// Create upload directory if it doesn't exist
	uploadDir := fmt.Sprintf("uploads/%s", uploadType)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}
	
	// Create destination file
	destPath := filepath.Join(uploadDir, filename)
	destFile, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()
	
	// Copy file content
	if _, err := io.Copy(destFile, file); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}
	
	// Return relative path for local storage
	return "/" + strings.ReplaceAll(destPath, "\\", "/"), nil
}

// DeleteFile deletes a file from storage
func (s *StorageService) DeleteFile(fileURL string) error {
	// If using Supabase
	if s.supabaseClient != nil && strings.Contains(fileURL, s.supabaseConfig.URL) {
		// Extract path from URL
		parts := strings.Split(fileURL, fmt.Sprintf("%s/", s.supabaseConfig.BucketName))
		if len(parts) != 2 {
			return fmt.Errorf("invalid Supabase URL")
		}
		
		path := parts[1]
		_, err := s.supabaseClient.RemoveFile(s.supabaseConfig.BucketName, []string{path})
		return err
	}
	
	// If using local storage
	if strings.HasPrefix(fileURL, "/uploads/") {
		localPath := strings.TrimPrefix(fileURL, "/")
		return os.Remove(localPath)
	}
	
	return nil
}