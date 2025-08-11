package handlers

import (
	"net/http"
	"strconv"
	"path/filepath"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"anketapp/internal/database"
	"anketapp/internal/models"
	"anketapp/internal/services"
)

// cleanImageURL removes any whitespace and newline characters from URL
func cleanImageURL(url string) string {
	if url == "" {
		return ""
	}
	// Remove all whitespace characters including newlines, tabs, etc.
	return strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(url), "\n", ""), "\r", "")
}

// CreatePost godoc
// @Summary Create a new post
// @Description Create a new post for the authenticated user
// @Tags posts
// @Accept json
// @Produce json
// @Param username header string true "Username"
// @Param post body models.CreatePostRequest true "Post content"
// @Success 201 {object} models.PostResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/posts [post]
func CreatePost(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username header required"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var req models.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// En az bir içerik olmalı
	if req.Content == "" && req.ImageURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Post must have either content or image"})
		return
	}

	// If posting to a community, verify membership
	if req.CommunityID != nil {
		var member models.CommunityMember
		err := database.DB.Where("community_id = ? AND user_id = ?", *req.CommunityID, user.ID).First(&member).Error
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "You must be a member of this community to post"})
			return
		}
	}

	post := models.Post{
		UserID:      user.ID,
		Content:     req.Content,
		ImageURL:    req.ImageURL,
		CommunityID: req.CommunityID,
	}

	if err := database.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create post"})
		return
	}

	// Load community if exists
	var communityName string
	if post.CommunityID != nil {
		var community models.Community
		if err := database.DB.First(&community, *post.CommunityID).Error; err == nil {
			communityName = community.Name
		}
	}

	response := models.PostResponse{
		ID:            post.ID,
		UserID:        post.UserID,
		Username:      user.Username,
		UserAvatarURL: cleanImageURL(user.AvatarURL),
		CommunityID:   post.CommunityID,
		CommunityName: communityName,
		Content:       post.Content,
		ImageURL:      cleanImageURL(post.ImageURL),
		LikeCount:     0,
		RetweetCount:  0,
		CreatedAt:     post.CreatedAt,
	}

	c.JSON(http.StatusCreated, response)
}

// GetPosts godoc
// @Summary Get all posts
// @Description Get all posts with pagination
// @Tags posts
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} models.PostListResponse
// @Router /api/v1/posts [get]
func GetPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	currentUsername := c.GetHeader("X-Username")
	var currentUser models.User
	if currentUsername != "" {
		database.DB.Where("username = ?", currentUsername).First(&currentUser)
	}

	var posts []models.Post
	var total int64

	database.DB.Model(&models.Post{}).Count(&total)
	database.DB.Select("*").Preload("User").Preload("OriginalPost").Preload("OriginalPost.User").Preload("Likes").Order("created_at desc").Limit(limit).Offset(offset).Find(&posts)

	var response models.PostListResponse
	response.Total = total
	response.Posts = make([]models.PostResponse, len(posts))

	fmt.Printf("Found %d posts from database\n", len(posts))
	for i, post := range posts {
		isLiked := false
		isRetweeted := false
		
		if currentUser.ID != 0 {
			for _, like := range post.Likes {
				if like.UserID == currentUser.ID {
					isLiked = true
					break
				}
			}
			
			var retweetCount int64
			database.DB.Model(&models.Post{}).Where("user_id = ? AND original_post_id = ?", currentUser.ID, post.ID).Count(&retweetCount)
			isRetweeted = retweetCount > 0
		}
		
		var originalPostResponse *models.PostResponse
		if post.OriginalPost != nil {
			originalPostResponse = &models.PostResponse{
				ID:            post.OriginalPost.ID,
				UserID:        post.OriginalPost.UserID,
				Username:      post.OriginalPost.User.Username,
				UserAvatarURL: cleanImageURL(post.OriginalPost.User.AvatarURL),
				Content:       post.OriginalPost.Content,
				ImageURL:      cleanImageURL(post.OriginalPost.ImageURL),
				LikeCount:     post.OriginalPost.LikeCount,
				RetweetCount:  post.OriginalPost.RetweetCount,
				CreatedAt:     post.OriginalPost.CreatedAt,
			}
		}
		
		response.Posts[i] = models.PostResponse{
			ID:                post.ID,
			UserID:            post.UserID,
			Username:          post.User.Username,
			UserAvatarURL:     cleanImageURL(post.User.AvatarURL),
			Content:           post.Content,
			ImageURL:          cleanImageURL(post.ImageURL),
			OriginalPost:      originalPostResponse,
			QuoteContent:      post.QuoteContent,
			LikeCount:         post.LikeCount,
			RetweetCount:      post.RetweetCount,
			IsLikedByUser:     isLiked,
			IsRetweetedByUser: isRetweeted,
			CreatedAt:         post.CreatedAt,
		}
		
		// Debug log for retweets
		if post.OriginalPost != nil {
			fmt.Printf("Retweet post ID %d has quote_content: '%s' (from DB)\n", post.ID, post.QuoteContent)
			fmt.Printf("Post struct: %+v\n", post)
		}
	}

	c.JSON(http.StatusOK, response)
}

// GetUserPosts godoc
// @Summary Get posts by user
// @Description Get all posts from a specific user
// @Tags posts
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} models.PostListResponse
// @Router /api/v1/posts/user/{username} [get]
func GetUserPosts(c *gin.Context) {
	username := c.Param("username")

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	currentUsername := c.GetHeader("X-Username")
	var currentUser models.User
	if currentUsername != "" {
		database.DB.Where("username = ?", currentUsername).First(&currentUser)
	}

	var posts []models.Post
	database.DB.Select("*").Preload("User").Preload("OriginalPost").Preload("OriginalPost.User").Preload("Likes").
		Where("user_id = ?", user.ID).Order("created_at desc").Find(&posts)

	var response models.PostListResponse
	response.Total = int64(len(posts))
	response.Posts = make([]models.PostResponse, len(posts))

	fmt.Printf("Found %d posts from database\n", len(posts))
	for i, post := range posts {
		isLiked := false
		isRetweeted := false
		
		if currentUser.ID != 0 {
			for _, like := range post.Likes {
				if like.UserID == currentUser.ID {
					isLiked = true
					break
				}
			}
			
			var retweetCount int64
			database.DB.Model(&models.Post{}).Where("user_id = ? AND original_post_id = ?", currentUser.ID, post.ID).Count(&retweetCount)
			isRetweeted = retweetCount > 0
		}
		
		var originalPostResponse *models.PostResponse
		if post.OriginalPost != nil {
			originalPostResponse = &models.PostResponse{
				ID:            post.OriginalPost.ID,
				UserID:        post.OriginalPost.UserID,
				Username:      post.OriginalPost.User.Username,
				UserAvatarURL: cleanImageURL(post.OriginalPost.User.AvatarURL),
				Content:       post.OriginalPost.Content,
				ImageURL:      cleanImageURL(post.OriginalPost.ImageURL),
				LikeCount:     post.OriginalPost.LikeCount,
				RetweetCount:  post.OriginalPost.RetweetCount,
				CreatedAt:     post.OriginalPost.CreatedAt,
			}
		}
		
		response.Posts[i] = models.PostResponse{
			ID:                post.ID,
			UserID:            post.UserID,
			Username:          user.Username,
			UserAvatarURL:     user.AvatarURL,
			Content:           post.Content,
			ImageURL:          cleanImageURL(post.ImageURL),
			OriginalPost:      originalPostResponse,
			QuoteContent:      post.QuoteContent,
			LikeCount:         post.LikeCount,
			RetweetCount:      post.RetweetCount,
			IsLikedByUser:     isLiked,
			IsRetweetedByUser: isRetweeted,
			CreatedAt:         post.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, response)
}

// DeletePost godoc
// @Summary Delete a post
// @Description Delete a post by ID (only owner can delete)
// @Tags posts
// @Accept json
// @Produce json
// @Param username header string true "Username"
// @Param id path int true "Post ID"
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/posts/{id} [delete]
func DeletePost(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username header required"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	postID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var post models.Post
	if err := database.DB.Where("id = ? AND user_id = ?", postID, user.ID).First(&post).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found or you don't have permission"})
		return
	}

	if err := database.DB.Delete(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}

// UploadPostImage godoc
// @Summary Upload image for post
// @Description Upload an image that can be attached to a post
// @Tags posts
// @Accept multipart/form-data
// @Produce json
// @Param X-Username header string true "Username"
// @Param image formData file true "Image file"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/posts/upload-image [post]
func UploadPostImage(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username header required"})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	if file.Size > 10*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size must be less than 10MB"})
		return
	}

	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file type. Only JPG, PNG, GIF, and WEBP are allowed"})
		return
	}

	// Initialize storage service
	storageService, err := services.NewStorageService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize storage service"})
		return
	}

	// Open the file
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer src.Close()

	// Upload file using storage service
	imageURL, err := storageService.UploadFile(src, file, "posts")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "image_url": imageURL})
}