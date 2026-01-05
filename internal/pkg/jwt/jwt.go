package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"winner-spider/internal/config"
	"winner-spider/internal/pkg/errors"
)

// TokenType represents the type of JWT token
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

// Claims represents JWT claims
type Claims struct {
	jwt.RegisteredClaims
	UserID    uint64    `json:"user_id"`
	TokenType TokenType `json:"token_type"`
}

// TokenPair represents access and refresh tokens
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// GenerateTokenPair generates both access and refresh tokens
func GenerateTokenPair(userID uint64) (*TokenPair, error) {
	cfg := config.GetConfig()

	// Generate access token
	accessToken, err := GenerateToken(userID, TokenTypeAccess, cfg.JWT.ExpiresIn)
	if err != nil {
		return nil, err
	}

	// Generate refresh token (7 days by default)
	refreshExpiry := 7 * 24 * 60 * 60 // 7 days in seconds
	refreshToken, err := GenerateToken(userID, TokenTypeRefresh, refreshExpiry)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    cfg.JWT.ExpiresIn,
		TokenType:    "Bearer",
	}, nil
}

// GenerateToken generates a JWT token
func GenerateToken(userID uint64, tokenType TokenType, expiresIn int) (string, error) {
	cfg := config.GetConfig()

	if cfg.JWT.Secret == "" {
		return "", errors.ErrInternalServer.WithMessage("JWT secret not configured")
	}

	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expiresIn) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    cfg.App.Name,
		},
		UserID:    userID,
		TokenType: tokenType,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}

// ValidateToken validates a JWT token and returns the claims
func ValidateToken(tokenString string) (*Claims, error) {
	cfg := config.GetConfig()

	if cfg.JWT.Secret == "" {
		return nil, errors.ErrInternalServer.WithMessage("JWT secret not configured")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.ErrTokenInvalid.WithMessage("unexpected signing method")
		}
		return []byte(cfg.JWT.Secret), nil
	})

	if err != nil {
		if err == jwt.ErrTokenExpired {
			return nil, errors.ErrTokenExpired
		}
		return nil, errors.ErrTokenInvalid.WithError(err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.ErrTokenInvalid
	}

	return claims, nil
}

// ValidateAccessToken validates an access token
func ValidateAccessToken(tokenString string) (*Claims, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != TokenTypeAccess {
		return nil, errors.ErrTokenInvalid.WithMessage("not an access token")
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token
func ValidateRefreshToken(tokenString string) (*Claims, error) {
	claims, err := ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != TokenTypeRefresh {
		return nil, errors.ErrTokenInvalid.WithMessage("not a refresh token")
	}

	return claims, nil
}

// RefreshTokens generates new token pair from a valid refresh token
func RefreshTokens(refreshTokenString string) (*TokenPair, error) {
	claims, err := ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, err
	}

	return GenerateTokenPair(claims.UserID)
}

// ExtractUserID extracts user ID from token claims
func ExtractUserID(claims *Claims) uint64 {
	return claims.UserID
}
