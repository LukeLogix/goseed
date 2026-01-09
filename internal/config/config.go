package config

import "sync"

// Config 應用配置結構體
type Config struct {
	App      AppConfig      `json:"App"`
	HTTP     HTTPConfig     `json:"HTTP"`
	Database DatabaseConfig `json:"Database"`
	Redis    RedisConfig    `json:"Redis"`
	JWT      JWTConfig      `json:"JWT"`
	OAuth    OAuthConfig    `json:"OAuth"`
}

// AppConfig 應用基礎配置
type AppConfig struct {
	Name     string `json:"Name"`
	Env      string `json:"Env"`
	Debug    bool   `json:"Debug"`
	Timezone string `json:"Timezone"`
}

// HTTPConfig HTTP 服務器配置
type HTTPConfig struct {
	Port         int `json:"Port"`
	ReadTimeout  int `json:"ReadTimeout"`  // 秒
	WriteTimeout int `json:"WriteTimeout"` // 秒
	IdleTimeout  int `json:"IdleTimeout"`  // 秒
}

// DatabaseConfig 數據庫配置（支持讀寫分離）
type DatabaseConfig struct {
	Master  DBConnection   `json:"Master"` // 主庫（寫）
	Slaves  []DBConnection `json:"Slaves"` // 從庫（讀），可配置多個
	DBName  string         `json:"DBName"`
	Enabled bool           `json:"Enabled"`
}

// DBConnection 數據庫連接配置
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

// OAuthConfig OAuth 配置
type OAuthConfig struct {
	Google              OAuthProviderConfig `json:"Google"`
	Line                OAuthProviderConfig `json:"Line"`
	FrontendCallbackURL string              `json:"FrontendCallbackURL"` // e.g., "https://app.example.com/oauth/callback"
}

// OAuthProviderConfig OAuth 提供商配置
type OAuthProviderConfig struct {
	ClientID     string `json:"ClientID"`
	ClientSecret string `json:"ClientSecret"`
	RedirectURL  string `json:"RedirectURL"` // Backend callback URL
	Enabled      bool   `json:"Enabled"`
}

// 全局配置（支持熱更新的並發安全讀取）
var (
	cfg   *Config
	cfgMu sync.RWMutex
)

// GetConfig 獲取當前配置（並發安全）
func GetConfig() *Config {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	return cfg
}

// setConfig 設置配置（內部使用）
func setConfig(c *Config) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	cfg = c
}
