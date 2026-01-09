package errors

import (
	"fmt"
	"net/http"
)

// AppError 表示結構化的應用程序錯誤
type AppError struct {
	Code       int    `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	Err        error  `json:"-"`
}

// Error 實現 error 接口
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap 返回底層錯誤
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithError 包裝底層錯誤
func (e *AppError) WithError(err error) *AppError {
	return &AppError{
		Code:       e.Code,
		Message:    e.Message,
		HTTPStatus: e.HTTPStatus,
		Err:        err,
	}
}

// WithMessage 創建帶有自定義消息的新錯誤
func (e *AppError) WithMessage(msg string) *AppError {
	return &AppError{
		Code:       e.Code,
		Message:    msg,
		HTTPStatus: e.HTTPStatus,
		Err:        e.Err,
	}
}

// NewAppError 創建新的 AppError
func NewAppError(code int, message string, httpStatus int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
	}
}

// 預定義通用錯誤 (1xxx)
var (
	ErrBadRequest       = NewAppError(1001, "bad request", http.StatusBadRequest)
	ErrUnauthorized     = NewAppError(1002, "unauthorized", http.StatusUnauthorized)
	ErrForbidden        = NewAppError(1003, "forbidden", http.StatusForbidden)
	ErrNotFound         = NewAppError(1004, "not found", http.StatusNotFound)
	ErrMethodNotAllowed = NewAppError(1005, "method not allowed", http.StatusMethodNotAllowed)
	ErrConflict         = NewAppError(1006, "conflict", http.StatusConflict)
	ErrTooManyRequests  = NewAppError(1007, "too many requests", http.StatusTooManyRequests)
	ErrInternalServer   = NewAppError(1008, "internal server error", http.StatusInternalServerError)
	ErrValidation       = NewAppError(1009, "validation error", http.StatusBadRequest)
)

// 預定義用戶錯誤 (2xxx)
var (
	ErrUserNotFound      = NewAppError(2001, "user not found", http.StatusNotFound)
	ErrUserAlreadyExists = NewAppError(2002, "user already exists", http.StatusConflict)
	ErrInvalidPassword   = NewAppError(2003, "invalid password", http.StatusBadRequest)
	ErrEmailNotVerified  = NewAppError(2004, "email not verified", http.StatusForbidden)
	ErrUserDisabled      = NewAppError(2005, "user is disabled", http.StatusForbidden)
)

// 預定義認證錯誤 (3xxx)
var (
	ErrTokenExpired   = NewAppError(3001, "token expired", http.StatusUnauthorized)
	ErrTokenInvalid   = NewAppError(3002, "token invalid", http.StatusUnauthorized)
	ErrTokenMissing   = NewAppError(3003, "token missing", http.StatusUnauthorized)
	ErrRefreshExpired = NewAppError(3004, "refresh token expired", http.StatusUnauthorized)
)

// 預定義數據庫錯誤 (4xxx)
var (
	ErrDBConnection = NewAppError(4001, "database connection error", http.StatusInternalServerError)
	ErrDBQuery      = NewAppError(4002, "database query error", http.StatusInternalServerError)
	ErrDBNotFound   = NewAppError(4003, "record not found", http.StatusNotFound)
	ErrDBDuplicate  = NewAppError(4004, "duplicate entry", http.StatusConflict)
)

// 預定義 OAuth 錯誤 (5xxx)
var (
	ErrOAuthProviderNotSupported = NewAppError(5001, "OAuth provider not supported", http.StatusBadRequest)
	ErrOAuthStateMismatch        = NewAppError(5002, "OAuth state mismatch", http.StatusBadRequest)
	ErrOAuthStateExpired         = NewAppError(5003, "OAuth state expired", http.StatusBadRequest)
	ErrOAuthCodeExchange         = NewAppError(5004, "failed to exchange OAuth code", http.StatusBadGateway)
	ErrOAuthUserInfo             = NewAppError(5005, "failed to get user info from OAuth provider", http.StatusBadGateway)
	ErrOAuthAccountAlreadyLinked = NewAppError(5006, "OAuth account already linked to another user", http.StatusConflict)
	ErrOAuthAccountNotFound      = NewAppError(5007, "OAuth account not found", http.StatusNotFound)
	ErrOAuthProviderDisabled     = NewAppError(5008, "OAuth provider is disabled", http.StatusServiceUnavailable)
)

// Is 檢查目標錯誤是否為具有相同代碼的 AppError
func Is(err error, target *AppError) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Code == target.Code
	}
	return false
}
