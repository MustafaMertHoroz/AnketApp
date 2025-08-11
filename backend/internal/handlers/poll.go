package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"anketapp/internal/database"
	"anketapp/internal/models"
	"anketapp/internal/services"
)

// generateShareLink creates a unique share link for private polls
func generateShareLink() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// CreatePoll godoc
// @Summary Create a new poll
// @Description Create a new poll with question and options
// @Tags polls
// @Accept json
// @Produce json
// @Param username header string true "Username"
// @Param poll body models.CreatePollRequest true "Poll data"
// @Success 201 {object} models.PollResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/polls [post]
func CreatePoll(c *gin.Context) {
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

	var req models.CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}


	poll := models.Poll{
		UserID:      user.ID,
		Question:    req.Question,
		ImageURL:    req.ImageURL,
		IsPrivate:   req.IsPrivate,
		CommunityID: req.CommunityID,
	}

	// Generate share link for private polls
	if req.IsPrivate {
		shareLink, err := generateShareLink()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate share link"})
			return
		}
		poll.ShareLink = &shareLink
	}

	// Create poll and options in transaction
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&poll).Error; err != nil {
			return err
		}

		for _, optionText := range req.Options {
			option := models.PollOption{
				PollID: poll.ID,
				Text:   optionText,
			}
			if err := tx.Create(&option).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create poll"})
		return
	}

	// Load complete poll data
	var completePoll models.Poll
	database.DB.Preload("Options").Preload("User").First(&completePoll, poll.ID)

	c.JSON(http.StatusCreated, buildPollResponse(completePoll, user.ID))
}

// GetPolls godoc
// @Summary Get all polls
// @Description Get all polls with pagination
// @Tags polls
// @Accept json
// @Produce json
// @Param username header string false "Username for checking votes"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} models.PollListResponse
// @Router /api/v1/polls [get]
func GetPolls(c *gin.Context) {
	username := c.GetHeader("X-Username")
	var userID uint

	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			userID = user.ID
		}
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset := (page - 1) * limit

	var polls []models.Poll
	var total int64

	// Build query to filter out private polls unless user is the creator
	query := database.DB.Model(&models.Poll{})
	if userID != 0 {
		query = query.Where("is_private = ? OR user_id = ?", false, userID)
	} else {
		query = query.Where("is_private = ?", false)
	}
	
	query.Count(&total)
	query.Preload("Options").Preload("User").Order("created_at desc").Limit(limit).Offset(offset).Find(&polls)

	response := models.PollListResponse{
		Total: total,
		Polls: make([]models.PollResponse, len(polls)),
	}

	for i, poll := range polls {
		response.Polls[i] = buildPollResponse(poll, userID)
	}

	c.JSON(http.StatusOK, response)
}

// VotePoll godoc
// @Summary Vote on a poll
// @Description Vote for an option in a poll
// @Tags polls
// @Accept json
// @Produce json
// @Param username header string true "Username"
// @Param id path int true "Poll ID"
// @Param vote body models.VoteRequest true "Vote data"
// @Success 200 {object} models.PollResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/polls/{id}/vote [post]
func VotePoll(c *gin.Context) {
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

	var req models.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if poll and option exist
	var poll models.Poll
	if err := database.DB.Preload("Options").First(&poll, pollID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
		return
	}

	// Check if poll is private and user is not the creator
	if poll.IsPrivate && poll.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "This poll is private"})
		return
	}

	// Verify option belongs to poll
	optionFound := false
	for _, option := range poll.Options {
		if option.ID == req.OptionID {
			optionFound = true
			break
		}
	}

	if !optionFound {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid option for this poll"})
		return
	}

	// Check if user already voted
	var existingVote models.Vote
	if err := database.DB.Where("user_id = ? AND poll_id = ?", user.ID, pollID).First(&existingVote).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You have already voted on this poll"})
		return
	}

	// Create vote and update vote count
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		vote := models.Vote{
			UserID:   user.ID,
			PollID:   uint(pollID),
			OptionID: req.OptionID,
		}
		if err := tx.Create(&vote).Error; err != nil {
			return err
		}

		// Increment vote count
		if err := tx.Model(&models.PollOption{}).Where("id = ?", req.OptionID).Update("vote_count", gorm.Expr("vote_count + ?", 1)).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record vote"})
		return
	}

	// Return updated poll
	database.DB.Preload("Options").Preload("User").First(&poll, pollID)
	c.JSON(http.StatusOK, buildPollResponse(poll, user.ID))
}

// Helper function to build poll response
func buildPollResponse(poll models.Poll, userID uint) models.PollResponse {
	var totalVotes int
	for _, option := range poll.Options {
		totalVotes += option.VoteCount
	}

	response := models.PollResponse{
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

	// Set ShareLink if it exists
	if poll.ShareLink != nil {
		response.ShareLink = *poll.ShareLink
	}

	// Check if user voted
	if userID > 0 {
		var vote models.Vote
		if err := database.DB.Where("user_id = ? AND poll_id = ?", userID, poll.ID).First(&vote).Error; err == nil {
			response.UserVoted = true
			response.UserVoteID = vote.OptionID
		}
	}

	// Build options
	for i, option := range poll.Options {
		percentage := 0.0
		if totalVotes > 0 {
			percentage = float64(option.VoteCount) / float64(totalVotes) * 100
		}

		optionResponse := models.PollOptionResponse{
			ID:         option.ID,
			Text:       option.Text,
			VoteCount:  option.VoteCount,
			Percentage: percentage,
			UserVoted:  response.UserVoted && response.UserVoteID == option.ID,
		}
		response.Options[i] = optionResponse
	}

	return response
}

// UploadPollImage godoc
// @Summary Upload image for poll
// @Description Upload an image that can be attached to a poll
// @Tags polls
// @Accept multipart/form-data
// @Produce json
// @Param X-Username header string true "Username"
// @Param image formData file true "Image file"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/polls/upload-image [post]
func UploadPollImage(c *gin.Context) {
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
	imageURL, err := storageService.UploadFile(src, file, "polls")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload file: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "image_url": imageURL})
}

// GetPollResultsByDemographic godoc
// @Summary Get poll results filtered by demographic
// @Description Get poll results filtered by gender and/or age range
// @Tags polls
// @Accept json
// @Produce json
// @Param id path int true "Poll ID"
// @Param gender query string false "Gender filter (male, female, other)"
// @Param age_min query int false "Minimum age"
// @Param age_max query int false "Maximum age"
// @Success 200 {object} models.PollResponse
// @Router /api/v1/polls/{id}/demographic [get]
func GetPollResultsByDemographic(c *gin.Context) {
	pollID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
		return
	}

	gender := c.Query("gender")
	ageMinStr := c.Query("age_min")
	ageMaxStr := c.Query("age_max")

	var poll models.Poll
	if err := database.DB.Preload("Options").Preload("User").First(&poll, pollID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
		return
	}

	// Build query for filtered votes
	voteQuery := database.DB.Model(&models.Vote{}).
		Joins("JOIN users ON users.id = votes.user_id").
		Where("votes.poll_id = ?", pollID)

	if gender != "" {
		voteQuery = voteQuery.Where("users.gender = ?", gender)
	}

	if ageMinStr != "" || ageMaxStr != "" {
		now := time.Now()
		if ageMaxStr != "" {
			ageMax, _ := strconv.Atoi(ageMaxStr)
			// For max age, we want birth dates BEFORE this date (older people)
			minBirthDate := now.AddDate(-ageMax-1, 0, 0)
			voteQuery = voteQuery.Where("users.birth_date >= ?", minBirthDate)
		}
		if ageMinStr != "" {
			ageMin, _ := strconv.Atoi(ageMinStr)
			// For min age, we want birth dates AFTER this date (younger people)
			maxBirthDate := now.AddDate(-ageMin, 0, 0)
			voteQuery = voteQuery.Where("users.birth_date <= ?", maxBirthDate)
		}
	}

	// Get filtered vote counts for each option
	type OptionVoteCount struct {
		OptionID uint
		Count    int64
	}
	var optionCounts []OptionVoteCount
	voteQuery.Select("option_id as option_id, COUNT(*) as count").
		Group("option_id").
		Find(&optionCounts)

	// Create a map for easy lookup
	countMap := make(map[uint]int64)
	var totalFilteredVotes int64
	for _, oc := range optionCounts {
		countMap[oc.OptionID] = oc.Count
		totalFilteredVotes += oc.Count
	}

	// Build response with filtered data
	response := models.PollResponse{
		ID:        poll.ID,
		UserID:    poll.UserID,
		Username:  poll.User.Username,
		Question:  poll.Question,
		ImageURL:  poll.ImageURL,
		Options:   make([]models.PollOptionResponse, len(poll.Options)),
		CreatedAt: poll.CreatedAt,
	}

	// Check if current user voted
	username := c.GetHeader("X-Username")
	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			var vote models.Vote
			if err := database.DB.Where("user_id = ? AND poll_id = ?", user.ID, poll.ID).First(&vote).Error; err == nil {
				response.UserVoted = true
				response.UserVoteID = vote.OptionID
			}
		}
	}

	// Build options with filtered counts
	for i, option := range poll.Options {
		filteredCount := countMap[option.ID]
		percentage := 0.0
		if totalFilteredVotes > 0 {
			percentage = float64(filteredCount) / float64(totalFilteredVotes) * 100
		}

		optionResponse := models.PollOptionResponse{
			ID:         option.ID,
			Text:       option.Text,
			VoteCount:  int(filteredCount),
			Percentage: percentage,
			UserVoted:  response.UserVoted && response.UserVoteID == option.ID,
		}
		response.Options[i] = optionResponse
	}

	c.JSON(http.StatusOK, response)
}

// GetUserPolls godoc
// @Summary Get polls by user
// @Description Get all polls from a specific user
// @Tags polls
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} models.PollListResponse
// @Router /api/v1/polls/user/{username} [get]
func GetUserPolls(c *gin.Context) {
	username := c.Param("username")
	currentUsername := c.GetHeader("X-Username")
	var userID uint

	if currentUsername != "" {
		var currentUser models.User
		if err := database.DB.Where("username = ?", currentUsername).First(&currentUser).Error; err == nil {
			userID = currentUser.ID
		}
	}

	var user models.User
	if err := database.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var polls []models.Poll
	database.DB.Preload("Options").Preload("User").Where("user_id = ?", user.ID).Order("created_at desc").Find(&polls)

	response := models.PollListResponse{
		Total: int64(len(polls)),
		Polls: make([]models.PollResponse, len(polls)),
	}

	for i, poll := range polls {
		response.Polls[i] = buildPollResponse(poll, userID)
	}

	c.JSON(http.StatusOK, response)
}
// GetPollByShareLink godoc
// @Summary Get poll by share link
// @Description Get a private poll using its share link
// @Tags polls
// @Accept json
// @Produce json
// @Param shareLink path string true "Share link"
// @Success 200 {object} models.PollResponse
// @Failure 404 {object} map[string]string
// @Router /api/v1/polls/share/{shareLink} [get]
func GetPollByShareLink(c *gin.Context) {
	shareLink := c.Param("shareLink")
	
	var poll models.Poll
	if err := database.DB.Preload("Options").Preload("User").Where("share_link = ?", shareLink).First(&poll).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Poll not found"})
		return
	}
	
	// Get current user if authenticated
	username := c.GetHeader("X-Username")
	var userID uint
	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			userID = user.ID
		}
	}
	
	c.JSON(http.StatusOK, buildPollResponse(poll, userID))
}

// GetPopularPolls godoc
// @Summary Get popular polls for serial viewing
// @Description Get popular polls based on vote count, excluding user's already voted polls
// @Tags polls
// @Produce json
// @Param username header string false "Username"
// @Param limit query int false "Number of polls to return (default 10)"
// @Success 200 {array} models.PollResponse
// @Router /api/v1/polls/popular [get]
func GetPopularPolls(c *gin.Context) {
	username := c.GetHeader("X-Username")
	limit := 10
	if l := c.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 {
			limit = val
		}
	}

	var polls []models.Poll
	query := database.DB.Preload("Options").Preload("User").
		Where("is_private = ?", false).
		Where("(expires_at IS NULL OR expires_at > ?)", time.Now())

	// If user is logged in, exclude already voted polls
	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			// Subquery to find polls user has already voted on
			subquery := database.DB.Table("poll_votes").
				Select("poll_id").
				Where("user_id = ?", user.ID)
			
			query = query.Where("id NOT IN (?)", subquery)
		}
	}

	// Get polls with vote counts
	type PollWithVotes struct {
		models.Poll
		VoteCount int64
	}
	
	var pollsWithVotes []PollWithVotes
	
	// First get polls
	if err := query.
		Order("created_at DESC").
		Limit(limit * 2). // Get more to sort properly
		Find(&polls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch popular polls"})
		return
	}
	
	// Calculate vote counts and sort
	for _, poll := range polls {
		var voteCount int64
		database.DB.Table("poll_votes").Where("poll_id = ?", poll.ID).Count(&voteCount)
		pollsWithVotes = append(pollsWithVotes, PollWithVotes{
			Poll:      poll,
			VoteCount: voteCount,
		})
	}
	
	// Sort by vote count
	sort.Slice(pollsWithVotes, func(i, j int) bool {
		if pollsWithVotes[i].VoteCount == pollsWithVotes[j].VoteCount {
			return pollsWithVotes[i].CreatedAt.After(pollsWithVotes[j].CreatedAt)
		}
		return pollsWithVotes[i].VoteCount > pollsWithVotes[j].VoteCount
	})
	
	// Take only the requested limit
	polls = []models.Poll{}
	for i := 0; i < limit && i < len(pollsWithVotes); i++ {
		polls = append(polls, pollsWithVotes[i].Poll)
	}

	// Build response
	var userID uint
	if username != "" {
		var user models.User
		if err := database.DB.Where("username = ?", username).First(&user).Error; err == nil {
			userID = user.ID
		}
	}

	var response []models.PollResponse
	for _, poll := range polls {
		response = append(response, buildPollResponse(poll, userID))
	}

	c.JSON(http.StatusOK, response)
}
