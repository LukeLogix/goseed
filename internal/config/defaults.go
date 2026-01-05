package config

// 配置優先級：ETCD > 環境變量 > 默認值
//
// 啟動方式：
//
//	go run ./cmd/main.go                    # 本地開發，使用默認值
//	go run ./cmd/main.go 127.0.0.1:2379     # 連接 ETCD 配置中心
//	./spider 192.168.1.100:2379             # 生產環境部署
//
// 完整配置文檔請參考 docs/CONFIGURATION.md

// 默認配置值
// 每個常量對應的環境變量名稱標註在註解中
const (
	// ============================================================
	// App 默認配置
	// ============================================================

	// DefaultAppName 應用名稱，用於 ETCD 配置路徑
	// 環境變量: APP_NAME
	DefaultAppName = "winner-spider"

	// DefaultAppEnv 運行環境 (local/development/staging/production)
	// 環境變量: APP_ENV
	DefaultAppEnv = "local"

	// DefaultTimezone 應用時區
	// 環境變量: TIMEZONE
	DefaultTimezone = "Asia/Taipei"

	// ============================================================
	// HTTP 服務默認配置
	// ============================================================

	// DefaultHTTPPort HTTP 服務監聽端口
	// 環境變量: HTTP_PORT
	DefaultHTTPPort = 8080

	// DefaultHTTPReadTimeout 讀取請求的超時時間（秒）
	// 環境變量: HTTP_READ_TIMEOUT
	DefaultHTTPReadTimeout = 30

	// DefaultHTTPWriteTimeout 寫入響應的超時時間（秒）
	// 環境變量: HTTP_WRITE_TIMEOUT
	DefaultHTTPWriteTimeout = 30

	// DefaultHTTPIdleTimeout 空閒連接的超時時間（秒）
	// 環境變量: HTTP_IDLE_TIMEOUT
	DefaultHTTPIdleTimeout = 60

	// ============================================================
	// Database 默認配置（MySQL 主庫）
	// 支持讀寫分離，從庫配置使用 DB_SLAVE_{N}_* 環境變量
	// ============================================================

	// DefaultDBHost 數據庫主機地址
	// 環境變量: DB_HOST 或 DB_MASTER_HOST
	DefaultDBHost = "127.0.0.1"

	// DefaultDBPort 數據庫端口
	// 環境變量: DB_PORT 或 DB_MASTER_PORT
	DefaultDBPort = 3306

	// DefaultDBUsername 數據庫用戶名
	// 環境變量: DB_USERNAME 或 DB_MASTER_USERNAME
	DefaultDBUsername = "root"

	// DefaultDBName 數據庫名稱
	// 環境變量: DB_NAME
	DefaultDBName = "winner_spider"

	// ============================================================
	// Redis 默認配置
	// ============================================================

	// DefaultRedisHost Redis 主機地址
	// 環境變量: REDIS_HOST
	DefaultRedisHost = "127.0.0.1"

	// DefaultRedisPort Redis 端口
	// 環境變量: REDIS_PORT
	DefaultRedisPort = 6379

	// DefaultRedisDB Redis 數據庫編號 (0-15)
	// 環境變量: REDIS_DB
	DefaultRedisDB = 0

	// ============================================================
	// JWT 默認配置
	// ============================================================

	// DefaultJWTExpiresIn JWT 令牌過期時間（秒）
	// 環境變量: JWT_EXPIRES_IN
	// 注意: JWT_SECRET 無默認值，生產環境必須設置
	DefaultJWTExpiresIn = 3600

	// ============================================================
	// ETCD 默認配置
	// 通常通過命令行參數傳入，這些值僅作為備用
	// ============================================================

	// DefaultETCDHost ETCD 主機地址
	// 環境變量: ETCD_HOST（備用）
	DefaultETCDHost = "127.0.0.1"

	// DefaultETCDPort ETCD 端口
	// 環境變量: ETCD_PORT（備用）
	DefaultETCDPort = 2379
)
