package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// InitConfig 初始化配置
// etcdAddr: ETCD 地址 (例如 "127.0.0.1:2379")，為空則使用本地默認配置
// 優先級：ETCD > 環境變量 > 默認值
func InitConfig(etcdAddr string) error {
	var cfg *Config
	var err error

	if etcdAddr != "" {
		// 從 ETCD 加載配置
		cfg, err = loadFromEtcd(parseBaseConfigFromAddr(etcdAddr))
		if err != nil {
			// ETCD 加載失敗，回退到環境變量 + 默認值
			fmt.Printf("警告: ETCD 加載失敗 (%v)，使用環境變量和默認值\n", err)
			cfg = loadFromEnvWithDefaults()
		}
	} else {
		// 直接從環境變量 + 默認值加載
		cfg = loadFromEnvWithDefaults()
	}

	setConfig(cfg)
	return nil
}

// BaseConfig 基礎配置（用於 ETCD 連接）
type BaseConfig struct {
	AppName  string
	AppEnv   string
	UseEtcd  bool
	EtcdHost string
	EtcdPort int
}

// parseBaseConfigFromAddr 從地址字符串解析基礎配置
// addr 格式: "host:port" (例如 "127.0.0.1:2379")
func parseBaseConfigFromAddr(addr string) BaseConfig {
	host := DefaultETCDHost
	port := DefaultETCDPort

	// 解析 host:port 格式
	if parts := strings.Split(addr, ":"); len(parts) == 2 {
		host = parts[0]
		if p, err := strconv.Atoi(parts[1]); err == nil {
			port = p
		}
	} else if len(parts) == 1 {
		// 只有 host，使用默認 port
		host = parts[0]
	}

	return BaseConfig{
		AppName:  getEnvOrDefault("APP_NAME", DefaultAppName),
		AppEnv:   getEnvOrDefault("APP_ENV", DefaultAppEnv),
		UseEtcd:  true,
		EtcdHost: host,
		EtcdPort: port,
	}
}

// loadFromEnvWithDefaults 從環境變量加載配置，缺失時使用默認值
func loadFromEnvWithDefaults() *Config {
	debug, _ := strconv.ParseBool(os.Getenv("APP_DEBUG"))
	mysqlEnabled, _ := strconv.ParseBool(os.Getenv("MYSQL"))
	redisEnabled, _ := strconv.ParseBool(os.Getenv("REDIS"))

	// 處理 Redis 密碼（null 字符串視為空）
	redisPassword := os.Getenv("REDIS_PASSWORD")
	if redisPassword == "null" {
		redisPassword = ""
	}

	return &Config{
		App: AppConfig{
			Name:     getEnvOrDefault("APP_NAME", DefaultAppName),
			Env:      getEnvOrDefault("APP_ENV", DefaultAppEnv),
			Debug:    debug,
			Timezone: getEnvOrDefault("TIMEZONE", DefaultTimezone),
		},
		HTTP: HTTPConfig{
			Port:         getEnvInt("HTTP_PORT", DefaultHTTPPort),
			ReadTimeout:  getEnvInt("HTTP_READ_TIMEOUT", DefaultHTTPReadTimeout),
			WriteTimeout: getEnvInt("HTTP_WRITE_TIMEOUT", DefaultHTTPWriteTimeout),
			IdleTimeout:  getEnvInt("HTTP_IDLE_TIMEOUT", DefaultHTTPIdleTimeout),
		},
		Database: parseDatabaseConfig(mysqlEnabled),
		Redis: RedisConfig{
			Host:     getEnvOrDefault("REDIS_HOST", DefaultRedisHost),
			Port:     getEnvInt("REDIS_PORT", DefaultRedisPort),
			Password: redisPassword,
			DB:       getEnvInt("REDIS_DB", DefaultRedisDB),
			Enabled:  redisEnabled,
		},
		JWT: JWTConfig{
			Secret:    os.Getenv("JWT_SECRET"),
			ExpiresIn: getEnvInt("JWT_EXPIRES_IN", DefaultJWTExpiresIn),
		},
	}
}

// parseDatabaseConfig 解析數據庫配置（支持讀寫分離）
func parseDatabaseConfig(enabled bool) DatabaseConfig {
	dbConfig := DatabaseConfig{
		Master: DBConnection{
			Host:     getEnvOrDefault("DB_MASTER_HOST", getEnvOrDefault("DB_HOST", DefaultDBHost)),
			Port:     getEnvInt("DB_MASTER_PORT", getEnvInt("DB_PORT", DefaultDBPort)),
			Username: getEnvOrDefault("DB_MASTER_USERNAME", getEnvOrDefault("DB_USERNAME", DefaultDBUsername)),
			Password: getEnvOrDefault("DB_MASTER_PASSWORD", os.Getenv("DB_PASSWORD")),
		},
		DBName:  getEnvOrDefault("DB_NAME", DefaultDBName),
		Enabled: enabled,
	}

	// 解析從庫配置（支持多個從庫: DB_SLAVE_1_HOST, DB_SLAVE_2_HOST, ...）
	dbConfig.Slaves = parseSlaveConnections()

	return dbConfig
}

// parseSlaveConnections 解析從庫連接配置
func parseSlaveConnections() []DBConnection {
	var slaves []DBConnection

	for i := 1; ; i++ {
		prefix := fmt.Sprintf("DB_SLAVE_%d_", i)
		host := os.Getenv(prefix + "HOST")
		if host == "" {
			break // 沒有更多從庫配置
		}

		slaves = append(slaves, DBConnection{
			Host:     host,
			Port:     getEnvInt(prefix+"PORT", DefaultDBPort),
			Username: getEnvOrDefault(prefix+"USERNAME", os.Getenv("DB_MASTER_USERNAME")),
			Password: getEnvOrDefault(prefix+"PASSWORD", os.Getenv("DB_MASTER_PASSWORD")),
		})
	}

	return slaves
}

// getEnvOrDefault 獲取環境變量，如果不存在則返回默認值
func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// getEnvInt 獲取環境變量並轉為整數，如果不存在或解析失敗則返回默認值
func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}
