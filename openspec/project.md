# Project Context

## Purpose
建立一個可靠、可擴充的網路爬蟲，收集並整理公開網站資料，供後續分析使用。

## Tech Stack
- Go (go.mod: module `winner-spider`, Go 1.25.5)
- 標準庫 HTTP client 與 context（連線與取消）
- MySQL（資料儲存）

## Project Conventions

### Code Style
- 依照 Go 慣例命名與封裝
- 使用 `gofmt` 格式化
- 函式保持小而清楚；明確處理錯誤

### Architecture Patterns
- 基本框架：scheduler -> fetcher -> parser -> storage
- fetcher/parser 使用介面抽象，方便替換與擴充
- 使用 context 控制任務取消

### Testing Strategy
- 解析與 URL 正規化做單元測試
- 用 `net/http/httptest` 模擬 HTTP 回應
- 小型 fixture 站點做整合測試

### Git Workflow
- `main` 為穩定分支
- 功能以分支開發（如 `feat/xxx`、`fix/xxx`）
- 提交訊息簡短清楚，格式建議：`type: subject`（例：`feat: add parser`）

## Domain Context
- 依規定處理 robots.txt（如需遵守）
- 爬取禮節：限速、重試與退避、設定 User-Agent
- 避免抓取需要登入或私人內容

## Important Constraints
- 不得超過目標網站限速
- 只保存允許的資料，避免個資/敏感資訊
- 任務可取消，必要時可安全續跑

## External Dependencies
- MySQL 服務（連線資訊後續補充）

---

# Backend Development Standards

## Tech Stack
| 類型 | 選擇 |
|------|------|
| Web 框架 | gin |
| Log 庫 | zap |
| DI 框架 | uber-fx |
| ORM | GORM |

## Project Layer Architecture
```
Router → Controller → Service → Repository → Model
```

| 層級 | 職責 |
|------|------|
| Router | 路由定義、中間件配置 |
| Controller | 請求參數驗證、調用 Service、返回響應 |
| Service | 業務邏輯、事務管理 |
| Repository | 數據訪問層、GORM 操作 |
| Model | 數據模型定義 |

## Directory Structure
```
internal/
├── router/          # 路由定義
├── controller/      # 控制器
├── service/         # 業務邏輯
├── repository/      # 數據訪問
├── model/           # 數據模型
├── middleware/      # 中間件
├── dto/             # 請求/響應數據傳輸對象
└── pkg/             # 通用工具包
    ├── logger/      # zap 日誌封裝
    ├── errors/      # 統一錯誤定義
    └── response/    # 統一響應格式
```

## Dependency Injection (uber-fx)
- 每層使用 `fx.Module` 封裝
- 生命週期鉤子管理（OnStart/OnStop）
- 構造函數命名: `NewXxxService`, `NewXxxRepository`

**範例：**
```go
var ServiceModule = fx.Module("service",
    fx.Provide(NewUserService),
    fx.Provide(NewAuthService),
)
```

## Logging (zap)
- 開發環境: Development 模式
- 生產環境: Production 模式 + JSON 格式
- 結構化字段: `requestId`, `userId`, `traceId`
- 日誌級別: Debug/Info/Warn/Error

**範例：**
```go
logger.Info("user created",
    zap.String("userId", user.ID),
    zap.String("email", user.Email),
)
```

## Error Handling
- 定義統一錯誤類型 `AppError`
- 錯誤碼規範: 業務模組前綴 + 錯誤編號
- Controller 層統一捕獲，返回標準格式

**錯誤碼範例：**
| 模組 | 前綴 | 範例 |
|------|------|------|
| 通用 | 1xxx | 1001 參數錯誤 |
| 用戶 | 2xxx | 2001 用戶不存在 |
| 認證 | 3xxx | 3001 Token 過期 |

## API Design
- RESTful 風格
- 版本管理: `/api/v1/`

### 統一響應格式
```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 分頁格式
```json
{
  "items": [],
  "total": 100,
  "page": 1,
  "pageSize": 20
}
```

### 錯誤響應
```json
{
  "code": 2001,
  "message": "user not found",
  "data": null
}
```

## Testing Strategy
| 類型 | 範圍 | 工具 |
|------|------|------|
| 單元測試 | Service/Repository 層 | testify/mock |
| 集成測試 | Controller 層 | net/http/httptest |
| Mock 生成 | 接口 Mock | mockery |

- 測試文件: `*_test.go` 同目錄
- 覆蓋率目標: 核心業務邏輯 >= 80%

## Naming Conventions

### 通用規範

| 類型 | 風格 | 範例 |
|------|------|------|
| 文件名 | snake_case | `user_controller.go` |
| 結構體 | PascalCase | `UserController` |
| 接口 | PascalCase + er | `UserRepoer` |
| 方法 | PascalCase | `CreateUser` |
| 常量 | PascalCase | `MaxRetryCount` |
| 變量 | camelCase | `userService` |

### Controller

| 項目 | 規範 | 範例 |
|------|------|------|
| 文件名 | `{resource}_controller.go` | `user_controller.go` |
| 結構體 | `{Resource}Controller` | `UserController` |
| 構造函數 | `New{Resource}Controller` | `NewUserController` |

### Service

| 項目 | 規範 | 範例 |
|------|------|------|
| 文件名 | `{resource}_service.go` | `user_service.go` |
| 結構體 | `{Resource}Service` | `UserService` |
| 接口 | `{Resource}Servicer` | `UserServicer` |
| 構造函數 | `New{Resource}Service` | `NewUserService` |

### Repository

| 項目 | 規範 | 範例 |
|------|------|------|
| 文件名 | `{resource}_repo.go` | `user_repo.go` |
| 結構體 | `{Resource}Repo` | `UserRepo` |
| 接口 | `{Resource}Repoer` | `UserRepoer` |
| 構造函數 | `New{Resource}Repo` | `NewUserRepo` |

### Model

| 項目 | 規範 | 範例 |
|------|------|------|
| 文件名 | `{resource}.go` | `user.go` |
| 結構體 | `{Resource}` | `User` |
| 表名方法 | `TableName()` | `func (User) TableName() string` |

### DTO

| 項目 | 規範 | 範例 |
|------|------|------|
| 文件名 | `{resource}.go` | `user.go` |
| 請求結構體 | `{Action}{Resource}Request` | `CreateUserRequest` |
| 響應結構體 | `{Resource}Response` | `UserResponse` |
