package repository

import (
	"go.uber.org/fx"
	"gorm.io/gorm"
)

// Module 提供所有 repository 依賴
var Module = fx.Module("repository",
	fx.Provide(
		// User repository
		func(db *gorm.DB) *UserRepo {
			if db == nil {
				return nil
			}
			return NewUserRepo(db)
		},
		// OAuth account repository
		func(db *gorm.DB) *OAuthAccountRepo {
			if db == nil {
				return nil
			}
			return NewOAuthAccountRepo(db)
		},
	),
)
