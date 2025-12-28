package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"winner-spider/internal/config"
)

// GetRedisClient 返回 Redis 客户端
func GetRedisClient() *redis.Client {
	cfg := config.GetConfig()
	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
}

func pingRedis() error {
	client := GetRedisClient()
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.Ping(ctx).Err()
}
