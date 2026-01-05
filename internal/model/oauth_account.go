package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// OAuthProvider represents supported OAuth providers
type OAuthProvider string

const (
	OAuthProviderGoogle   OAuthProvider = "google"
	OAuthProviderFacebook OAuthProvider = "facebook"
	OAuthProviderX        OAuthProvider = "x"
	OAuthProviderApple    OAuthProvider = "apple"
	OAuthProviderGitHub   OAuthProvider = "github"
	OAuthProviderLine     OAuthProvider = "line"
	OAuthProviderWeChat   OAuthProvider = "wechat"
)

// ProviderData represents JSON data from OAuth provider
type ProviderData map[string]interface{}

// Value implements driver.Valuer for database storage
func (p ProviderData) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil
	}
	return json.Marshal(p)
}

// Scan implements sql.Scanner for database retrieval
func (p *ProviderData) Scan(value interface{}) error {
	if value == nil {
		*p = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, p)
}

// OAuthAccount represents a third-party OAuth account linked to a user
type OAuthAccount struct {
	ID             uint64        `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint64        `gorm:"not null;index" json:"user_id"`
	Provider       OAuthProvider `gorm:"size:20;not null;index" json:"provider"`
	ProviderUserID string        `gorm:"size:255;not null" json:"provider_user_id"`
	AccessToken    *string       `gorm:"type:text" json:"-"`
	RefreshToken   *string       `gorm:"type:text" json:"-"`
	TokenExpiresAt *time.Time    `gorm:"index" json:"token_expires_at,omitempty"`
	ProviderEmail  *string       `gorm:"size:255" json:"provider_email,omitempty"`
	ProviderName   *string       `gorm:"size:255" json:"provider_name,omitempty"`
	ProviderAvatar *string       `gorm:"size:500" json:"provider_avatar,omitempty"`
	ProviderDataRaw ProviderData `gorm:"column:provider_data;type:json" json:"provider_data,omitempty"`
	CreatedAt      time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time     `gorm:"autoUpdateTime" json:"updated_at"`

	// Associations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName specifies the table name for OAuthAccount
func (OAuthAccount) TableName() string {
	return "oauth_accounts"
}

// IsTokenExpired checks if the access token is expired
func (o *OAuthAccount) IsTokenExpired() bool {
	if o.TokenExpiresAt == nil {
		return false
	}
	return time.Now().After(*o.TokenExpiresAt)
}

// HasRefreshToken checks if a refresh token is available
func (o *OAuthAccount) HasRefreshToken() bool {
	return o.RefreshToken != nil && *o.RefreshToken != ""
}
