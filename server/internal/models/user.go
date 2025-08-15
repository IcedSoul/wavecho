package models

import (
	"time"
)

type User struct {
	BaseModel
	Username      string     `json:"username" gorm:"type:varchar(50);uniqueIndex;not null"`
	Email         string     `json:"email" gorm:"type:varchar(100);uniqueIndex;not null"`
	PasswordHash  string     `json:"-" gorm:"type:varchar(255);not null"`
	FirstName     string     `json:"first_name" gorm:"type:varchar(50)"`
	LastName      string     `json:"last_name" gorm:"type:varchar(50)"`
	AvatarURL     string     `json:"avatar_url" gorm:"type:text"`
	IsActive      bool       `json:"is_active" gorm:"default:true"`
	EmailVerified bool       `json:"email_verified" gorm:"default:false"`
	LastLoginAt   *time.Time `json:"last_login_at"`
}

type Session struct {
	BaseModel
	UserID    string    `json:"user_id" gorm:"type:char(36);not null;index"`
	TokenHash string    `json:"-" gorm:"type:varchar(255);not null"`
	ExpiresAt time.Time `json:"expires_at" gorm:"index"`
	User      User      `json:"user" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}