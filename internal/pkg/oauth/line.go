package oauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/oauth2"

	"winner-spider/internal/config"
	"winner-spider/internal/model"
)

const (
	lineAuthURL     = "https://access.line.me/oauth2/v2.1/authorize"
	lineTokenURL    = "https://api.line.me/oauth2/v2.1/token"
	lineUserInfoURL = "https://api.line.me/v2/profile"
)

// LineProvider 實現 Line OAuth 提供商
type LineProvider struct {
	config *oauth2.Config
}

// NewLineProvider 創建新的 Line OAuth 提供商
func NewLineProvider(cfg config.OAuthProviderConfig) *LineProvider {
	return &LineProvider{
		config: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes: []string{
				"profile",
				"openid",
				"email", // 需要 LINE 審核才能在正式環境使用
			},
			Endpoint: oauth2.Endpoint{
				AuthURL:  lineAuthURL,
				TokenURL: lineTokenURL,
			},
		},
	}
}

// Name 返回提供商識別碼
func (p *LineProvider) Name() model.OAuthProvider {
	return model.OAuthProviderLine
}

// GetAuthURL 返回 Line 授權 URL
func (p *LineProvider) GetAuthURL(state string) string {
	return p.config.AuthCodeURL(state)
}

// ExchangeCode 用授權碼交換令牌
func (p *LineProvider) ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := p.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("交換授權碼失敗: %w", err)
	}
	return token, nil
}

// GetUserInfo 從 Line 獲取用戶資訊
func (p *LineProvider) GetUserInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error) {
	// 創建帶有 Authorization 標頭的請求
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, lineUserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("創建請求失敗: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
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
	// Line 使用 "userId" 而不是 "id"
	if id, ok := data["userId"].(string); ok {
		userInfo.ID = id
	}
	if name, ok := data["displayName"].(string); ok {
		userInfo.Name = name
	}
	if picture, ok := data["pictureUrl"].(string); ok {
		userInfo.AvatarURL = picture
	}

	// 如果可用，從 ID Token 提取 Email
	if idToken := token.Extra("id_token"); idToken != nil {
		if email := extractEmailFromIDToken(idToken.(string)); email != "" {
			userInfo.Email = email
		}
	}

	if userInfo.ID == "" {
		return nil, fmt.Errorf("響應中未找到用戶 ID")
	}

	return userInfo, nil
}

// extractEmailFromIDToken 解碼 ID Token JWT 並提取 email 聲明
func extractEmailFromIDToken(idToken string) string {
	// JWT 格式: header.payload.signature
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return ""
	}

	// 解碼 payload（第二部分）
	payload := parts[1]
	// 如需要則添加填充
	switch len(payload) % 4 {
	case 2:
		payload += "=="
	case 3:
		payload += "="
	}

	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return ""
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return ""
	}

	if email, ok := claims["email"].(string); ok {
		return email
	}

	return ""
}
