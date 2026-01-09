package controller

import "go.uber.org/fx"

// Module 提供所有 controller 依賴
var Module = fx.Module("controller",
	fx.Provide(NewHealthController),
	fx.Provide(NewAuthController),
	fx.Provide(NewOAuthController),
)
