package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	"winner-spider/internal/controller"
	"winner-spider/internal/middleware"
)

// Params 路由設置的依賴參數
type Params struct {
	fx.In

	Engine           *gin.Engine
	HealthController *controller.HealthController
	// 未來新增 Controller 只需在此添加
	// UserController *controller.UserController
}

// Setup 配置所有路由和中間件
func Setup(p Params) {
	// 全局中間件
	p.Engine.Use(middleware.RequestID())
	p.Engine.Use(middleware.Logger())
	p.Engine.Use(middleware.Recovery())
	p.Engine.Use(middleware.CORS())

	// API v1 路由
	v1 := p.Engine.Group("/api/v1")
	{
		// 健康檢查
		v1.GET("/health", p.HealthController.Check)

		// 未來新增路由
		// setupUserRoutes(v1, p.UserController)
	}

	// 根路徑健康檢查（供負載均衡器使用）
	p.Engine.GET("/health", p.HealthController.Check)
}
