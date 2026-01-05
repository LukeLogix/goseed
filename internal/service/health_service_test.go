package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"winner-spider/internal/config"
)

func TestHealthService_Check(t *testing.T) {
	// Initialize test config
	testConfig := &config.Config{
		Database: config.DatabaseConfig{
			Enabled: false,
		},
		Redis: config.RedisConfig{
			Enabled: false,
		},
	}

	service := NewHealthService(testConfig)
	require.NotNil(t, service)

	t.Run("returns ok when database and redis are disabled", func(t *testing.T) {
		result := service.Check()

		assert.NotNil(t, result)
		assert.Equal(t, "ok", result.Status)
		// When disabled, the default value is true (not checked)
		assert.True(t, result.Database)
		assert.True(t, result.Redis)
	})
}

func TestHealthService_GetStatus(t *testing.T) {
	testCases := []struct {
		name           string
		databaseOK     bool
		databaseEnabled bool
		redisOK        bool
		redisEnabled   bool
		expected       string
	}{
		{
			name:            "all disabled returns ok",
			databaseEnabled: false,
			redisEnabled:    false,
			expected:        "ok",
		},
		{
			name:            "database enabled and ok returns ok",
			databaseEnabled: true,
			databaseOK:      true,
			redisEnabled:    false,
			expected:        "ok",
		},
		{
			name:            "database enabled but not ok returns degraded",
			databaseEnabled: true,
			databaseOK:      false,
			redisEnabled:    false,
			expected:        "degraded",
		},
		{
			name:            "redis enabled but not ok returns degraded",
			databaseEnabled: false,
			redisEnabled:    true,
			redisOK:         false,
			expected:        "degraded",
		},
		{
			name:            "all enabled and ok returns ok",
			databaseEnabled: true,
			databaseOK:      true,
			redisEnabled:    true,
			redisOK:         true,
			expected:        "ok",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			status := getStatus(tc.databaseOK, tc.databaseEnabled, tc.redisOK, tc.redisEnabled)
			assert.Equal(t, tc.expected, status)
		})
	}
}

// getStatus is a helper function extracted for testing
func getStatus(databaseOK, databaseEnabled, redisOK, redisEnabled bool) string {
	if databaseEnabled && !databaseOK {
		return "degraded"
	}
	if redisEnabled && !redisOK {
		return "degraded"
	}
	return "ok"
}
