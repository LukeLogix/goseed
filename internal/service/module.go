package service

import (
	"go.uber.org/fx"
	"go.uber.org/zap"

	"winner-spider/internal/middleware"
	"winner-spider/internal/pkg/token"
)

// NewTokenBlacklist creates a new token blacklist
func NewTokenBlacklist(logger *zap.Logger) *token.Blacklist {
	return token.NewBlacklist(logger)
}

// RegisterBlacklistChecker registers the blacklist checker with the auth middleware
func RegisterBlacklistChecker(blacklist *token.Blacklist) {
	middleware.SetBlacklistChecker(blacklist)
}

// Module 提供所有 service 依賴
var Module = fx.Module("service",
	fx.Provide(NewHealthService),
	fx.Provide(NewTokenBlacklist),
	fx.Provide(NewAuthService),
	fx.Provide(NewOAuthService),
	fx.Invoke(RegisterBlacklistChecker),
)
