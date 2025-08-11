package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	
	_ "anketapp/docs"
	"anketapp/internal/config"
	"anketapp/internal/database"
	"anketapp/internal/handlers"
)

// @title Social Media API
// @version 1.0
// @description This is a social media application backend API.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	cfg := config.LoadConfig()

	if err := database.Connect(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Seed initial data
	if err := database.SeedAttributes(); err != nil {
		log.Fatal("Failed to seed attributes:", err)
	}

	r := gin.Default()

	// Static files for uploads
	r.Static("/uploads", "./uploads")

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-Username")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		userHandler := handlers.NewUserHandler()
		users := api.Group("/users")
		{
			users.GET("/:username", userHandler.GetUserProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.POST("/avatar", userHandler.UploadAvatar)
			users.POST("/skip-attributes", userHandler.SkipAttributes)
			users.POST("/:username/follow", userHandler.FollowUser)
		}

		settings := api.Group("/settings")
		{
			settings.GET("", userHandler.GetSettings)
			settings.PUT("", userHandler.UpdateSettings)
		}

		posts := api.Group("/posts")
		{
			posts.GET("", handlers.GetPosts)
			posts.POST("", handlers.CreatePost)
			posts.POST("/upload-image", handlers.UploadPostImage)
			posts.GET("/user/:username", handlers.GetUserPosts)
			posts.DELETE("/:id", handlers.DeletePost)
			
			likeHandler := handlers.NewLikeHandler()
			posts.POST("/:id/like", likeHandler.LikePost)
			posts.POST("/:id/retweet", likeHandler.RetweetPost)
		}

		polls := api.Group("/polls")
		{
			polls.GET("", handlers.GetPolls)
			polls.POST("", handlers.CreatePoll)
			polls.GET("/popular", handlers.GetPopularPolls)
			polls.GET("/user/:username", handlers.GetUserPolls)
			polls.POST("/:id/vote", handlers.VotePoll)
			polls.POST("/upload-image", handlers.UploadPollImage)
			polls.GET("/:id/demographic", handlers.GetPollResultsByDemographic)
			polls.GET("/share/:shareLink", handlers.GetPollByShareLink)
		}

		attributeHandler := handlers.NewAttributeHandler()
		attributes := api.Group("/attributes")
		{
			attributes.GET("/categories", attributeHandler.GetAttributeCategories)
			attributes.GET("/user/:username", attributeHandler.GetUserAttributes)
			attributes.POST("/set", attributeHandler.SetUserAttributes)
			attributes.GET("/check-status", attributeHandler.CheckUserAttributeStatus)
		}

		communityHandler := handlers.NewCommunityHandler(database.DB)
		communities := api.Group("/communities")
		{
			communities.POST("", communityHandler.CreateCommunity)
			communities.GET("", communityHandler.GetCommunities)
			communities.GET("/:id", communityHandler.GetCommunity)
			communities.POST("/:id/join", communityHandler.JoinCommunity)
			communities.DELETE("/:id/leave", communityHandler.LeaveCommunity)
			communities.GET("/:id/members", communityHandler.GetCommunityMembers)
			communities.GET("/:id/posts", communityHandler.GetCommunityPosts)
			communities.GET("/:id/polls", communityHandler.GetCommunityPolls)
		}

		// Comment routes
		posts.POST("/:id/comments", handlers.CreatePostComment)
		posts.GET("/:id/comments", handlers.GetPostComments)
		polls.POST("/:id/comments", handlers.CreatePollComment)
		polls.GET("/:id/comments", handlers.GetPollComments)
		api.DELETE("/comments/:id", handlers.DeleteComment)
	}

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}