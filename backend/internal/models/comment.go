package models

import "time"

type Comment struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	PostID    *uint     `json:"post_id"`
	Post      *Post     `json:"post,omitempty" gorm:"foreignKey:PostID"`
	PollID    *uint     `json:"poll_id"`
	Poll      *Poll     `json:"poll,omitempty" gorm:"foreignKey:PollID"`
	Content   string    `json:"content" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=500"`
}

type CommentResponse struct {
	ID           uint      `json:"id"`
	UserID       uint      `json:"user_id"`
	Username     string    `json:"username"`
	UserAvatar   string    `json:"user_avatar"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	IsOwner      bool      `json:"is_owner"`
}

type CommentListResponse struct {
	Comments []CommentResponse `json:"comments"`
	Total    int64             `json:"total"`
}