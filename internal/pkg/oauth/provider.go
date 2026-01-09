package oauth

import (
	"context"

	"golang.org/x/oauth2"

	"winner-spider/internal/model"
)

// UserInfo 表示從 OAuth 提供商獲取的用戶資訊
type UserInfo struct {
	ID        string                 // 提供商的用戶 ID
	Email     string                 // 用戶電子郵件（可能為空）
	Name      string                 // 用戶顯示名稱
	AvatarURL string                 // 用戶頭像 URL
	Raw       map[string]interface{} // 原始響應資料
}

// Provider 定義 OAuth 提供商的介面
type Provider interface {
	// Name 返回提供商識別碼
	Name() model.OAuthProvider

	// GetAuthURL 返回帶有 state 參數的授權 URL
	GetAuthURL(state string) string

	// ExchangeCode 用授權碼交換令牌
	ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error)

	// GetUserInfo 使用訪問令牌獲取用戶資訊
	GetUserInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error)
}

// ProviderRegistry 保存所有已註冊的 OAuth 提供商
type ProviderRegistry struct {
	providers map[model.OAuthProvider]Provider
}

// NewProviderRegistry 創建新的提供商註冊表
func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{
		providers: make(map[model.OAuthProvider]Provider),
	}
}

// Register 將提供商添加到註冊表
func (r *ProviderRegistry) Register(p Provider) {
	r.providers[p.Name()] = p
}

// Get 根據名稱返回提供商
func (r *ProviderRegistry) Get(name model.OAuthProvider) (Provider, bool) {
	p, ok := r.providers[name]
	return p, ok
}

// List 返回所有已註冊的提供商名稱
func (r *ProviderRegistry) List() []model.OAuthProvider {
	names := make([]model.OAuthProvider, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}
