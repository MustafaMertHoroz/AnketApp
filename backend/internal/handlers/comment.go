package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"anketapp/internal/database"
	"anketapp/internal/models"
)

// CreatePostComment creates a new comment on a post
func CreatePostComment(c *gin.Context) {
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

	// Check if post exists
	var post models.Post
	if err := database.DB.First(&post, postID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	var req models.CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	postIDUint := uint(postID)
	comment := models.Comment{
		UserID:  user.ID,
		PostID:  &postIDUint,
		Content: req.Content,
	}

	if err := database.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	// Load user data for response
	database.DB.Preload("User").First(&comment, comment.ID)

	response := models.CommentResponse{
		ID:         comment.ID,
		UserID:     comment.UserID,
		Username:   comment.User.Username,
		UserAvatar: comment.User.AvatarURL,
		Content:    comment.Content,
		CreatedAt:  comment.CreatedAt,
		IsOwner:    true,
	}

	c.JSON(http.StatusCreated, response)
}

// CreatePollComment creates a new comment on a poll
func CreatePollComment(c *gin.Context) {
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

	pollID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	// Check if poll exists
	var poll models.Poll
	if err := database.DB.First(&poll, pollID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
		return
	}

	var req models.CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pollIDUint := uint(pollID)
	comment := models.Comment{
		UserID:  user.ID,
		PollID:  &pollIDUint,
		Content: req.Content,
	}

	if err := database.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
		return
	}

	// Load user data for response
	database.DB.Preload("User").First(&comment, comment.ID)

	response := models.CommentResponse{
		ID:         comment.ID,
		UserID:     comment.UserID,
		Username:   comment.User.Username,
		UserAvatar: comment.User.AvatarURL,
		Content:    comment.Content,
		CreatedAt:  comment.CreatedAt,
		IsOwner:    true,
	}

	c.JSON(http.StatusCreated, response)
}

// GetPostComments gets all comments for a post
func GetPostComments(c *gin.Context) {
	username := c.GetHeader("X-Username")
	var userID uint
	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			userID = user.ID
		}
	}

	postID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var comments []models.Comment
	if err := database.DB.Preload("User").Where("post_id = ?", postID).Order("created_at desc").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch comments"})
		return
	}

	response := models.CommentListResponse{
		Comments: make([]models.CommentResponse, len(comments)),
		Total:    int64(len(comments)),
	}

	for i, comment := range comments {
		response.Comments[i] = models.CommentResponse{
			ID:         comment.ID,
			UserID:     comment.UserID,
			Username:   comment.User.Username,
			UserAvatar: comment.User.AvatarURL,
			Content:    comment.Content,
			CreatedAt:  comment.CreatedAt,
			IsOwner:    comment.UserID == userID,
		}
	}

	c.JSON(http.StatusOK, response)
}

// GetPollComments gets all comments for a poll
func GetPollComments(c *gin.Context) {
	username := c.GetHeader("X-Username")
	var userID uint
	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			userID = user.ID
		}
	}

	pollID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	var comments []models.Comment
	if err := database.DB.Preload("User").Where("poll_id = ?", pollID).Order("created_at desc").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch comments"})
		return
	}

	response := models.CommentListResponse{
		Comments: make([]models.CommentResponse, len(comments)),
		Total:    int64(len(comments)),
	}

	for i, comment := range comments {
		response.Comments[i] = models.CommentResponse{
			ID:         comment.ID,
			UserID:     comment.UserID,
			Username:   comment.User.Username,
			UserAvatar: comment.User.AvatarURL,
			Content:    comment.Content,
			CreatedAt:  comment.CreatedAt,
			IsOwner:    comment.UserID == userID,
		}
	}

	c.JSON(http.StatusOK, response)
}

// DeleteComment deletes a comment
func DeleteComment(c *gin.Context) {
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

	commentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid comment ID"})
		return
	}

	var comment models.Comment
	if err := database.DB.First(&comment, commentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Comment not found"})
		return
	}

	if comment.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only delete your own comments"})
		return
	}

	if err := database.DB.Delete(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete comment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comment deleted successfully"})
}