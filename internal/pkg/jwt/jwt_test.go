package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"winner-spider/internal/config"
)

func setupTestConfig() {
	testConfig := &config.Config{
		App: config.AppConfig{
			Name: "test-app",
		},
		JWT: config.JWTConfig{
			Secret:    "test-secret-key-for-testing-purposes-only",
			ExpiresIn: 3600,
		},
	}
	// Note: In production, use proper config initialization
	// This is a simplified test setup
	_ = testConfig
}

func TestGenerateToken(t *testing.T) {
	// Skip if config not properly set up for unit tests
	cfg := config.GetConfig()
	if cfg == nil || cfg.JWT.Secret == "" {
		t.Skip("JWT config not available for unit tests")
	}

	t.Run("generates valid access token", func(t *testing.T) {
		userID := uint64(123)
		token, err := GenerateToken(userID, TokenTypeAccess, 3600)

		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("generates valid refresh token", func(t *testing.T) {
		userID := uint64(456)
		token, err := GenerateToken(userID, TokenTypeRefresh, 86400)

		require.NoError(t, err)
		assert.NotEmpty(t, token)
	})
}

func TestValidateToken(t *testing.T) {
	cfg := config.GetConfig()
	if cfg == nil || cfg.JWT.Secret == "" {
		t.Skip("JWT config not available for unit tests")
	}

	t.Run("validates valid token", func(t *testing.T) {
		userID := uint64(789)
		token, err := GenerateToken(userID, TokenTypeAccess, 3600)
		require.NoError(t, err)

		claims, err := ValidateToken(token)

		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
		assert.Equal(t, TokenTypeAccess, claims.TokenType)
	})

	t.Run("rejects invalid token", func(t *testing.T) {
		_, err := ValidateToken("invalid-token")

		assert.Error(t, err)
	})
}

func TestValidateAccessToken(t *testing.T) {
	cfg := config.GetConfig()
	if cfg == nil || cfg.JWT.Secret == "" {
		t.Skip("JWT config not available for unit tests")
	}

	t.Run("validates access token", func(t *testing.T) {
		userID := uint64(100)
		token, err := GenerateToken(userID, TokenTypeAccess, 3600)
		require.NoError(t, err)

		claims, err := ValidateAccessToken(token)

		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
	})

	t.Run("rejects refresh token as access token", func(t *testing.T) {
		userID := uint64(100)
		token, err := GenerateToken(userID, TokenTypeRefresh, 3600)
		require.NoError(t, err)

		_, err = ValidateAccessToken(token)

		assert.Error(t, err)
	})
}

func TestValidateRefreshToken(t *testing.T) {
	cfg := config.GetConfig()
	if cfg == nil || cfg.JWT.Secret == "" {
		t.Skip("JWT config not available for unit tests")
	}

	t.Run("validates refresh token", func(t *testing.T) {
		userID := uint64(200)
		token, err := GenerateToken(userID, TokenTypeRefresh, 86400)
		require.NoError(t, err)

		claims, err := ValidateRefreshToken(token)

		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
	})

	t.Run("rejects access token as refresh token", func(t *testing.T) {
		userID := uint64(200)
		token, err := GenerateToken(userID, TokenTypeAccess, 3600)
		require.NoError(t, err)

		_, err = ValidateRefreshToken(token)

		assert.Error(t, err)
	})
}

func TestTokenExpiration(t *testing.T) {
	cfg := config.GetConfig()
	if cfg == nil || cfg.JWT.Secret == "" {
		t.Skip("JWT config not available for unit tests")
	}

	t.Run("token expires after specified duration", func(t *testing.T) {
		// Generate a token that expires in 1 second
		userID := uint64(300)
		token, err := GenerateToken(userID, TokenTypeAccess, 1)
		require.NoError(t, err)

		// Should be valid immediately
		_, err = ValidateToken(token)
		require.NoError(t, err)

		// Wait for expiration
		time.Sleep(2 * time.Second)

		// Should be expired now
		_, err = ValidateToken(token)
		assert.Error(t, err)
	})
}
