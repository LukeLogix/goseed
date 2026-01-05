package token

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"winner-spider/internal/config"
)

const (
	// blacklistPrefix is the Redis key prefix for blacklisted tokens
	blacklistPrefix = "token:blacklist:"
)

// Blacklist manages token blacklist using Redis
type Blacklist struct {
	client *redis.Client
	logger *zap.Logger
}

// NewBlacklist creates a new token blacklist manager
func NewBlacklist(logger *zap.Logger) *Blacklist {
	cfg := config.GetConfig()
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return &Blacklist{
		client: client,
		logger: logger.Named("token-blacklist"),
	}
}

// Add adds a token to the blacklist
// ttl should be the remaining time until the token expires
func (b *Blacklist) Add(ctx context.Context, token string, ttl time.Duration) error {
	key := b.tokenKey(token)

	// Store with TTL so it auto-expires when the token would have expired anyway
	err := b.client.Set(ctx, key, "1", ttl).Err()
	if err != nil {
		b.logger.Error("failed to add token to blacklist",
			zap.Error(err),
		)
		return err
	}

	b.logger.Debug("token added to blacklist", zap.Duration("ttl", ttl))
	return nil
}

// IsBlacklisted checks if a token is in the blacklist
func (b *Blacklist) IsBlacklisted(ctx context.Context, token string) bool {
	key := b.tokenKey(token)

	exists, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		b.logger.Error("failed to check token blacklist", zap.Error(err))
		// Fail open: if Redis is down, allow the request
		// You might want to fail closed in high-security environments
		return false
	}

	return exists > 0
}

// tokenKey generates a Redis key for the token
// Uses SHA256 hash to avoid storing the actual token
func (b *Blacklist) tokenKey(token string) string {
	hash := sha256.Sum256([]byte(token))
	return blacklistPrefix + hex.EncodeToString(hash[:])
}

// Close closes the Redis connection
func (b *Blacklist) Close() error {
	return b.client.Close()
}
