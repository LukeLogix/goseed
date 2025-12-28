package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// BaseConfig 基础配置 (从 .env 读取)
type BaseConfig struct {
	AppName  string
	AppEnv   string
	UseEtcd  bool
	EtcdHost string
	EtcdPort int
}

// InitConfig 初始化配置
// 返回 error 由调用方 (main) 处理
func InitConfig() error {
	// 1. 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("failed to load .env: %w", err)
	}

	// 2. 解析基础配置
	base := parseBaseConfig()

	// 3. 根据 ETCD 开关决定配置来源
	var config *Config
	var err error

	if base.UseEtcd {
		config, err = loadFromEtcd(base)
		if err != nil {
			return fmt.Errorf("failed to load config from etcd: %w", err)
		}
	} else {
		config, err = loadFromEnvFile(base.AppEnv)
		if err != nil {
			return fmt.Errorf("failed to load config from env file: %w", err)
		}
	}

	setConfig(config)
	return nil
}

// parseBaseConfig 解析基础配置
func parseBaseConfig() BaseConfig {
	useEtcd, _ := strconv.ParseBool(os.Getenv("ETCD"))
	etcdPort, _ := strconv.Atoi(os.Getenv("ETCD_PORT"))
	if etcdPort == 0 {
		etcdPort = 2379
	}

	return BaseConfig{
		AppName:  os.Getenv("APP_NAME"),
		AppEnv:   os.Getenv("APP_ENV"),
		UseEtcd:  useEtcd,
		EtcdHost: getEnvOrDefault("ETCD_HOST", "127.0.0.1"),
		EtcdPort: etcdPort,
	}
}

// loadFromEnvFile 从环境变量文件加载配置
func loadFromEnvFile(appEnv string) (*Config, error) {
	// 加载对应环境的配置文件 (覆盖已有值)
	envFile := ".env." + appEnv
	if err := godotenv.Overload(envFile); err != nil {
		return nil, fmt.Errorf("failed to load %s: %w", envFile, err)
	}
	return parseEnvToConfig()
}

// parseEnvToConfig 将环境变量解析为 Config 结构体
func parseEnvToConfig() (*Config, error) {
	redisPort, _ := strconv.Atoi(os.Getenv("REDIS_PORT"))
	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	jwtExpires, _ := strconv.Atoi(os.Getenv("JWT_EXPIRES_IN"))
	debug, _ := strconv.ParseBool(os.Getenv("APP_DEBUG"))
	mysqlEnabled, _ := strconv.ParseBool(os.Getenv("MYSQL"))
	redisEnabled, _ := strconv.ParseBool(os.Getenv("REDIS"))

	// 处理 Redis 密码 (null 字符串视为空)
	redisPassword := os.Getenv("REDIS_PASSWORD")
	if redisPassword == "null" {
		redisPassword = ""
	}

	config := &Config{
		App: AppConfig{
			Name:     os.Getenv("APP_NAME"),
			Env:      os.Getenv("APP_ENV"),
			Debug:    debug,
			Timezone: os.Getenv("TIMEZONE"),
		},
		Database: parseDatabaseConfig(mysqlEnabled),
		Redis: RedisConfig{
			Host:     os.Getenv("REDIS_HOST"),
			Port:     redisPort,
			Password: redisPassword,
			DB:       redisDB,
			Enabled:  redisEnabled,
		},
		JWT: JWTConfig{
			Secret:    os.Getenv("JWT_SECRET"),
			ExpiresIn: jwtExpires,
		},
	}

	return config, nil
}

// parseDatabaseConfig 解析数据库配置 (支持读写分离)
func parseDatabaseConfig(enabled bool) DatabaseConfig {
	masterPort, _ := strconv.Atoi(getEnvOrDefault("DB_MASTER_PORT", os.Getenv("DB_PORT")))

	dbConfig := DatabaseConfig{
		Master: DBConnection{
			Host:     getEnvOrDefault("DB_MASTER_HOST", os.Getenv("DB_HOST")),
			Port:     masterPort,
			Username: getEnvOrDefault("DB_MASTER_USERNAME", os.Getenv("DB_USERNAME")),
			Password: getEnvOrDefault("DB_MASTER_PASSWORD", os.Getenv("DB_PASSWORD")),
		},
		DBName:  os.Getenv("DB_NAME"),
		Enabled: enabled,
	}

	// 解析从库配置 (支持多个从库: DB_SLAVE_1_HOST, DB_SLAVE_2_HOST, ...)
	dbConfig.Slaves = parseSlaveConnections()

	return dbConfig
}

// parseSlaveConnections 解析从库连接配置
func parseSlaveConnections() []DBConnection {
	var slaves []DBConnection

	for i := 1; ; i++ {
		prefix := fmt.Sprintf("DB_SLAVE_%d_", i)
		host := os.Getenv(prefix + "HOST")
		if host == "" {
			break // 没有更多从库配置
		}

		port, _ := strconv.Atoi(os.Getenv(prefix + "PORT"))
		if port == 0 {
			port = 3306
		}

		slaves = append(slaves, DBConnection{
			Host:     host,
			Port:     port,
			Username: getEnvOrDefault(prefix+"USERNAME", os.Getenv("DB_MASTER_USERNAME")),
			Password: getEnvOrDefault(prefix+"PASSWORD", os.Getenv("DB_MASTER_PASSWORD")),
		})
	}

	return slaves
}

// getEnvOrDefault 获取环境变量，如果不存在则返回默认值
func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
