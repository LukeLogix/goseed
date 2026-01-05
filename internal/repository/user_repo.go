package repository

import (
	"context"

	"gorm.io/gorm"

	"winner-spider/internal/model"
)

// UserRepoer defines the interface for user repository operations
type UserRepoer interface {
	BaseRepoer[model.User]
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByEmailOrUsername(ctx context.Context, identifier string) (*model.User, error)
	FindActiveUsers(ctx context.Context, page, pageSize int) ([]*model.User, int64, error)
	UpdateLastLogin(ctx context.Context, userID uint64) error
	UpdateStatus(ctx context.Context, userID uint64, status model.UserStatus) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
}

// UserRepo implements UserRepoer
type UserRepo struct {
	*BaseRepo[model.User]
}

// NewUserRepo creates a new user repository
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		BaseRepo: NewBaseRepo[model.User](db),
	}
}

// FindByEmail retrieves a user by email
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.DB().WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUsername retrieves a user by username
func (r *UserRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.DB().WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmailOrUsername retrieves a user by email or username
func (r *UserRepo) FindByEmailOrUsername(ctx context.Context, identifier string) (*model.User, error) {
	var user model.User
	err := r.DB().WithContext(ctx).
		Where("email = ? OR username = ?", identifier, identifier).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindActiveUsers retrieves paginated active users
func (r *UserRepo) FindActiveUsers(ctx context.Context, page, pageSize int) ([]*model.User, int64, error) {
	var users []*model.User
	var total int64

	db := r.DB().WithContext(ctx).Where("status = ?", model.UserStatusActive)

	if err := db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// UpdateLastLogin updates the last login timestamp
func (r *UserRepo) UpdateLastLogin(ctx context.Context, userID uint64) error {
	return r.DB().WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", userID).
		Update("last_login_at", gorm.Expr("NOW()")).Error
}

// UpdateStatus updates the user status
func (r *UserRepo) UpdateStatus(ctx context.Context, userID uint64, status model.UserStatus) error {
	return r.DB().WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", userID).
		Update("status", status).Error
}

// ExistsByEmail checks if a user with the given email exists
func (r *UserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := r.DB().WithContext(ctx).
		Model(&model.User{}).
		Where("email = ?", email).
		Count(&count).Error
	return count > 0, err
}

// ExistsByUsername checks if a user with the given username exists
func (r *UserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var count int64
	err := r.DB().WithContext(ctx).
		Model(&model.User{}).
		Where("username = ?", username).
		Count(&count).Error
	return count > 0, err
}

// FindWithOAuthAccounts retrieves a user with their OAuth accounts
func (r *UserRepo) FindWithOAuthAccounts(ctx context.Context, userID uint64) (*model.User, error) {
	var user model.User
	err := r.DB().WithContext(ctx).
		Preload("OAuthAccounts").
		First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
