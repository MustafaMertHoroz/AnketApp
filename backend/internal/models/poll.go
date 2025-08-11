package models

import (
	"time"
	"gorm.io/gorm"
)

type Poll struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id"`
	User        User           `json:"user" gorm:"foreignKey:UserID"`
	CommunityID *uint          `json:"community_id"`
	Community   *Community     `json:"community,omitempty" gorm:"foreignKey:CommunityID"`
	Question    string         `json:"question" gorm:"type:text;not null"`
	ImageURL    string         `json:"image_url" gorm:"type:varchar(500)"`
	IsPrivate   bool           `json:"is_private" gorm:"default:false"`
	ShareLink   *string        `json:"share_link" gorm:"type:varchar(100);uniqueIndex"`
	Options     []PollOption   `json:"options" gorm:"foreignKey:PollID;constraint:OnDelete:CASCADE"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type PollOption struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	PollID    uint           `json:"poll_id"`
	Poll      Poll           `json:"-" gorm:"foreignKey:PollID"`
	Text      string         `json:"text" gorm:"not null"`
	VoteCount int            `json:"vote_count" gorm:"default:0"`
	Votes     []Vote         `json:"-" gorm:"foreignKey:OptionID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Vote struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id"`
	User      User           `json:"-" gorm:"foreignKey:UserID"`
	PollID    uint           `json:"poll_id"`
	Poll      Poll           `json:"-" gorm:"foreignKey:PollID"`
	OptionID  uint           `json:"option_id"`
	Option    PollOption     `json:"-" gorm:"foreignKey:OptionID"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type CreatePollRequest struct {
	Question    string   `json:"question" binding:"required,min=1,max=280"`
	Options     []string `json:"options" binding:"required,min=2,max=6,dive,required,min=1,max=100"`
	ImageURL    string   `json:"image_url"`
	IsPrivate   bool     `json:"is_private"`
	CommunityID *uint    `json:"community_id"`
}

type VoteRequest struct {
	OptionID uint `json:"option_id" binding:"required"`
}

type PollResponse struct {
	ID         uint                 `json:"id"`
	UserID     uint                 `json:"user_id"`
	Username   string               `json:"username"`
	UserAvatar string               `json:"user_avatar,omitempty"`
	Question   string               `json:"question"`
	ImageURL   string               `json:"image_url,omitempty"`
	IsPrivate  bool                 `json:"is_private"`
	ShareLink  string               `json:"share_link,omitempty"`
	Options    []PollOptionResponse `json:"options"`
	UserVoted  bool                 `json:"user_voted"`
	UserVoteID uint                 `json:"user_vote_id,omitempty"`
	CreatedAt  time.Time            `json:"created_at"`
}

type PollOptionResponse struct {
	ID         uint   `json:"id"`
	Text       string `json:"text"`
	VoteCount  int    `json:"vote_count"`
	Percentage float64 `json:"percentage"`
	UserVoted  bool   `json:"user_voted"`
}

type PollListResponse struct {
	Polls []PollResponse `json:"polls"`
	Total int64          `json:"total"`
}

type PollDemographicFilter struct {
	Gender  string `json:"gender,omitempty"`
	AgeMin  int    `json:"age_min,omitempty"`
	AgeMax  int    `json:"age_max,omitempty"`
}

type PollOptionDemographicResponse struct {
	ID                uint    `json:"id"`
	Text              string  `json:"text"`
	VoteCount         int     `json:"vote_count"`
	FilteredVoteCount int     `json:"filtered_vote_count"`
	Percentage        float64 `json:"percentage"`
	UserVoted         bool    `json:"user_voted"`
}