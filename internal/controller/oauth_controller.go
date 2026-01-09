package controller

import (
	"fmt"
	"net/url"

	"github.com/gin-gonic/gin"

	"winner-spider/internal/config"
	"winner-spider/internal/dto"
	"winner-spider/internal/middleware"
	"winner-spider/internal/model"
	"winner-spider/internal/pkg/errors"
	"winner-spider/internal/pkg/response"
	"winner-spider/internal/pkg/validator"
	"winner-spider/internal/service"
)

// OAuthController handles OAuth endpoints
type OAuthController struct {
	oauthService *service.OAuthService
}

// NewOAuthController creates a new OAuthController
func NewOAuthController(oauthService *service.OAuthService) *OAuthController {
	return &OAuthController{
		oauthService: oauthService,
	}
}

// Authorize redirects to OAuth provider authorization page
// GET /api/v1/oauth/:provider/authorize
func (c *OAuthController) Authorize(ctx *gin.Context) {
	provider := model.OAuthProvider(ctx.Param("provider"))

	authURL, err := c.oauthService.GetAuthURL(ctx.Request.Context(), provider)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	ctx.Redirect(302, authURL)
}

// Callback handles OAuth provider callback
// GET /api/v1/oauth/:provider/callback
func (c *OAuthController) Callback(ctx *gin.Context) {
	provider := model.OAuthProvider(ctx.Param("provider"))
	cfg := config.GetConfig()

	var req dto.OAuthCallbackRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		c.redirectWithError(ctx, cfg.OAuth.FrontendCallbackURL, "invalid_request", "Invalid callback parameters")
		return
	}

	result, err := c.oauthService.HandleCallback(ctx.Request.Context(), provider, req.Code, req.State)
	if err != nil {
		errMsg := "OAuth login failed"
		errCode := "oauth_error"
		if appErr, ok := err.(*errors.AppError); ok {
			errMsg = appErr.Message
			errCode = fmt.Sprintf("error_%d", appErr.Code)
		}
		c.redirectWithError(ctx, cfg.OAuth.FrontendCallbackURL, errCode, errMsg)
		return
	}

	// Redirect to frontend with tokens in URL fragment
	c.redirectWithTokens(ctx, cfg.OAuth.FrontendCallbackURL, result)
}

// Link links an OAuth account to the current user
// POST /api/v1/oauth/:provider/link
func (c *OAuthController) Link(ctx *gin.Context) {
	provider := model.OAuthProvider(ctx.Param("provider"))

	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		response.Error(ctx, errors.ErrUnauthorized)
		return
	}

	var req dto.OAuthLinkRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, validator.ToAppError(err))
		return
	}

	err := c.oauthService.LinkAccount(ctx.Request.Context(), userID, provider, req.Code, req.State)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.SuccessWithMessage(ctx, "OAuth account linked successfully", nil)
}

// Unlink removes an OAuth account from the current user
// DELETE /api/v1/oauth/:provider/unlink
func (c *OAuthController) Unlink(ctx *gin.Context) {
	provider := model.OAuthProvider(ctx.Param("provider"))

	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		response.Error(ctx, errors.ErrUnauthorized)
		return
	}

	err := c.oauthService.UnlinkAccount(ctx.Request.Context(), userID, provider)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(ctx, appErr)
		} else {
			response.Error(ctx, errors.ErrInternalServer.WithError(err))
		}
		return
	}

	response.SuccessWithMessage(ctx, "OAuth account unlinked successfully", nil)
}

// ListAccounts returns all OAuth accounts linked to the current user
// GET /api/v1/oauth/accounts
func (c *OAuthController) ListAccounts(ctx *gin.Context) {
	userID, ok := middleware.GetUserID(ctx)
	if !ok {
		response.Error(ctx, errors.ErrUnauthorized)
		return
	}

	result, err := c.oauthService.GetLinkedAccounts(ctx.Request.Context(), userID)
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

// redirectWithTokens redirects to frontend with tokens in URL fragment
func (c *OAuthController) redirectWithTokens(ctx *gin.Context, baseURL string, result *dto.OAuthLoginResponse) {
	fragment := url.Values{}
	fragment.Set("access_token", result.AccessToken)
	fragment.Set("refresh_token", result.RefreshToken)
	fragment.Set("expires_in", fmt.Sprintf("%d", result.ExpiresIn))
	fragment.Set("token_type", result.TokenType)
	if result.IsNewUser {
		fragment.Set("is_new_user", "true")
	}

	redirectURL := fmt.Sprintf("%s#%s", baseURL, fragment.Encode())
	ctx.Redirect(302, redirectURL)
}

// redirectWithError redirects to frontend with error in URL fragment
func (c *OAuthController) redirectWithError(ctx *gin.Context, baseURL, errorCode, errorDescription string) {
	fragment := url.Values{}
	fragment.Set("error", errorCode)
	fragment.Set("error_description", errorDescription)

	redirectURL := fmt.Sprintf("%s#%s", baseURL, fragment.Encode())
	ctx.Redirect(302, redirectURL)
}
