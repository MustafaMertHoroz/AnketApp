package models

import (
	"time"
	"gorm.io/gorm"
)

type Like struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"uniqueIndex:idx_user_post"`
	PostID    uint           `json:"post_id" gorm:"uniqueIndex:idx_user_post"`
	User      User           `json:"user" gorm:"foreignKey:UserID"`
	Post      Post           `json:"post" gorm:"foreignKey:PostID"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type LikeRequest struct {
	PostID uint `json:"post_id" binding:"required"`
}

type RetweetRequest struct {
	PostID       uint   `json:"post_id" binding:"required"`
	QuoteContent string `json:"quote_content"`
}