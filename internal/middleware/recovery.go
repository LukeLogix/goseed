package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"winner-spider/internal/dto"
	"winner-spider/internal/pkg/errors"
	"winner-spider/internal/pkg/logger"
)

// Recovery 返回用於從 panic 中恢復的 gin 中間件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 獲取請求 ID 用於追蹤
				requestID := GetRequestID(c)

				// 記錄 panic 和堆棧信息
				logger.Error("panic recovered",
					zap.String("requestId", requestID),
					zap.Any("error", err),
					zap.String("stack", string(debug.Stack())),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)

				// 返回內部服務器錯誤
				c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Response{
					Code:    errors.ErrInternalServer.Code,
					Message: errors.ErrInternalServer.Message,
					Data:    nil,
				})
			}
		}()

		c.Next()
	}
}
