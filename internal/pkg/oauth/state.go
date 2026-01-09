package oauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"winner-spider/internal/model"
)

const (
	// StateKeyPrefix 是 OAuth state 在 Redis 中的鍵前綴
	StateKeyPrefix = "oauth:state:"
	// StateTTL 是 OAuth state 在 Redis 中的存活時間
	StateTTL = 10 * time.Minute
)

// StateManager 處理 OAuth state 參數管理
type StateManager struct {
	redis *redis.Client
}

// NewStateManager 創建新的 StateManager
func NewStateManager(redis *redis.Client) *StateManager {
	return &StateManager{
		redis: redis,
	}
}

// Generate 創建新的 state 參數並存儲到 Redis
// 返回用於 OAuth 授權 URL 的 state 字串
func (m *StateManager) Generate(ctx context.Context, provider model.OAuthProvider) (string, error) {
	// 生成隨機 state
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成隨機 state 失敗: %w", err)
	}
	state := hex.EncodeToString(bytes)

	// 存儲到 Redis，包含提供商資訊
	key := StateKeyPrefix + state
	err := m.redis.Set(ctx, key, string(provider), StateTTL).Err()
	if err != nil {
		return "", fmt.Errorf("存儲 state 到 Redis 失敗: %w", err)
	}

	return state, nil
}

// Validate 檢查 state 是否有效並返回關聯的提供商
// 驗證成功後 state 會被刪除（一次性使用）
func (m *StateManager) Validate(ctx context.Context, state string) (model.OAuthProvider, error) {
	key := StateKeyPrefix + state

	// 使用 GETDEL 原子性地獲取並刪除
	provider, err := m.redis.GetDel(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("state 不存在或已過期")
	}
	if err != nil {
		return "", fmt.Errorf("驗證 state 失敗: %w", err)
	}

	return model.OAuthProvider(provider), nil
}

// Delete 從 Redis 中刪除 state（用於錯誤時的清理）
func (m *StateManager) Delete(ctx context.Context, state string) error {
	key := StateKeyPrefix + state
	return m.redis.Del(ctx, key).Err()
}
