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
	AuthController   *controller.AuthController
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

		// 認證路由
		setupAuthRoutes(v1, p.AuthController)
	}

	// 根路徑健康檢查（供負載均衡器使用）
	p.Engine.GET("/health", p.HealthController.Check)
}

// setupAuthRoutes 配置認證相關路由
func setupAuthRoutes(rg *gin.RouterGroup, c *controller.AuthController) {
	auth := rg.Group("/auth")
	{
		// 公開路由
		auth.POST("/register", c.Register)
		auth.POST("/login", c.Login)
		auth.POST("/refresh", c.RefreshToken)

		// 需要認證的路由
		auth.GET("/me", middleware.Auth(), c.Me)
		auth.POST("/logout", middleware.Auth(), c.Logout)
	}
}
