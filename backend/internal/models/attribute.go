package models

import (
	"time"
	"gorm.io/gorm"
)

type AttributeCategory struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"unique;not null"`
	Type      string         `json:"type"` // "profession", "age", etc.
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Attributes []Attribute   `json:"attributes,omitempty" gorm:"foreignKey:CategoryID"`
}

type Attribute struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	CategoryID uint           `json:"category_id"`
	Category   AttributeCategory `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Name       string         `json:"name" gorm:"not null"`
	Icon       string         `json:"icon"`
	Color      string         `json:"color"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

type UserAttribute struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"uniqueIndex:idx_user_category"`
	CategoryID  uint           `json:"category_id" gorm:"uniqueIndex:idx_user_category"`
	AttributeID uint           `json:"attribute_id"`
	User        User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Category    AttributeCategory `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Attribute   Attribute      `json:"attribute,omitempty" gorm:"foreignKey:AttributeID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type AttributeCategoryResponse struct {
	ID         uint                    `json:"id"`
	Name       string                  `json:"name"`
	Type       string                  `json:"type"`
	Attributes []AttributeResponse     `json:"attributes"`
}

type AttributeResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type UserAttributeRequest struct {
	CategoryID  uint `json:"category_id" binding:"required"`
	AttributeID uint `json:"attribute_id" binding:"required"`
}

type SetUserAttributesRequest struct {
	Attributes []UserAttributeRequest `json:"attributes" binding:"required"`
}

type UserAttributeResponse struct {
	Category  string `json:"category"`
	Attribute string `json:"attribute"`
	Icon      string `json:"icon"`
	Color     string `json:"color"`
}