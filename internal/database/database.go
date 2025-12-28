package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"winner-spider/internal/config"
)

// GetMasterDSN 返回主库的DSN连接字符串
func GetMasterDSN() string {
	cfg := config.GetConfig()
	db := cfg.Database
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&multiStatements=true",
		db.Master.Username, db.Master.Password,
		db.Master.Host, db.Master.Port, db.DBName)
}

// GetMasterConnection 返回主库连接
func GetMasterConnection() (*sql.DB, error) {
	return sql.Open("mysql", GetMasterDSN())
}

// GetMigrationURL 返回golang-migrate使用的URL格式
func GetMigrationURL() string {
	cfg := config.GetConfig()
	db := cfg.Database
	return fmt.Sprintf("mysql://%s:%s@tcp(%s:%d)/%s?multiStatements=true",
		db.Master.Username, db.Master.Password,
		db.Master.Host, db.Master.Port, db.DBName)
}

// Init 初始化数据库连接并测试
func Init() error {
	cfg := config.GetConfig()

	// 测试 MySQL
	if cfg.Database.Enabled {
		if err := pingMySQL(); err != nil {
			return fmt.Errorf("MySQL: %w", err)
		}
	}

	// 测试 Redis
	if cfg.Redis.Enabled {
		if err := pingRedis(); err != nil {
			return fmt.Errorf("Redis: %w", err)
		}
	}

	return nil
}

func pingMySQL() error {
	db, err := GetMasterConnection()
	if err != nil {
		return err
	}
	defer db.Close()
	return db.Ping()
}
