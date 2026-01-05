package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/redis/go-redis/v9"

	"winner-spider/internal/config"
	"winner-spider/internal/database"
	"winner-spider/internal/dto"
)

// HealthService 提供健康檢查功能
type HealthService struct {
	cfg *config.Config
}

// NewHealthService 創建新的 HealthService
func NewHealthService(cfg *config.Config) *HealthService {
	return &HealthService{
		cfg: cfg,
	}
}

// Check 對所有依賴執行健康檢查
func (s *HealthService) Check() *dto.HealthResponse {
	response := &dto.HealthResponse{
		Status:   "ok",
		Version:  "1.0.0",
		Database: true,
		Redis:    true,
	}

	// 檢查數據庫
	if s.cfg.Database.Enabled {
		response.Database = s.checkDatabase()
	}

	// 檢查 Redis
	if s.cfg.Redis.Enabled {
		response.Redis = s.checkRedis()
	}

	// 設置總體狀態
	if !response.Database || !response.Redis {
		response.Status = "degraded"
	}

	return response
}

func (s *HealthService) checkDatabase() bool {
	db, err := sql.Open("mysql", database.GetMasterDSN())
	if err != nil {
		return false
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return db.PingContext(ctx) == nil
}

func (s *HealthService) checkRedis() bool {
	client := redis.NewClient(&redis.Options{
		Addr:     s.cfg.Redis.Host + ":" + itoa(s.cfg.Redis.Port),
		Password: s.cfg.Redis.Password,
		DB:       s.cfg.Redis.DB,
	})
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.Ping(ctx).Err() == nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}
