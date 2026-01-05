package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"winner-spider/internal/dto"
	"winner-spider/internal/pkg/errors"
)

// Success 發送成功響應
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, dto.Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMessage 發送帶有自定義消息的成功響應
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, dto.Response{
		Code:    0,
		Message: message,
		Data:    data,
	})
}

// Created 發送 201 Created 響應
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, dto.Response{
		Code:    0,
		Message: "created",
		Data:    data,
	})
}

// NoContent 發送 204 No Content 響應
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error 根據 AppError 發送錯誤響應
func Error(c *gin.Context, err *errors.AppError) {
	c.JSON(err.HTTPStatus, dto.Response{
		Code:    err.Code,
		Message: err.Message,
		Data:    nil,
	})
}

// ErrorWithData 發送帶有額外數據的錯誤響應
func ErrorWithData(c *gin.Context, err *errors.AppError, data interface{}) {
	c.JSON(err.HTTPStatus, dto.Response{
		Code:    err.Code,
		Message: err.Message,
		Data:    data,
	})
}

// Page 發送分頁響應
func Page(c *gin.Context, items interface{}, total int64, page, pageSize int) {
	c.JSON(http.StatusOK, dto.Response{
		Code:    0,
		Message: "success",
		Data: dto.PageData{
			Items:    items,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	})
}

// Abort 發送錯誤響應並中止請求
func Abort(c *gin.Context, err *errors.AppError) {
	c.AbortWithStatusJSON(err.HTTPStatus, dto.Response{
		Code:    err.Code,
		Message: err.Message,
		Data:    nil,
	})
}
