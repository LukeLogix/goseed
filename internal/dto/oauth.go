package dto

import "time"

// OAuthCallbackRequest represents the OAuth callback parameters
type OAuthCallbackRequest struct {
	Code  string `form:"code" binding:"required"`
	State string `form:"state" binding:"required"`
}

// OAuthLinkRequest represents a request to link OAuth to existing account
type OAuthLinkRequest struct {
	Code  string `json:"code" binding:"required"`
	State string `json:"state" binding:"required"`
}

// OAuthLoginResponse represents the response after OAuth login
type OAuthLoginResponse struct {
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"refresh_token,omitempty"`
	ExpiresIn    int           `json:"expires_in"`
	TokenType    string        `json:"token_type"`
	User         *UserResponse `json:"user"`
	IsNewUser    bool          `json:"is_new_user"`
}

// OAuthAccountResponse represents a linked OAuth account in API responses
type OAuthAccountResponse struct {
	Provider       string     `json:"provider"`
	ProviderEmail  *string    `json:"provider_email,omitempty"`
	ProviderName   *string    `json:"provider_name,omitempty"`
	ProviderAvatar *string    `json:"provider_avatar,omitempty"`
	LinkedAt       time.Time  `json:"linked_at"`
}

// OAuthAccountsResponse represents a list of linked OAuth accounts
type OAuthAccountsResponse struct {
	Accounts []*OAuthAccountResponse `json:"accounts"`
}
