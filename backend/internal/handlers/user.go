package handlers

import (
	"log"
	"net/http"
	"anketapp/internal/database"
	"anketapp/internal/models"
	"anketapp/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) GetUserProfile(c *gin.Context) {
	username := c.Param("username")

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check privacy settings (default to public if empty)
	if user.ProfilePrivacy == "" {
		user.ProfilePrivacy = "public"
	}
	
	// Debug log
	log.Printf("User %s privacy: %s", username, user.ProfilePrivacy)
	
	currentUsername := c.GetHeader("X-Username")
	if user.ProfilePrivacy != "public" && currentUsername != username {
		// Check if current user has permission to view
		var currentUser models.User
		if currentUsername == "" || database.DB.Where("username = ?", currentUsername).First(&currentUser).Error != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "This profile is private"})
			return
		}

		if user.ProfilePrivacy == "private" {
			c.JSON(http.StatusForbidden, gin.H{"error": "This profile is private"})
			return
		}

		if user.ProfilePrivacy == "followers" {
			// Check if current user is following
			var follow models.Follow
			if err := database.DB.Where("follower_id = ? AND following_id = ?", currentUser.ID, user.ID).First(&follow).Error; err != nil {
				c.JSON(http.StatusForbidden, gin.H{"error": "This profile is only visible to followers"})
				return
			}
		}
	}

	var postCount int64
	database.DB.Model(&models.Post{}).Where("user_id = ?", user.ID).Count(&postCount)

	var pollCount int64
	database.DB.Model(&models.Poll{}).Where("user_id = ?", user.ID).Count(&pollCount)

	var followerCount int64
	database.DB.Model(&models.Follow{}).Where("following_id = ?", user.ID).Count(&followerCount)

	var followingCount int64
	database.DB.Model(&models.Follow{}).Where("follower_id = ?", user.ID).Count(&followingCount)

	// Check if current user is following this user
	isFollowing := false
	if currentUsername != "" && currentUsername != username {
		var currentUser models.User
		if err := database.DB.Where("username = ?", currentUsername).First(&currentUser).Error; err == nil {
			var follow models.Follow
			if err := database.DB.Where("follower_id = ? AND following_id = ?", currentUser.ID, user.ID).First(&follow).Error; err == nil {
				isFollowing = true
			}
		}
	}

	response := models.UserProfileResponse{
		ID:             user.ID,
		Username:       user.Username,
		Bio:            user.Bio,
		AvatarURL:      user.AvatarURL,
		Gender:         user.Gender,
		Age:            user.CalculateAge(),
		BirthDate:      user.BirthDate,
		PostCount:      postCount,
		PollCount:      pollCount,
		FollowerCount:  followerCount,
		FollowingCount: followingCount,
		IsFollowing:    isFollowing,
		ProfilePrivacy: user.ProfilePrivacy,
		CreatedAt:      user.CreatedAt,
	}

	c.JSON(http.StatusOK, response)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	updates := map[string]interface{}{}
	if req.Bio != "" {
		updates["bio"] = req.Bio
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}

	if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "user": user})
}

func (h *UserHandler) UploadAvatar(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size must be less than 5MB"})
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
	avatarURL, err := storageService.UploadFile(src, file, "avatars")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file: " + err.Error()})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	if err := database.DB.Model(&user).Update("avatar_url", avatarURL).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update avatar"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "avatar_url": avatarURL})
}

func (h *UserHandler) SkipAttributes(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	if err := database.DB.Model(&user).Update("has_set_attributes", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (h *UserHandler) FollowUser(c *gin.Context) {
	followerUsername := c.GetHeader("X-Username")
	if followerUsername == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	followingUsername := c.Param("username")
	if followerUsername == followingUsername {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot follow yourself"})
		return
	}

	var follower, following models.User
	if err := database.DB.Where("username = ?", followerUsername).First(&follower).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Follower not found"})
		return
	}

	if err := database.DB.Where("username = ?", followingUsername).First(&following).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User to follow not found"})
		return
	}

	// Check if already following
	var existingFollow models.Follow
	if err := database.DB.Where("follower_id = ? AND following_id = ?", follower.ID, following.ID).First(&existingFollow).Error; err == nil {
		// Already following, unfollow
		if err := database.DB.Delete(&existingFollow).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unfollow"})
			return
		}
		c.JSON(http.StatusOK, models.FollowResponse{
			Success: true,
			Message: "Unfollowed successfully",
			IsFollowing: false,
		})
		return
	}

	// Not following, create follow
	follow := models.Follow{
		FollowerID:  follower.ID,
		FollowingID: following.ID,
	}

	if err := database.DB.Create(&follow).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to follow"})
		return
	}

	c.JSON(http.StatusOK, models.FollowResponse{
		Success: true,
		Message: "Followed successfully",
		IsFollowing: true,
	})
}

func (h *UserHandler) UpdateSettings(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	var req models.UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	updates := map[string]interface{}{}
	if req.ProfilePrivacy != "" {
		updates["profile_privacy"] = req.ProfilePrivacy
	}

	if len(updates) > 0 {
		if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update settings"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Settings updated successfully"})
}

func (h *UserHandler) GetSettings(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"profile_privacy": user.ProfilePrivacy,
	})
}