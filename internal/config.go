package internal

import "sync"

// Config 应用配置结构体
type Config struct {
	App      AppConfig      `json:"App"`
	Database DatabaseConfig `json:"Database"`
	Redis    RedisConfig    `json:"Redis"`
	JWT      JWTConfig      `json:"JWT"`
}

// AppConfig 应用基础配置
type AppConfig struct {
	Name     string `json:"Name"`
	Env      string `json:"Env"`
	Debug    bool   `json:"Debug"`
	Timezone string `json:"Timezone"`
}

// DatabaseConfig 数据库配置 (支持读写分离)
type DatabaseConfig struct {
	Master  DBConnection   `json:"Master"`  // 主库 (写)
	Slaves  []DBConnection `json:"Slaves"`  // 从库 (读)，可配置多个
	DBName  string         `json:"DBName"`
	Enabled bool           `json:"Enabled"`
}

// DBConnection 数据库连接配置
type DBConnection struct {
	Host     string `json:"Host"`
	Port     int    `json:"Port"`
	Username string `json:"Username"`
	Password string `json:"Password"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host     string `json:"Host"`
	Port     int    `json:"Port"`
	Password string `json:"Password"`
	DB       int    `json:"DB"`
	Enabled  bool   `json:"Enabled"`
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret    string `json:"Secret"`
	ExpiresIn int    `json:"ExpiresIn"`
}

// 全局配置 (支持热更新的并发安全读取)
var (
	cfg   *Config
	cfgMu sync.RWMutex
)

// GetConfig 获取当前配置 (并发安全)
func GetConfig() *Config {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	return cfg
}

// setConfig 设置配置 (内部使用)
func setConfig(c *Config) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	cfg = c
}
