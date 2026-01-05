package model

import (
	"time"

	"gorm.io/gorm"
)

// UserStatus represents user account status
type UserStatus uint8

const (
	UserStatusDisabled    UserStatus = 0 // 禁用
	UserStatusActive      UserStatus = 1 // 正常
	UserStatusUnverified  UserStatus = 2 // 待验证
)

// User represents a user in the system
type User struct {
	ID              uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Username        *string        `gorm:"size:50;uniqueIndex" json:"username,omitempty"`
	Email           *string        `gorm:"size:255;uniqueIndex" json:"email,omitempty"`
	EmailVerifiedAt *time.Time     `json:"email_verified_at,omitempty"`
	PasswordHash    *string        `gorm:"size:255" json:"-"`
	DisplayName     *string        `gorm:"size:100" json:"display_name,omitempty"`
	AvatarURL       *string        `gorm:"size:500" json:"avatar_url,omitempty"`
	Status          UserStatus     `gorm:"default:1;index" json:"status"`
	LastLoginAt     *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt       time.Time      `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Associations
	OAuthAccounts []OAuthAccount `gorm:"foreignKey:UserID" json:"oauth_accounts,omitempty"`
}

// TableName specifies the table name for User
func (User) TableName() string {
	return "users"
}

// IsActive checks if user account is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsDisabled checks if user account is disabled
func (u *User) IsDisabled() bool {
	return u.Status == UserStatusDisabled
}

// IsEmailVerified checks if user email is verified
func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}
