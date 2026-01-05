package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	// RequestIDKey 用於在 context 中存儲請求 ID 的鍵
	RequestIDKey = "X-Request-ID"
)

// RequestID 為每個請求生成唯一的請求 ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 檢查請求頭中是否已存在請求 ID
		requestID := c.GetHeader(RequestIDKey)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// 將請求 ID 設置到 context 和響應頭中
		c.Set(RequestIDKey, requestID)
		c.Header(RequestIDKey, requestID)

		c.Next()
	}
}

// GetRequestID 從 context 中獲取請求 ID
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get(RequestIDKey); exists {
		return requestID.(string)
	}
	return ""
}
