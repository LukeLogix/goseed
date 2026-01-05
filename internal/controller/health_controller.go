package controller

import (
	"github.com/gin-gonic/gin"

	"winner-spider/internal/pkg/response"
	"winner-spider/internal/service"
)

// HealthController 處理健康檢查端點
type HealthController struct {
	healthService *service.HealthService
}

// NewHealthController 創建新的 HealthController
func NewHealthController(healthService *service.HealthService) *HealthController {
	return &HealthController{
		healthService: healthService,
	}
}

// Check 處理 GET /api/v1/health
func (c *HealthController) Check(ctx *gin.Context) {
	result := c.healthService.Check()
	response.Success(ctx, result)
}
