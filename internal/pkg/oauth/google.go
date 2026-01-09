package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"winner-spider/internal/config"
	"winner-spider/internal/model"
)

const (
	googleUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"
)

// GoogleProvider 實現 Google OAuth 提供商
type GoogleProvider struct {
	config *oauth2.Config
}

// NewGoogleProvider 創建新的 Google OAuth 提供商
func NewGoogleProvider(cfg config.OAuthProviderConfig) *GoogleProvider {
	return &GoogleProvider{
		config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes: []string{
				"openid",
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
	}
}

// Name 返回提供商識別碼
func (p *GoogleProvider) Name() model.OAuthProvider {
	return model.OAuthProviderGoogle
}

// GetAuthURL 返回 Google 授權 URL
func (p *GoogleProvider) GetAuthURL(state string) string {
	return p.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

// ExchangeCode 用授權碼交換令牌
func (p *GoogleProvider) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := p.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("交換授權碼失敗: %w", err)
	}
	return token, nil
}

// GetUserInfo 從 Google 獲取用戶資訊
func (p *GoogleProvider) GetUserInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error) {
	client := p.config.Client(ctx, token)
	resp, err := client.Get(googleUserInfoURL)
	if err != nil {
		return nil, fmt.Errorf("獲取用戶資訊失敗: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("非預期狀態碼 %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("讀取響應內容失敗: %w", err)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析響應失敗: %w", err)
	}

	userInfo := &UserInfo{
		Raw: data,
	}

	// 安全地提取欄位
	if id, ok := data["id"].(string); ok {
		userInfo.ID = id
	}
	if email, ok := data["email"].(string); ok {
		userInfo.Email = email
	}
	if name, ok := data["name"].(string); ok {
		userInfo.Name = name
	}
	if picture, ok := data["picture"].(string); ok {
		userInfo.AvatarURL = picture
	}

	if userInfo.ID == "" {
		return nil, fmt.Errorf("響應中未找到用戶 ID")
	}

	return userInfo, nil
}
