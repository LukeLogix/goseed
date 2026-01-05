package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"winner-spider/internal/pkg/errors"
	"winner-spider/internal/pkg/jwt"
	"winner-spider/internal/pkg/response"
)

const (
	// AuthorizationHeader is the header key for authorization
	AuthorizationHeader = "Authorization"
	// BearerPrefix is the prefix for bearer tokens
	BearerPrefix = "Bearer "
	// UserIDKey is the context key for user ID
	UserIDKey = "userId"
	// UserClaimsKey is the context key for JWT claims
	UserClaimsKey = "userClaims"
	// TokenKey is the context key for the raw token
	TokenKey = "token"
)

// TokenBlacklistChecker is an interface for checking if a token is blacklisted
type TokenBlacklistChecker interface {
	IsBlacklisted(ctx context.Context, token string) bool
}

// Global blacklist checker (set during app initialization)
var blacklistChecker TokenBlacklistChecker

// SetBlacklistChecker sets the global blacklist checker
func SetBlacklistChecker(checker TokenBlacklistChecker) {
	blacklistChecker = checker
}

// Auth returns a middleware that validates JWT tokens
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, extractErr := extractToken(c)
		if extractErr != nil {
			response.Abort(c, extractErr)
			return
		}

		// Check blacklist if checker is configured
		if blacklistChecker != nil && blacklistChecker.IsBlacklisted(c.Request.Context(), token) {
			response.Abort(c, errors.ErrTokenInvalid.WithMessage("token has been revoked"))
			return
		}

		claims, validateErr := jwt.ValidateAccessToken(token)
		if validateErr != nil {
			if appErr, ok := validateErr.(*errors.AppError); ok {
				response.Abort(c, appErr)
			} else {
				response.Abort(c, errors.ErrTokenInvalid.WithError(validateErr))
			}
			return
		}

		// Store user info in context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserClaimsKey, claims)
		c.Set(TokenKey, token)

		c.Next()
	}
}

// OptionalAuth returns a middleware that validates JWT tokens if present
// but doesn't require authentication
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, extractErr := extractToken(c)
		if extractErr != nil {
			// No token or invalid format, continue without authentication
			c.Next()
			return
		}

		claims, validateErr := jwt.ValidateAccessToken(token)
		if validateErr != nil {
			// Invalid token, continue without authentication
			c.Next()
			return
		}

		// Store user info in context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserClaimsKey, claims)

		c.Next()
	}
}

// extractToken extracts the JWT token from the Authorization header
func extractToken(c *gin.Context) (string, *errors.AppError) {
	authHeader := c.GetHeader(AuthorizationHeader)
	if authHeader == "" {
		return "", errors.ErrTokenMissing
	}

	if !strings.HasPrefix(authHeader, BearerPrefix) {
		return "", errors.ErrTokenInvalid.WithMessage("invalid authorization header format")
	}

	token := strings.TrimPrefix(authHeader, BearerPrefix)
	if token == "" {
		return "", errors.ErrTokenMissing
	}

	return token, nil
}

// GetUserID retrieves the user ID from the context
func GetUserID(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get(UserIDKey)
	if !exists {
		return 0, false
	}

	id, ok := userID.(uint64)
	return id, ok
}

// MustGetUserID retrieves the user ID from the context, panics if not found
func MustGetUserID(c *gin.Context) uint64 {
	userID, exists := GetUserID(c)
	if !exists {
		panic("user ID not found in context - auth middleware not applied?")
	}
	return userID
}

// GetUserClaims retrieves the JWT claims from the context
func GetUserClaims(c *gin.Context) (*jwt.Claims, bool) {
	claims, exists := c.Get(UserClaimsKey)
	if !exists {
		return nil, false
	}

	jwtClaims, ok := claims.(*jwt.Claims)
	return jwtClaims, ok
}

// IsAuthenticated checks if the request has valid authentication
func IsAuthenticated(c *gin.Context) bool {
	_, exists := GetUserID(c)
	return exists
}
