package model

import "go.uber.org/fx"

// Module provides all models for dependency injection
var Module = fx.Module("model",
	// Models don't need to be provided via fx since they're just structs
	// This module exists for consistency and potential future extensions
)

// AllModels returns all model types for auto-migration
func AllModels() []interface{} {
	return []interface{}{
		&User{},
		&OAuthAccount{},
	}
}
