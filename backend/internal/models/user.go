package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Username   string         `json:"username" gorm:"unique;not null"`
	BirthDate  time.Time      `json:"birth_date" gorm:"type:date"`
	Gender     string         `json:"gender" gorm:"type:varchar(10)"`
	Bio        string         `json:"bio" gorm:"type:text"`
	AvatarURL  string         `json:"avatar_url" gorm:"type:varchar(500)"`
	ProfilePrivacy string      `json:"profile_privacy" gorm:"type:varchar(20);default:'public'"`
	HasSetAttributes bool      `json:"has_set_attributes" gorm:"default:false"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
	Posts      []Post         `json:"posts,omitempty" gorm:"foreignKey:UserID"`
	Polls      []Poll         `json:"polls,omitempty" gorm:"foreignKey:UserID"`
	Likes      []Like         `json:"likes,omitempty" gorm:"foreignKey:UserID"`
	Attributes []UserAttribute `json:"attributes,omitempty" gorm:"foreignKey:UserID"`
	Followers  []Follow       `json:"followers,omitempty" gorm:"foreignKey:FollowingID"`
	Following  []Follow       `json:"following,omitempty" gorm:"foreignKey:FollowerID"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
}

type LoginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	User    *User  `json:"user,omitempty"`
	HasSetAttributes bool `json:"has_set_attributes"`
}

type RegisterRequest struct {
	Username  string    `json:"username" binding:"required"`
	BirthDate time.Time `json:"birth_date" binding:"required"`
	Gender    string    `json:"gender" binding:"required,oneof=male female other"`
}

type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	User    *User  `json:"user,omitempty"`
}

type UpdateProfileRequest struct {
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}

type UserProfileResponse struct {
	ID             uint      `json:"id"`
	Username       string    `json:"username"`
	Bio            string    `json:"bio"`
	AvatarURL      string    `json:"avatar_url"`
	Gender         string    `json:"gender"`
	Age            int       `json:"age"`
	BirthDate      time.Time `json:"birth_date"`
	PostCount      int64     `json:"post_count"`
	PollCount      int64     `json:"poll_count"`
	FollowerCount  int64     `json:"follower_count"`
	FollowingCount int64     `json:"following_count"`
	IsFollowing    bool      `json:"is_following"`
	ProfilePrivacy string    `json:"profile_privacy"`
	CreatedAt      time.Time `json:"created_at"`
}

// CalculateAge calculates user's age from birth date
func (u *User) CalculateAge() int {
	now := time.Now()
	years := now.Year() - u.BirthDate.Year()
	if now.Month() < u.BirthDate.Month() || (now.Month() == u.BirthDate.Month() && now.Day() < u.BirthDate.Day()) {
		years--
	}
	return years
}

type Follow struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	FollowerID  uint           `json:"follower_id"`
	FollowingID uint           `json:"following_id"`
	Follower    User           `json:"follower,omitempty" gorm:"foreignKey:FollowerID"`
	Following   User           `json:"following,omitempty" gorm:"foreignKey:FollowingID"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type UpdateSettingsRequest struct {
	ProfilePrivacy string `json:"profile_privacy" binding:"omitempty,oneof=public followers private"`
}

type FollowResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	IsFollowing bool `json:"is_following"`
}