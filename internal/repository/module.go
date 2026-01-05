package repository

import "go.uber.org/fx"

// Module 提供所有 repository 依賴
var Module = fx.Module("repository",
// 未來新增 Repository 在此添加
// fx.Provide(NewUserRepo),
// fx.Provide(NewOAuthRepo),
)
