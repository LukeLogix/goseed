package service

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"winner-spider/internal/dto"
	"winner-spider/internal/model"
	"winner-spider/internal/pkg/errors"
	"winner-spider/internal/pkg/jwt"
	"winner-spider/internal/pkg/password"
	"winner-spider/internal/pkg/token"
	"winner-spider/internal/repository"
)

// AuthServicer defines the interface for authentication operations
type AuthServicer interface {
	Register(ctx context.Context, req *dto.CreateUserRequest) (*dto.LoginResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	Logout(ctx context.Context, accessToken string) error
	RefreshToken(ctx context.Context, refreshToken string) (*dto.LoginResponse, error)
	GetCurrentUser(ctx context.Context, userID uint64) (*dto.UserResponse, error)
}

// AuthService handles authentication logic
type AuthService struct {
	userRepo  *repository.UserRepo
	blacklist *token.Blacklist
	db        *gorm.DB
	logger    *zap.Logger
}

// NewAuthService creates a new AuthService
func NewAuthService(userRepo *repository.UserRepo, blacklist *token.Blacklist, db *gorm.DB, logger *zap.Logger) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		blacklist: blacklist,
		db:        db,
		logger:    logger.Named("auth"),
	}
}

// Register creates a new user account
func (s *AuthService) Register(ctx context.Context, req *dto.CreateUserRequest) (*dto.LoginResponse, error) {
	// Check if email already exists
	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		s.logger.Error("failed to check email existence", zap.Error(err))
		return nil, errors.ErrDBQuery.WithError(err)
	}
	if exists {
		return nil, errors.ErrUserAlreadyExists.WithMessage("email already registered")
	}

	// Check if username already exists (if provided)
	if req.Username != "" {
		exists, err = s.userRepo.ExistsByUsername(ctx, req.Username)
		if err != nil {
			s.logger.Error("failed to check username existence", zap.Error(err))
			return nil, errors.ErrDBQuery.WithError(err)
		}
		if exists {
			return nil, errors.ErrUserAlreadyExists.WithMessage("username already taken")
		}
	}

	// Hash password
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		s.logger.Error("failed to hash password", zap.Error(err))
		return nil, errors.ErrInternalServer.WithError(err)
	}

	// Create user
	user := &model.User{
		Email:        &req.Email,
		PasswordHash: &hashedPassword,
		Status:       model.UserStatusActive,
	}

	if req.Username != "" {
		user.Username = &req.Username
	}
	if req.DisplayName != "" {
		user.DisplayName = &req.DisplayName
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return nil, errors.ErrDBQuery.WithError(err)
	}

	s.logger.Info("user registered successfully",
		zap.Uint64("userId", user.ID),
		zap.Stringp("email", user.Email),
	)

	// Generate tokens
	return s.generateLoginResponse(user)
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	// Find user by email or username
	user, err := s.userRepo.FindByEmailOrUsername(ctx, req.Identifier)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrUserNotFound
		}
		s.logger.Error("failed to find user", zap.Error(err))
		return nil, errors.ErrDBQuery.WithError(err)
	}

	// Check if user is active
	if !user.IsActive() {
		if user.IsDisabled() {
			return nil, errors.ErrUserDisabled
		}
		return nil, errors.ErrEmailNotVerified
	}

	// Verify password
	if user.PasswordHash == nil || !password.Verify(req.Password, *user.PasswordHash) {
		return nil, errors.ErrInvalidPassword
	}

	// Update last login time
	now := time.Now()
	user.LastLoginAt = &now
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		s.logger.Warn("failed to update last login time", zap.Error(err))
	}

	s.logger.Info("user logged in successfully",
		zap.Uint64("userId", user.ID),
		zap.Stringp("email", user.Email),
	)

	return s.generateLoginResponse(user)
}

// Logout invalidates the access token by adding it to the blacklist
func (s *AuthService) Logout(ctx context.Context, accessToken string) error {
	// Validate and get claims to determine TTL
	claims, err := jwt.ValidateAccessToken(accessToken)
	if err != nil {
		// Token is already invalid, consider logout successful
		return nil
	}

	// Calculate remaining TTL
	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		// Token already expired
		return nil
	}

	// Add to blacklist
	if err := s.blacklist.Add(ctx, accessToken, ttl); err != nil {
		s.logger.Error("failed to blacklist token", zap.Error(err))
		return errors.ErrInternalServer.WithError(err)
	}

	s.logger.Info("user logged out", zap.Uint64("userId", claims.UserID))
	return nil
}

// IsTokenBlacklisted checks if a token is blacklisted
func (s *AuthService) IsTokenBlacklisted(ctx context.Context, token string) bool {
	return s.blacklist.IsBlacklisted(ctx, token)
}

// RefreshToken generates new tokens from a valid refresh token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*dto.LoginResponse, error) {
	// Validate refresh token
	claims, err := jwt.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, err.(*errors.AppError)
	}

	// Get user
	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrUserNotFound
		}
		return nil, errors.ErrDBQuery.WithError(err)
	}

	// Check if user is still active
	if !user.IsActive() {
		return nil, errors.ErrUserDisabled
	}

	return s.generateLoginResponse(user)
}

// GetCurrentUser returns the current user information
func (s *AuthService) GetCurrentUser(ctx context.Context, userID uint64) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrUserNotFound
		}
		return nil, errors.ErrDBQuery.WithError(err)
	}

	return toUserResponse(user), nil
}

// generateLoginResponse creates a login response with tokens
func (s *AuthService) generateLoginResponse(user *model.User) (*dto.LoginResponse, error) {
	tokenPair, err := jwt.GenerateTokenPair(user.ID)
	if err != nil {
		s.logger.Error("failed to generate tokens", zap.Error(err))
		return nil, errors.ErrInternalServer.WithError(err)
	}

	return &dto.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		TokenType:    tokenPair.TokenType,
		User:         toUserResponse(user),
	}, nil
}

// toUserResponse converts a User model to UserResponse DTO
func toUserResponse(user *model.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:              user.ID,
		Username:        user.Username,
		Email:           user.Email,
		DisplayName:     user.DisplayName,
		AvatarURL:       user.AvatarURL,
		Status:          uint8(user.Status),
		EmailVerifiedAt: user.EmailVerifiedAt,
		LastLoginAt:     user.LastLoginAt,
		CreatedAt:       user.CreatedAt,
	}
}
