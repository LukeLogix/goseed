package app

import (
	"go.uber.org/fx"

	"winner-spider/internal/controller"
	"winner-spider/internal/database"
	"winner-spider/internal/pkg/oauth"
	"winner-spider/internal/repository"
	"winner-spider/internal/service"
)

// New 創建新的 fx 應用程序
// etcdAddr: ETCD 地址 (例如 "127.0.0.1:2379")，為空則使用本地默認配置
func New(etcdAddr string) *fx.App {
	return fx.New(
		// 基礎設施層
		fx.Provide(
			func() string { return etcdAddr }, // 注入 ETCD 地址
			provideConfig,
			provideLogger,
		),

		// HTTP 層
		fx.Provide(
			provideGinEngine,
			provideHTTPServer,
		),

		// 數據層
		database.Module,
		repository.Module,

		// 業務模組
		oauth.Module,
		controller.Module,
		service.Module,

		// 啟動服務
		fx.Invoke(registerRoutes),
		fx.Invoke(runHTTPServer),
	)
}
