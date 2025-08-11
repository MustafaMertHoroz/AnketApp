package models

import (
	"time"
	"gorm.io/gorm"
)

type Community struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"unique;not null"`
	Description string         `json:"description" gorm:"type:text"`
	IsPrivate   bool           `json:"is_private" gorm:"default:false"`
	OwnerID     uint           `json:"owner_id"`
	Owner       User           `json:"owner" gorm:"foreignKey:OwnerID"`
	Members     []CommunityMember `json:"members,omitempty" gorm:"foreignKey:CommunityID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type CommunityMember struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	CommunityID uint           `json:"community_id"`
	UserID      uint           `json:"user_id"`
	Role        string         `json:"role" gorm:"type:varchar(20);default:'member'"` // owner, moderator, member
	JoinedAt    time.Time      `json:"joined_at"`
	Community   Community      `json:"community,omitempty" gorm:"foreignKey:CommunityID"`
	User        User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type CreateCommunityRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=50"`
	Description string `json:"description" binding:"max=500"`
	IsPrivate   bool   `json:"is_private"`
}

type CommunityResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsPrivate   bool      `json:"is_private"`
	OwnerID     uint      `json:"owner_id"`
	OwnerName   string    `json:"owner_name"`
	MemberCount int64     `json:"member_count"`
	IsMember    bool      `json:"is_member"`
	UserRole    string    `json:"user_role,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type JoinCommunityResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}