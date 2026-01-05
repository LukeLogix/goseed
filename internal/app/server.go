package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"winner-spider/internal/config"
	"winner-spider/internal/pkg/logger"
	"winner-spider/internal/router"
)

// HTTPServerParams 是 HTTP Server 的依賴參數
type HTTPServerParams struct {
	fx.In

	Engine *gin.Engine
	Config *config.Config
	Logger *zap.Logger
}

// HTTPServerResult 是 HTTP Server 的輸出結果
type HTTPServerResult struct {
	fx.Out

	Server *http.Server
}

// provideHTTPServer 創建 HTTP Server
func provideHTTPServer(p HTTPServerParams) HTTPServerResult {
	cfg := p.Config.HTTP
	addr := fmt.Sprintf(":%d", cfg.Port)

	server := &http.Server{
		Addr:         addr,
		Handler:      p.Engine,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.IdleTimeout) * time.Second,
	}

	return HTTPServerResult{Server: server}
}

// registerRoutes 設置所有路由（使用 fx.In 參數對象）
func registerRoutes(p router.Params) {
	router.Setup(p)
}

// runHTTPServer 啟動 HTTP 服務器並管理生命週期
func runHTTPServer(
	lc fx.Lifecycle,
	server *http.Server,
	cfg *config.Config,
	log *zap.Logger,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("正在啟動 HTTP 服務器",
				zap.String("addr", server.Addr),
				zap.String("env", cfg.App.Env),
			)

			go func() {
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Fatal("HTTP 服務器啟動失敗", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("正在關閉 HTTP 服務器")

			// 優雅關閉，帶超時
			shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			if err := server.Shutdown(shutdownCtx); err != nil {
				log.Error("HTTP 服務器關閉錯誤", zap.Error(err))
				return err
			}

			log.Info("HTTP 服務器已優雅關閉")

			// 退出前同步日誌
			_ = logger.Sync()

			return nil
		},
	})
}
