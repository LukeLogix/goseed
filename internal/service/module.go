package service

import "go.uber.org/fx"

// Module 提供所有 service 依賴
var Module = fx.Module("service",
	fx.Provide(NewHealthService),
	fx.Provide(NewAuthService),
)
