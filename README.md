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

| 方法 | 路徑 | 說明 |
|------|------|------|
| GET | /health | 健康檢查（負載均衡器） |
| GET | /api/v1/health | 健康檢查（API） |

## License

[MIT](LICENSE)
