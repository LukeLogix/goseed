# Winner Spider

一個基於 Go 的現代化 Web 應用框架，提供用戶認證、OAuth 多平台登錄、數據庫讀寫分離等企業級功能。

## 功能特性

- **用戶管理** - 完整的用戶註冊、登錄、狀態管理
- **OAuth 多平台登錄** - 支持 Google、Facebook、GitHub、Apple、Line、WeChat 等
- **數據庫讀寫分離** - Master-Slave 架構，支持多從庫
- **ETCD 配置中心** - 分布式配置管理，支持熱更新
- **Redis 緩存** - 高性能緩存支持
- **JWT 認證** - 安全的令牌認證機制
- **數據庫遷移** - 基於 golang-migrate 的版本控制

## 快速開始

### 環境要求

- Go 1.21+
- MySQL 8.0+
- Redis（可選）
- ETCD（可選）

### 安裝

```bash
# 克隆項目
git clone https://github.com/yourname/winner-spider.git
cd winner-spider

# 安裝依賴
go mod download

# 安裝遷移工具
make install-migrate
```

### 啟動應用

```bash
# 本地開發 - 使用默認配置
go run ./cmd/main.go

# 連接 ETCD 配置中心
go run ./cmd/main.go 127.0.0.1:2379

# 生產環境部署
./spider 192.168.1.100:2379
```

### 數據庫遷移

```bash
# 執行遷移
make migrate-up

# 回滾遷移
make migrate-down
```

## 項目結構

```
.
├── cmd/                    # 應用程序入口
│   ├── main.go             # 主應用
│   └── migrate/            # 遷移工具
├── internal/               # 內部包
│   ├── app/                # fx 應用骨架
│   ├── config/             # 配置管理
│   ├── controller/         # 控制器層
│   ├── service/            # 服務層
│   ├── repository/         # 數據訪問層
│   ├── model/              # 數據模型
│   ├── dto/                # 數據傳輸對象
│   ├── middleware/         # 中間件
│   ├── router/             # 路由配置
│   ├── database/           # 數據庫連接
│   └── pkg/                # 內部工具包
├── migrations/             # 數據庫遷移文件
└── Makefile                # 構建腳本
```

## 配置方式

### 配置優先級

```
ETCD (命令行參數) > 環境變量 > 默認值
```

### 快速示例

```bash
# 本地開發 - 使用默認配置
go run ./cmd/main.go

# 環境變量微調
APP_ENV=production HTTP_PORT=3000 ./spider

# 連接 ETCD 配置中心
./spider 192.168.1.100:2379
```

**完整配置文檔請參考 [docs/CONFIGURATION.md](docs/CONFIGURATION.md)**，包含：
- 所有環境變量列表
- 數據庫讀寫分離配置
- Docker/K8s 部署示例
- ETCD 配置結構

## 數據庫遷移

| 命令 | 說明 |
|------|------|
| `make install-migrate` | 安裝 golang-migrate CLI |
| `make migrate-create` | 創建新的遷移文件 |
| `make migrate-up` | 執行所有待處理遷移 |
| `make migrate-down` | 回滾上一個遷移 |
| `make migrate-reset` | 回滾所有遷移 |
| `make migrate-version` | 查看當前數據庫版本 |

### 遷移文件命名

格式：`{timestamp}001_{name}.up.sql` / `{timestamp}001_{name}.down.sql`

示例：`20251229100001001_create_users_table.up.sql`

## 技術棧

- **Web 框架**: Gin
- **依賴注入**: uber-fx
- **日誌**: zap
- **ORM**: GORM
- **配置中心**: ETCD

## API 端點

### 健康檢查

| 方法 | 路徑 | 說明 |
|------|------|------|
| GET | /health | 健康檢查（負載均衡器） |
| GET | /api/v1/health | 健康檢查（API） |

### 認證

| 方法 | 路徑 | 認證 | 說明 |
|------|------|------|------|
| POST | /api/v1/auth/register | 否 | 用戶註冊 |
| POST | /api/v1/auth/login | 否 | 用戶登錄 |
| POST | /api/v1/auth/refresh | 否 | 刷新 Token |
| GET | /api/v1/auth/me | 是 | 獲取當前用戶 |
| POST | /api/v1/auth/logout | 是 | 用戶登出 |

### OAuth 登錄

| 方法 | 路徑 | 認證 | 說明 |
|------|------|------|------|
| GET | /api/v1/oauth/:provider/authorize | 否 | 重定向到 OAuth 提供商 |
| GET | /api/v1/oauth/:provider/callback | 否 | OAuth 回調處理 |
| POST | /api/v1/oauth/:provider/link | 是 | 綁定 OAuth 帳號 |
| DELETE | /api/v1/oauth/:provider/unlink | 是 | 解綁 OAuth 帳號 |
| GET | /api/v1/oauth/accounts | 是 | 列出已綁定的 OAuth 帳號 |

## OAuth 配置指南

### Google OAuth 設置

1. 前往 [Google Cloud Console](https://console.cloud.google.com/)

2. 創建項目或選擇現有項目

3. **配置 OAuth 同意畫面**（必須先完成）：
   - 進入 **APIs & Services → OAuth consent screen**
   - 選擇 User Type：
     - **Internal**：僅限 Google Workspace 組織內用戶（無需審核）
     - **External**：任何 Google 帳號（開發階段需添加測試用戶）
   - 填寫應用資訊：
     - App name：`Winner Spider`（自定義）
     - User support email：你的郵箱
     - Developer contact：你的郵箱
   - Scopes：點擊 **Add or Remove Scopes**，添加：
     - `openid`
     - `email`
     - `profile`
   - Test users（External 類型需要）：
     - 添加測試用的 Google 帳號
     - 開發階段只有這些帳號能登錄
   - 點擊 **Save and Continue** 完成

4. **創建 OAuth 憑據**：
   - 進入 **APIs & Services → Credentials**
   - 點擊 **Create Credentials → OAuth client ID**
   - 應用類型選擇 **Web application**
   - 名稱：`Winner Spider Web Client`（自定義）

5. **配置授權來源和重定向 URI**：

   **Authorized JavaScript origins**（授權的 JavaScript 來源）：
   ```
   # 開發環境（前端）
   http://localhost:5173

   # 生產環境（前端）
   https://your-frontend-domain.com
   ```

   **Authorized redirect URIs**（授權的重定向 URI）：
   ```
   # 開發環境（後端回調）
   http://localhost:8080/api/v1/oauth/google/callback

   # 生產環境（後端回調）
   https://your-api-domain.com/api/v1/oauth/google/callback
   ```

6. 創建後複製 **Client ID** 和 **Client Secret**

7. 更新配置：
   ```json
   "OAuth": {
     "Google": {
       "Enabled": true,
       "ClientID": "xxxxx.apps.googleusercontent.com",
       "ClientSecret": "GOCSPX-xxxxx",
       "RedirectURL": "http://localhost:8080/api/v1/oauth/google/callback"
     }
   }
   ```

> **注意**：
> - External 類型在「測試」狀態下，只有添加的測試用戶能登錄
> - 正式發布需要提交 Google 審核（驗證應用資訊）
> - 開發測試階段使用「測試」狀態即可

### Line Login 設置

1. 前往 [Line Developers Console](https://developers.line.biz/console/)

2. 創建 Provider（如果沒有）：
   - 點擊 **Create** 創建新的 Provider
   - 輸入 Provider 名稱

3. 創建 LINE Login Channel：
   - 在 Provider 下點擊 **Create a new channel**
   - 選擇 **LINE Login**
   - 填寫 Channel 資訊

4. 配置 Callback URL：
   - 進入 Channel 的 **LINE Login** 標籤
   - 在 **Callback URL** 添加：
   ```
   # 開發環境
   http://localhost:8080/api/v1/oauth/line/callback

   # 生產環境
   https://your-api-domain.com/api/v1/oauth/line/callback
   ```

5. 獲取憑據：
   - **Channel ID** 在 Basic settings 頁面
   - **Channel Secret** 在 Basic settings 頁面

6. （可選）申請 Email 權限：
   - 進入 **LINE Login** 標籤
   - 在 **Email address permission** 點擊 **Apply**
   - 需要審核通過後才能獲取用戶 Email

7. 更新配置：
   ```json
   "OAuth": {
     "Line": {
       "Enabled": true,
       "ClientID": "1234567890",
       "ClientSecret": "xxxxxxxxxxxxxxxx",
       "RedirectURL": "http://localhost:8080/api/v1/oauth/line/callback"
     }
   }
   ```

### 完整 OAuth 配置示例

```json
{
  "OAuth": {
    "FrontendCallbackURL": "http://localhost:5173/oauth/callback",
    "Google": {
      "Enabled": true,
      "ClientID": "xxxxx.apps.googleusercontent.com",
      "ClientSecret": "GOCSPX-xxxxx",
      "RedirectURL": "http://localhost:8080/api/v1/oauth/google/callback"
    },
    "Line": {
      "Enabled": true,
      "ClientID": "1234567890",
      "ClientSecret": "xxxxxxxxxxxxxxxx",
      "RedirectURL": "http://localhost:8080/api/v1/oauth/line/callback"
    }
  }
}
```

### OAuth 登錄流程

```
1. 用戶點擊 "Login with Google" 按鈕
2. 前端重定向到: GET /api/v1/oauth/google/authorize
3. 後端生成 state 參數，重定向到 Google 授權頁面
4. 用戶在 Google 完成授權
5. Google 回調到: GET /api/v1/oauth/google/callback?code=xxx&state=yyy
6. 後端驗證 state、交換 code、獲取用戶資訊、創建/查找用戶、生成 JWT
7. 後端重定向到前端: http://localhost:5173/oauth/callback#access_token=xxx&refresh_token=yyy
8. 前端從 URL fragment 提取 token，存儲並跳轉到首頁
```

## License

[MIT](LICENSE)
