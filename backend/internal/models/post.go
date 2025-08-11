package models

import (
	"time"
	"gorm.io/gorm"
)

type Post struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	UserID           uint           `json:"user_id"`
	User             User           `json:"user" gorm:"foreignKey:UserID"`
	CommunityID      *uint          `json:"community_id" gorm:"index"`
	Community        *Community     `json:"community,omitempty" gorm:"foreignKey:CommunityID"`
	Content          string         `json:"content" gorm:"type:text;not null"`
	ImageURL         string         `json:"image_url" gorm:"type:varchar(500)"`
	OriginalPostID   *uint          `json:"original_post_id" gorm:"index"`
	OriginalPost     *Post          `json:"original_post,omitempty" gorm:"foreignKey:OriginalPostID"`
	QuoteContent     string         `json:"quote_content" gorm:"type:text"`
	LikeCount        int            `json:"like_count" gorm:"default:0"`
	RetweetCount     int            `json:"retweet_count" gorm:"default:0"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
	Likes            []Like         `json:"likes,omitempty" gorm:"foreignKey:PostID"`
	IsLikedByUser    bool           `json:"is_liked_by_user" gorm:"-"`
	IsRetweetedByUser bool          `json:"is_retweeted_by_user" gorm:"-"`
}

type CreatePostRequest struct {
	Content     string `json:"content" binding:"max=280"`
	ImageURL    string `json:"image_url"`
	CommunityID *uint  `json:"community_id"`
}

type UpdatePostRequest struct {
	Content string `json:"content" binding:"required,min=1,max=280"`
}

type PostResponse struct {
	ID                uint           `json:"id"`
	UserID            uint           `json:"user_id"`
	Username          string         `json:"username"`
	UserAvatarURL     string         `json:"user_avatar_url"`
	CommunityID       *uint          `json:"community_id,omitempty"`
	CommunityName     string         `json:"community_name,omitempty"`
	Content           string         `json:"content"`
	ImageURL          string         `json:"image_url,omitempty"`
	OriginalPost      *PostResponse  `json:"original_post,omitempty"`
	QuoteContent      string         `json:"quote_content,omitempty"`
	LikeCount         int            `json:"like_count"`
	RetweetCount      int            `json:"retweet_count"`
	IsLikedByUser     bool           `json:"is_liked_by_user"`
	IsRetweetedByUser bool           `json:"is_retweeted_by_user"`
	CreatedAt         time.Time      `json:"created_at"`
}

type PostListResponse struct {
	Posts []PostResponse `json:"posts"`
	Total int64          `json:"total"`
}