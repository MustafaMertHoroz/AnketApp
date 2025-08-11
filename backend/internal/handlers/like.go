package handlers

import (
	"fmt"
	"net/http"
	"anketapp/internal/database"
	"anketapp/internal/models"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LikeHandler struct{}

func NewLikeHandler() *LikeHandler {
	return &LikeHandler{}
}

func (h *LikeHandler) LikePost(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	postIDStr := c.Param("id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var post models.Post
	if err := database.DB.Where("id = ?", postID).First(&post).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	var existingLike models.Like
	err = database.DB.Where("user_id = ? AND post_id = ?", user.ID, postID).First(&existingLike).Error
	
	if err == gorm.ErrRecordNotFound {
		like := models.Like{
			UserID: user.ID,
			PostID: uint(postID),
		}
		
		if err := database.DB.Create(&like).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like post"})
			return
		}

		database.DB.Model(&post).Update("like_count", gorm.Expr("like_count + ?", 1))
		c.JSON(http.StatusOK, gin.H{"success": true, "liked": true})
	} else if err == nil {
		// Like exists, remove it
		if err := database.DB.Unscoped().Delete(&existingLike).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike post"})
			return
		}

		database.DB.Model(&post).Update("like_count", gorm.Expr("like_count - ?", 1))
		c.JSON(http.StatusOK, gin.H{"success": true, "liked": false})
	} else {
		// Other error occurred
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check like status"})
		return
	}
}

func (h *LikeHandler) RetweetPost(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username required"})
		return
	}

	postIDStr := c.Param("id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var req models.RetweetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("JSON binding error: %v\n", err)
		fmt.Printf("Request body: %+v\n", c.Request.Body)
		// JSON binding başarısız olursa, boş quote_content ile devam et
		req = models.RetweetRequest{
			PostID: uint(postID),
			QuoteContent: "",
		}
	} else {
		fmt.Printf("Successfully bound request: %+v\n", req)
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var originalPost models.Post
	if err := database.DB.Where("id = ?", postID).First(&originalPost).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	var existingRetweet models.Post
	err = database.DB.Where("user_id = ? AND original_post_id = ?", user.ID, postID).First(&existingRetweet).Error
	
	if err == gorm.ErrRecordNotFound {
		retweet := models.Post{
			UserID:         user.ID,
			OriginalPostID: &originalPost.ID,
			QuoteContent:   req.QuoteContent,
			Content:        "",
		}
		
		fmt.Printf("Creating retweet with quote_content: '%s'\n", req.QuoteContent)
		
		if err := database.DB.Create(&retweet).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retweet"})
			return
		}

		database.DB.Model(&originalPost).Update("retweet_count", gorm.Expr("retweet_count + ?", 1))
		
		// Reload with proper associations
		database.DB.Preload("User").Preload("OriginalPost").Preload("OriginalPost.User").First(&retweet, retweet.ID)
		
		response := models.PostResponse{
			ID:            retweet.ID,
			UserID:        retweet.UserID,
			Username:      retweet.User.Username,
			UserAvatarURL: retweet.User.AvatarURL,
			Content:       retweet.Content,
			QuoteContent:  retweet.QuoteContent,
			LikeCount:     0,
			RetweetCount:  0,
			CreatedAt:     retweet.CreatedAt,
		}
		
		if retweet.OriginalPost != nil {
			response.OriginalPost = &models.PostResponse{
				ID:            retweet.OriginalPost.ID,
				UserID:        retweet.OriginalPost.UserID,
				Username:      retweet.OriginalPost.User.Username,
				UserAvatarURL: retweet.OriginalPost.User.AvatarURL,
				Content:       retweet.OriginalPost.Content,
				ImageURL:      retweet.OriginalPost.ImageURL,
				LikeCount:     retweet.OriginalPost.LikeCount,
				RetweetCount:  retweet.OriginalPost.RetweetCount,
				CreatedAt:     retweet.OriginalPost.CreatedAt,
			}
		}
		
		c.JSON(http.StatusOK, gin.H{"success": true, "retweeted": true, "post": response})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Already retweeted this post"})
	}
}