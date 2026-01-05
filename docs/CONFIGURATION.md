# 配置文檔

本文檔詳細說明 Winner Spider 的所有配置項。

## 配置優先級

```
ETCD (命令行參數) > 環境變量 > 默認值
```

## 啟動方式

```bash
# 本地開發 - 使用默認配置
go run ./cmd/main.go

# 環境變量微調
APP_ENV=production HTTP_PORT=3000 ./spider

# 連接 ETCD 配置中心
./spider 192.168.1.100:2379
```

---

## 環境變量列表

### 應用配置 (App)

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `APP_NAME` | 應用名稱，用於 ETCD 路徑 | string | `winner-spider` |
| `APP_ENV` | 運行環境 (local/development/staging/production) | string | `local` |
| `APP_DEBUG` | 調試模式，啟用詳細日誌 | bool | `false` |
| `TIMEZONE` | 應用時區 | string | `Asia/Taipei` |

### HTTP 服務配置

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `HTTP_PORT` | HTTP 服務端口 | int | `8080` |
| `HTTP_READ_TIMEOUT` | 讀取請求超時時間（秒） | int | `30` |
| `HTTP_WRITE_TIMEOUT` | 寫入響應超時時間（秒） | int | `30` |
| `HTTP_IDLE_TIMEOUT` | 空閒連接超時時間（秒） | int | `60` |

### 數據庫配置 (MySQL)

#### 服務開關

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `MYSQL` | 是否啟用 MySQL 連接 | bool | `false` |

#### 主庫配置（寫操作）

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `DB_HOST` | 數據庫主機（通用） | string | `127.0.0.1` |
| `DB_PORT` | 數據庫端口（通用） | int | `3306` |
| `DB_USERNAME` | 數據庫用戶名（通用） | string | `root` |
| `DB_PASSWORD` | 數據庫密碼（通用） | string | - |
| `DB_NAME` | 數據庫名稱 | string | `winner_spider` |
| `DB_MASTER_HOST` | 主庫主機（覆蓋 DB_HOST） | string | - |
| `DB_MASTER_PORT` | 主庫端口（覆蓋 DB_PORT） | int | - |
| `DB_MASTER_USERNAME` | 主庫用戶名（覆蓋 DB_USERNAME） | string | - |
| `DB_MASTER_PASSWORD` | 主庫密碼（覆蓋 DB_PASSWORD） | string | - |

#### 從庫配置（讀操作，支持多個）

從庫使用編號格式 `DB_SLAVE_{N}_*`，N 從 1 開始：

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `DB_SLAVE_1_HOST` | 從庫 1 主機 | string | - |
| `DB_SLAVE_1_PORT` | 從庫 1 端口 | int | `3306` |
| `DB_SLAVE_1_USERNAME` | 從庫 1 用戶名 | string | 繼承主庫 |
| `DB_SLAVE_1_PASSWORD` | 從庫 1 密碼 | string | 繼承主庫 |
| `DB_SLAVE_2_HOST` | 從庫 2 主機 | string | - |
| ... | 以此類推 | ... | ... |

### Redis 配置

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `REDIS` | 是否啟用 Redis 連接 | bool | `false` |
| `REDIS_HOST` | Redis 主機地址 | string | `127.0.0.1` |
| `REDIS_PORT` | Redis 端口 | int | `6379` |
| `REDIS_PASSWORD` | Redis 密碼（空或 "null" 表示無密碼） | string | - |
| `REDIS_DB` | Redis 數據庫編號 | int | `0` |

### JWT 配置

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `JWT_SECRET` | JWT 簽名密鑰 | string | - |
| `JWT_EXPIRES_IN` | JWT 過期時間（秒） | int | `3600` |

### ETCD 配置

ETCD 地址通過命令行參數傳入，以下變量僅在特殊情況下使用：

| 變量 | 說明 | 類型 | 默認值 |
|------|------|------|--------|
| `ETCD_HOST` | ETCD 主機（備用） | string | `127.0.0.1` |
| `ETCD_PORT` | ETCD 端口（備用） | int | `2379` |

---

## 配置示例

### 本地開發

```bash
# 最簡單方式 - 使用所有默認值
go run ./cmd/main.go
```

### 測試環境

```bash
APP_ENV=testing \
APP_DEBUG=true \
MYSQL=true \
DB_HOST=test-db.example.com \
DB_PASSWORD=testpass \
./spider
```

### 生產環境（讀寫分離）

```bash
APP_ENV=production \
MYSQL=true \
DB_MASTER_HOST=master.db.example.com \
DB_MASTER_PASSWORD=masterpass \
DB_SLAVE_1_HOST=slave1.db.example.com \
DB_SLAVE_2_HOST=slave2.db.example.com \
REDIS=true \
REDIS_HOST=redis.example.com \
REDIS_PASSWORD=redispass \
JWT_SECRET=your-production-secret \
./spider 192.168.1.100:2379
```

### Docker 部署

```dockerfile
ENV APP_ENV=production
ENV MYSQL=true
ENV DB_MASTER_HOST=db
ENV REDIS=true
ENV REDIS_HOST=redis

CMD ["./spider", "etcd:2379"]
```

### Docker Compose

```yaml
services:
  app:
    image: winner-spider
    environment:
      - APP_ENV=production
      - MYSQL=true
      - DB_MASTER_HOST=db
      - DB_MASTER_PASSWORD=secret
      - REDIS=true
      - REDIS_HOST=redis
    command: ["./spider", "etcd:2379"]
```

---

## ETCD 配置結構

當使用 ETCD 配置中心時，配置存儲在 `/{APP_NAME}/{APP_ENV}` 路徑下，格式參考：

```json
{
  "App": {
    "Name": "winner-spider",
    "Env": "production",
    "Debug": false,
    "Timezone": "Asia/Taipei"
  },
  "HTTP": {
    "Port": 8080,
    "ReadTimeout": 30,
    "WriteTimeout": 30,
    "IdleTimeout": 60
  },
  "Database": {
    "Master": {
      "Host": "master.db.example.com",
      "Port": 3306,
      "Username": "root",
      "Password": "secret"
    },
    "Slaves": [
      {
        "Host": "slave1.db.example.com",
        "Port": 3306,
        "Username": "root",
        "Password": "secret"
      }
    ],
    "DBName": "winner_spider",
    "Enabled": true
  },
  "Redis": {
    "Host": "redis.example.com",
    "Port": 6379,
    "Password": "",
    "DB": 0,
    "Enabled": true
  },
  "JWT": {
    "Secret": "your-secret-key",
    "ExpiresIn": 3600
  }
}
```

---

## 默認值定義

所有默認值定義在 `internal/config/defaults.go`，可直接查看源碼了解。
