package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"anketapp/internal/models"
	"gorm.io/gorm"
)

type CommunityHandler struct {
	db *gorm.DB
}

func NewCommunityHandler(db *gorm.DB) *CommunityHandler {
	return &CommunityHandler{db: db}
}

// CreateCommunity creates a new community
func (h *CommunityHandler) CreateCommunity(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username header required"})
		return
	}

	var req models.CreateCommunityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user
	var user models.User
	if err := h.db.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check if community name already exists
	var existingCommunity models.Community
	if err := h.db.Where("name = ?", req.Name).First(&existingCommunity).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Topluluk adı zaten kullanımda"})
		return
	}

	// Create community
	community := models.Community{
		Name:        req.Name,
		Description: req.Description,
		IsPrivate:   req.IsPrivate,
		OwnerID:     user.ID,
	}

	// Start transaction
	tx := h.db.Begin()

	if err := tx.Create(&community).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Topluluk oluşturulamadı"})
		return
	}

	// Add owner as member
	member := models.CommunityMember{
		CommunityID: community.ID,
		UserID:      user.ID,
		Role:        "owner",
	}

	if err := tx.Create(&member).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Topluluk üyeliği oluşturulamadı"})
		return
	}

	tx.Commit()

	// Return response
	response := models.CommunityResponse{
		ID:          community.ID,
		Name:        community.Name,
		Description: community.Description,
		IsPrivate:   community.IsPrivate,
		OwnerID:     community.OwnerID,
		OwnerName:   user.Username,
		MemberCount: 1,
		IsMember:    true,
		UserRole:    "owner",
		CreatedAt:   community.CreatedAt,
	}

	c.JSON(http.StatusCreated, response)
}

// GetCommunities returns list of communities
func (h *CommunityHandler) GetCommunities(c *gin.Context) {
	username := c.GetHeader("X-Username")
	
	var user *models.User
	if username != "" {
		var u models.User
		if err := h.db.Where("username = ?", username).First(&u).Error; err == nil {
			user = &u
		}
	}

	// Get query params
	search := c.Query("search")
	showPrivate := c.Query("show_private") == "true"

	query := h.db.Model(&models.Community{})
	
	// Filter by search term
	if search != "" {
		query = query.Where("LOWER(name) LIKE LOWER(?) OR LOWER(description) LIKE LOWER(?)", 
			"%"+search+"%", "%"+search+"%")
	}

	// Filter private communities
	if !showPrivate {
		query = query.Where("is_private = ?", false)
	}

	var communities []models.Community
	if err := query.Preload("Owner").Find(&communities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Topluluklar yüklenemedi"})
		return
	}

	// Build response
	var response []models.CommunityResponse
	for _, community := range communities {
		// Get member count
		var memberCount int64
		h.db.Model(&models.CommunityMember{}).Where("community_id = ?", community.ID).Count(&memberCount)

		resp := models.CommunityResponse{
			ID:          community.ID,
			Name:        community.Name,
			Description: community.Description,
			IsPrivate:   community.IsPrivate,
			OwnerID:     community.OwnerID,
			OwnerName:   community.Owner.Username,
			MemberCount: memberCount,
			CreatedAt:   community.CreatedAt,
		}

		// Check if user is member
		if user != nil {
			var member models.CommunityMember
			if err := h.db.Where("community_id = ? AND user_id = ?", community.ID, user.ID).First(&member).Error; err == nil {
				resp.IsMember = true
				resp.UserRole = member.Role
			}
		}

		response = append(response, resp)
	}

	c.JSON(http.StatusOK, gin.H{"communities": response})
}

// GetCommunity returns a single community
func (h *CommunityHandler) GetCommunity(c *gin.Context) {
	username := c.GetHeader("X-Username")
	communityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid community ID"})
		return
	}

	var user *models.User
	if username != "" {
		var u models.User
		if err := h.db.Where("username = ?", username).First(&u).Error; err == nil {
			user = &u
		}
	}

	var community models.Community
	if err := h.db.Preload("Owner").First(&community, communityID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topluluk bulunamadı"})
		return
	}

	// Get member count
	var memberCount int64
	h.db.Model(&models.CommunityMember{}).Where("community_id = ?", community.ID).Count(&memberCount)

	response := models.CommunityResponse{
		ID:          community.ID,
		Name:        community.Name,
		Description: community.Description,
		IsPrivate:   community.IsPrivate,
		OwnerID:     community.OwnerID,
		OwnerName:   community.Owner.Username,
		MemberCount: memberCount,
		CreatedAt:   community.CreatedAt,
	}

	// Check if user is member
	if user != nil {
		var member models.CommunityMember
		if err := h.db.Where("community_id = ? AND user_id = ?", community.ID, user.ID).First(&member).Error; err == nil {
			response.IsMember = true
			response.UserRole = member.Role
		}
	}

	// If community is private and user is not member, hide details
	if community.IsPrivate && !response.IsMember {
		c.JSON(http.StatusForbidden, gin.H{"error": "Bu özel topluluğa erişim yetkiniz yok"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// JoinCommunity adds a user to a community
func (h *CommunityHandler) JoinCommunity(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username header required"})
		return
	}

	communityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid community ID"})
		return
	}

	// Get user
	var user models.User
	if err := h.db.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Get community
	var community models.Community
	if err := h.db.First(&community, communityID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topluluk bulunamadı"})
		return
	}

	// Check if already member
	var existingMember models.CommunityMember
	if err := h.db.Where("community_id = ? AND user_id = ?", community.ID, user.ID).First(&existingMember).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Zaten bu topluluğun üyesisiniz"})
		return
	}

	// If community is private, only owner can add members (for now)
	if community.IsPrivate {
		c.JSON(http.StatusForbidden, gin.H{"error": "Bu özel topluluğa katılamazsınız"})
		return
	}

	// Add member
	member := models.CommunityMember{
		CommunityID: community.ID,
		UserID:      user.ID,
		Role:        "member",
	}

	if err := h.db.Create(&member).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Topluluğa katılınamadı"})
		return
	}

	c.JSON(http.StatusOK, models.JoinCommunityResponse{
		Success: true,
		Message: "Topluluğa başarıyla katıldınız",
	})
}

// LeaveCommunity removes a user from a community
func (h *CommunityHandler) LeaveCommunity(c *gin.Context) {
	username := c.GetHeader("X-Username")
	if username == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username header required"})
		return
	}

	communityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid community ID"})
		return
	}

	// Get user
	var user models.User
	if err := h.db.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Get member record
	var member models.CommunityMember
	if err := h.db.Where("community_id = ? AND user_id = ?", communityID, user.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Bu topluluğun üyesi değilsiniz"})
		return
	}

	// Owner cannot leave their own community
	if member.Role == "owner" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Topluluk sahibi topluluğu terk edemez"})
		return
	}

	// Delete member record
	if err := h.db.Delete(&member).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Topluluktan ayrılınamadı"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Topluluktan başarıyla ayrıldınız",
	})
}

// GetCommunityMembers returns members of a community
func (h *CommunityHandler) GetCommunityPosts(c *gin.Context) {
	communityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid community ID"})
		return
	}

	// Get current user
	username := c.GetHeader("X-Username")
	var currentUserID uint
	if username != "" {
		var user models.User
		if err := h.db.Where("username = ?", username).First(&user).Error; err == nil {
			currentUserID = user.ID
		}
	}

	// Check if community exists and user has access
	var community models.Community
	if err := h.db.First(&community, communityID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Community not found"})
		return
	}

	// If private community, check membership
	if community.IsPrivate && currentUserID > 0 {
		var member models.CommunityMember
		if err := h.db.Where("community_id = ? AND user_id = ?", communityID, currentUserID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "This is a private community"})
			return
		}
	}

	// Get posts
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	var posts []models.Post
	query := h.db.Preload("User").Preload("Community").Preload("OriginalPost").Preload("OriginalPost.User").
		Where("community_id = ?", communityID).
		Order("created_at DESC").
		Limit(limit).Offset(offset)

	if err := query.Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

	// Count total posts
	var total int64
	h.db.Model(&models.Post{}).Where("community_id = ?", communityID).Count(&total)

	// Convert to response format
	var response []models.PostResponse
	for _, post := range posts {
		postResp := models.PostResponse{
			ID:            post.ID,
			UserID:        post.UserID,
			Username:      post.User.Username,
			UserAvatarURL: post.User.AvatarURL,
			CommunityID:   post.CommunityID,
			CommunityName: community.Name,
			Content:       post.Content,
			ImageURL:      post.ImageURL,
			QuoteContent:  post.QuoteContent,
			LikeCount:     post.LikeCount,
			RetweetCount:  post.RetweetCount,
			CreatedAt:     post.CreatedAt,
		}

		// Check if current user liked/retweeted
		if currentUserID > 0 {
			var likeCount int64
			h.db.Model(&models.Like{}).Where("user_id = ? AND post_id = ?", currentUserID, post.ID).Count(&likeCount)
			postResp.IsLikedByUser = likeCount > 0

			var retweetCount int64
			h.db.Model(&models.Post{}).Where("user_id = ? AND original_post_id = ?", currentUserID, post.ID).Count(&retweetCount)
			postResp.IsRetweetedByUser = retweetCount > 0
		}

		// Handle retweet
		if post.OriginalPost != nil {
			postResp.OriginalPost = &models.PostResponse{
				ID:            post.OriginalPost.ID,
				UserID:        post.OriginalPost.UserID,
				Username:      post.OriginalPost.User.Username,
				UserAvatarURL: post.OriginalPost.User.AvatarURL,
				Content:       post.OriginalPost.Content,
				ImageURL:      post.OriginalPost.ImageURL,
				LikeCount:     post.OriginalPost.LikeCount,
				RetweetCount:  post.OriginalPost.RetweetCount,
				CreatedAt:     post.OriginalPost.CreatedAt,
			}
		}

		response = append(response, postResp)
	}

	c.JSON(http.StatusOK, models.PostListResponse{
		Posts: response,
		Total: total,
	})
}

func (h *CommunityHandler) GetCommunityMembers(c *gin.Context) {
	username := c.GetHeader("X-Username")
	communityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid community ID"})
		return
	}

	var user *models.User
	if username != "" {
		var u models.User
		if err := h.db.Where("username = ?", username).First(&u).Error; err == nil {
			user = &u
		}
	}

	// Get community
	var community models.Community
	if err := h.db.First(&community, communityID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Topluluk bulunamadı"})
		return
	}

	// Check if user is member (for private communities)
	if community.IsPrivate && user != nil {
		var member models.CommunityMember
		if err := h.db.Where("community_id = ? AND user_id = ?", community.ID, user.ID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "Bu özel topluluğun üyelerini göremezsiniz"})
			return
		}
	}

	// Get members
	var members []models.CommunityMember
	if err := h.db.Preload("User").Where("community_id = ?", communityID).Find(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Üyeler yüklenemedi"})
		return
	}

	// Build response
	type MemberResponse struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
		Role     string `json:"role"`
		JoinedAt time.Time `json:"joined_at"`
	}

	var response []MemberResponse
	for _, member := range members {
		response = append(response, MemberResponse{
			ID:       member.User.ID,
			Username: member.User.Username,
			Role:     member.Role,
			JoinedAt: member.JoinedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"members": response})
}

// GetCommunityPolls returns all polls from a community
func (h *CommunityHandler) GetCommunityPolls(c *gin.Context) {
	communityID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid community ID"})
		return
	}

	// Get current user
	username := c.GetHeader("X-Username")
	var currentUserID uint
	if username != "" {
		var user models.User
		if err := h.db.Where("username = ?", username).First(&user).Error; err == nil {
			currentUserID = user.ID
		}
	}

	// Check if community exists and user has access
	var community models.Community
	if err := h.db.First(&community, communityID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Community not found"})
		return
	}

	// If private community, check membership
	if community.IsPrivate && currentUserID > 0 {
		var member models.CommunityMember
		if err := h.db.Where("community_id = ? AND user_id = ?", communityID, currentUserID).First(&member).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "This is a private community"})
			return
		}
	}

	// Get polls
	var polls []models.Poll
	if err := h.db.Preload("Options").Preload("User").Where("community_id = ?", communityID).Order("created_at desc").Find(&polls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load polls"})
		return
	}

	// Build response using poll handler's helper
	response := models.PollListResponse{
		Total: int64(len(polls)),
		Polls: make([]models.PollResponse, len(polls)),
	}

	for i, poll := range polls {
		// Build poll response manually since buildPollResponse is in poll handler
		var totalVotes int
		for _, option := range poll.Options {
			totalVotes += option.VoteCount
		}

		pollResponse := models.PollResponse{
			ID:         poll.ID,
			UserID:     poll.UserID,
			Username:   poll.User.Username,
			UserAvatar: poll.User.AvatarURL,
			Question:   poll.Question,
			ImageURL:   poll.ImageURL,
			IsPrivate:  poll.IsPrivate,
			ShareLink:  "",
			Options:    make([]models.PollOptionResponse, len(poll.Options)),
			UserVoted:  false,
			CreatedAt:  poll.CreatedAt,
		}

		// Check if user voted
		if currentUserID > 0 {
			var vote models.Vote
			if err := h.db.Where("user_id = ? AND poll_id = ?", currentUserID, poll.ID).First(&vote).Error; err == nil {
				pollResponse.UserVoted = true
				pollResponse.UserVoteID = vote.OptionID
			}
		}

		// Build options
		for j, option := range poll.Options {
			percentage := float64(0)
			if totalVotes > 0 {
				percentage = float64(option.VoteCount) / float64(totalVotes) * 100
			}

			pollResponse.Options[j] = models.PollOptionResponse{
				ID:         option.ID,
				Text:       option.Text,
				VoteCount:  option.VoteCount,
				Percentage: percentage,
				UserVoted:  pollResponse.UserVoted && pollResponse.UserVoteID == option.ID,
			}
		}

		response.Polls[i] = pollResponse
	}

	c.JSON(http.StatusOK, response)
}