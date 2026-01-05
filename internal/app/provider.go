package app

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"winner-spider/internal/config"
	"winner-spider/internal/pkg/logger"
	"winner-spider/internal/pkg/validator"
)

// provideConfig 加載並提供配置
// etcdAddr: 從 fx 注入的 ETCD 地址
func provideConfig(etcdAddr string) (*config.Config, error) {
	if err := config.InitConfig(etcdAddr); err != nil {
		return nil, err
	}
	return config.GetConfig(), nil
}

// provideLogger 創建並提供日誌器
func provideLogger(cfg *config.Config) *zap.Logger {
	return logger.Init(cfg.App.Env, cfg.App.Debug)
}

// provideGinEngine 創建 gin 引擎
func provideGinEngine(cfg *config.Config) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize custom validators
	validator.Init()

	return gin.New()
}
