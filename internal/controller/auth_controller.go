package controller

import (
	"strings"

	"github.com/gin-gonic/gin"

	"winner-spider/internal/dto"
	"winner-spider/internal/middleware"
	"winner-spider/internal/pkg/errors"
	"winner-spider/internal/pkg/response"
	"winner-spider/internal/pkg/validator"
	"winner-spider/internal/service"
)

// AuthController handles authentication endpoints
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController creates a new AuthController
func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// Register handles user registration
// POST /api/v1/auth/register
func (c *AuthController) Register(ctx *gin.Context) {
	var req dto.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, validator.ToAppError(err))
		return
	}

	result, err := c.authService.Register(ctx.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.Created(ctx, result)
}

// Login handles user login
// POST /api/v1/auth/login
func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, validator.ToAppError(err))
		return
	}

	result, err := c.authService.Login(ctx.Request.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.Success(ctx, result)
}

// RefreshToken handles token refresh
// POST /api/v1/auth/refresh
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, validator.ToAppError(err))
		return
	}

	result, err := c.authService.RefreshToken(ctx.Request.Context(), req.RefreshToken)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.Success(ctx, result)
}

// Me returns the current authenticated user
// GET /api/v1/auth/me
func (c *AuthController) Me(ctx *gin.Context) {
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		response.Error(ctx, errors.ErrUnauthorized)
		return
	}

	result, err := c.authService.GetCurrentUser(ctx.Request.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.Success(ctx, result)
}

// Logout invalidates the current access token
// POST /api/v1/auth/logout
func (c *AuthController) Logout(ctx *gin.Context) {
	// Extract token from Authorization header
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		response.Error(ctx, errors.ErrTokenMissing)
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")

	err := c.authService.Logout(ctx.Request.Context(), token)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.SuccessWithMessage(ctx, "logged out successfully", nil)
}
