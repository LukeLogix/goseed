package oauth

import (
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"winner-spider/internal/config"
)

// Module 為 fx 提供 OAuth 相關依賴
var Module = fx.Module("oauth",
	fx.Provide(NewStateManager),
	fx.Provide(NewProviderRegistryFromConfig),
)

// NewProviderRegistryFromConfig 根據應用配置創建提供商註冊表
func NewProviderRegistryFromConfig(redisClient *redis.Client, logger *zap.Logger) *ProviderRegistry {
	cfg := config.GetConfig()
	registry := NewProviderRegistry()

	// 如果啟用則註冊 Google 提供商
	if cfg.OAuth.Google.Enabled && cfg.OAuth.Google.ClientID != "" {
		provider := NewGoogleProvider(cfg.OAuth.Google)
		registry.Register(provider)
		logger.Info("已註冊 OAuth 提供商", zap.String("provider", "google"))
	}

	// 如果啟用則註冊 Line 提供商
	if cfg.OAuth.Line.Enabled && cfg.OAuth.Line.ClientID != "" {
		provider := NewLineProvider(cfg.OAuth.Line)
		registry.Register(provider)
		logger.Info("已註冊 OAuth 提供商", zap.String("provider", "line"))
	}

	return registry
}
