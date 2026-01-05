package repository

import (
	"context"

	"gorm.io/gorm"

	"winner-spider/internal/model"
)

// OAuthAccountRepoer defines the interface for OAuth account repository operations
type OAuthAccountRepoer interface {
	BaseRepoer[model.OAuthAccount]
	FindByProviderAndUserID(ctx context.Context, provider model.OAuthProvider, providerUserID string) (*model.OAuthAccount, error)
	FindByUserID(ctx context.Context, userID uint64) ([]*model.OAuthAccount, error)
	DeleteByUserAndProvider(ctx context.Context, userID uint64, provider model.OAuthProvider) error
	UpdateTokens(ctx context.Context, id uint64, accessToken, refreshToken string) error
}

// OAuthAccountRepo implements OAuthAccountRepoer
type OAuthAccountRepo struct {
	*BaseRepo[model.OAuthAccount]
}

// NewOAuthAccountRepo creates a new OAuth account repository
func NewOAuthAccountRepo(db *gorm.DB) *OAuthAccountRepo {
	return &OAuthAccountRepo{
		BaseRepo: NewBaseRepo[model.OAuthAccount](db),
	}
}

// FindByProviderAndUserID retrieves an OAuth account by provider and provider user ID
func (r *OAuthAccountRepo) FindByProviderAndUserID(ctx context.Context, provider model.OAuthProvider, providerUserID string) (*model.OAuthAccount, error) {
	var account model.OAuthAccount
	err := r.DB().WithContext(ctx).
		Where("provider = ? AND provider_user_id = ?", provider, providerUserID).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// FindByUserID retrieves all OAuth accounts for a user
func (r *OAuthAccountRepo) FindByUserID(ctx context.Context, userID uint64) ([]*model.OAuthAccount, error) {
	var accounts []*model.OAuthAccount
	err := r.DB().WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&accounts).Error
	return accounts, err
}

// DeleteByUserAndProvider deletes an OAuth account for a specific user and provider
func (r *OAuthAccountRepo) DeleteByUserAndProvider(ctx context.Context, userID uint64, provider model.OAuthProvider) error {
	return r.DB().WithContext(ctx).
		Where("user_id = ? AND provider = ?", userID, provider).
		Delete(&model.OAuthAccount{}).Error
}

// UpdateTokens updates the access and refresh tokens
func (r *OAuthAccountRepo) UpdateTokens(ctx context.Context, id uint64, accessToken, refreshToken string) error {
	return r.DB().WithContext(ctx).
		Model(&model.OAuthAccount{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		}).Error
}

// FindWithUser retrieves an OAuth account with its associated user
func (r *OAuthAccountRepo) FindWithUser(ctx context.Context, id uint64) (*model.OAuthAccount, error) {
	var account model.OAuthAccount
	err := r.DB().WithContext(ctx).
		Preload("User").
		First(&account, id).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}
