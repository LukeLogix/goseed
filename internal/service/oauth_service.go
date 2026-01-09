package service

import (
	"context"
	"time"

	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"gorm.io/gorm"

	"winner-spider/internal/config"
	"winner-spider/internal/dto"
	"winner-spider/internal/model"
	"winner-spider/internal/pkg/errors"
	"winner-spider/internal/pkg/jwt"
	oauthpkg "winner-spider/internal/pkg/oauth"
	"winner-spider/internal/repository"
)

// OAuthServicer defines the interface for OAuth operations
type OAuthServicer interface {
	GetAuthURL(ctx context.Context, provider model.OAuthProvider) (string, error)
	HandleCallback(ctx context.Context, provider model.OAuthProvider, code, state string) (*dto.OAuthLoginResponse, error)
	LinkAccount(ctx context.Context, userID uint64, provider model.OAuthProvider, code, state string) error
	UnlinkAccount(ctx context.Context, userID uint64, provider model.OAuthProvider) error
	GetLinkedAccounts(ctx context.Context, userID uint64) (*dto.OAuthAccountsResponse, error)
}

// OAuthService handles OAuth authentication logic
type OAuthService struct {
	registry     *oauthpkg.ProviderRegistry
	stateManager *oauthpkg.StateManager
	userRepo     *repository.UserRepo
	oauthRepo    *repository.OAuthAccountRepo
	db           *gorm.DB
	logger       *zap.Logger
}

// NewOAuthService creates a new OAuthService
func NewOAuthService(
	registry *oauthpkg.ProviderRegistry,
	stateManager *oauthpkg.StateManager,
	userRepo *repository.UserRepo,
	oauthRepo *repository.OAuthAccountRepo,
	db *gorm.DB,
	logger *zap.Logger,
) *OAuthService {
	return &OAuthService{
		registry:     registry,
		stateManager: stateManager,
		userRepo:     userRepo,
		oauthRepo:    oauthRepo,
		db:           db,
		logger:       logger.Named("oauth"),
	}
}

// GetAuthURL generates an OAuth authorization URL for the given provider
func (s *OAuthService) GetAuthURL(ctx context.Context, provider model.OAuthProvider) (string, error) {
	// Get provider
	p, ok := s.registry.Get(provider)
	if !ok {
		return "", errors.ErrOAuthProviderNotSupported
	}

	// Check if provider is enabled in config
	cfg := config.GetConfig()
	if !s.isProviderEnabled(cfg, provider) {
		return "", errors.ErrOAuthProviderDisabled
	}

	// Generate state
	state, err := s.stateManager.Generate(ctx, provider)
	if err != nil {
		s.logger.Error("failed to generate OAuth state", zap.Error(err))
		return "", errors.ErrInternalServer.WithError(err)
	}

	// Get auth URL
	authURL := p.GetAuthURL(state)
	return authURL, nil
}

// HandleCallback processes the OAuth callback and returns tokens
func (s *OAuthService) HandleCallback(ctx context.Context, provider model.OAuthProvider, code, state string) (*dto.OAuthLoginResponse, error) {
	// Validate state
	storedProvider, err := s.stateManager.Validate(ctx, state)
	if err != nil {
		s.logger.Warn("OAuth state validation failed", zap.Error(err))
		return nil, errors.ErrOAuthStateExpired
	}

	// Verify provider matches
	if storedProvider != provider {
		s.logger.Warn("OAuth provider mismatch",
			zap.String("expected", string(storedProvider)),
			zap.String("actual", string(provider)),
		)
		return nil, errors.ErrOAuthStateMismatch
	}

	// Get provider
	p, ok := s.registry.Get(provider)
	if !ok {
		return nil, errors.ErrOAuthProviderNotSupported
	}

	// Exchange code for token
	token, err := p.ExchangeCode(ctx, code)
	if err != nil {
		s.logger.Error("failed to exchange OAuth code", zap.Error(err))
		return nil, errors.ErrOAuthCodeExchange.WithError(err)
	}

	// Get user info
	userInfo, err := p.GetUserInfo(ctx, token)
	if err != nil {
		s.logger.Error("failed to get OAuth user info", zap.Error(err))
		return nil, errors.ErrOAuthUserInfo.WithError(err)
	}

	// Find or create user
	user, isNewUser, err := s.findOrCreateUser(ctx, provider, userInfo, token)
	if err != nil {
		return nil, err
	}

	// Generate JWT tokens
	tokenPair, err := jwt.GenerateTokenPair(user.ID)
	if err != nil {
		s.logger.Error("failed to generate tokens", zap.Error(err))
		return nil, errors.ErrInternalServer.WithError(err)
	}

	s.logger.Info("OAuth login successful",
		zap.Uint64("userId", user.ID),
		zap.String("provider", string(provider)),
		zap.Bool("isNewUser", isNewUser),
	)

	return &dto.OAuthLoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		TokenType:    tokenPair.TokenType,
		User:         toUserResponse(user),
		IsNewUser:    isNewUser,
	}, nil
}

// LinkAccount links an OAuth account to an existing user
func (s *OAuthService) LinkAccount(ctx context.Context, userID uint64, provider model.OAuthProvider, code, state string) error {
	// Validate state
	storedProvider, err := s.stateManager.Validate(ctx, state)
	if err != nil {
		return errors.ErrOAuthStateExpired
	}

	if storedProvider != provider {
		return errors.ErrOAuthStateMismatch
	}

	// Get provider
	p, ok := s.registry.Get(provider)
	if !ok {
		return errors.ErrOAuthProviderNotSupported
	}

	// Exchange code for token
	token, err := p.ExchangeCode(ctx, code)
	if err != nil {
		s.logger.Error("failed to exchange OAuth code for linking", zap.Error(err))
		return errors.ErrOAuthCodeExchange.WithError(err)
	}

	// Get user info
	userInfo, err := p.GetUserInfo(ctx, token)
	if err != nil {
		s.logger.Error("failed to get OAuth user info for linking", zap.Error(err))
		return errors.ErrOAuthUserInfo.WithError(err)
	}

	// Check if OAuth account already exists
	existingAccount, err := s.oauthRepo.FindByProviderAndUserID(ctx, provider, userInfo.ID)
	if err == nil && existingAccount != nil {
		if existingAccount.UserID != userID {
			return errors.ErrOAuthAccountAlreadyLinked
		}
		// Already linked to this user, just update tokens
		return s.updateOAuthAccount(ctx, existingAccount, userInfo, token)
	}

	// Create new OAuth account link
	oauthAccount := &model.OAuthAccount{
		UserID:         userID,
		Provider:       provider,
		ProviderUserID: userInfo.ID,
		ProviderEmail:  stringPtr(userInfo.Email),
		ProviderName:   stringPtr(userInfo.Name),
		ProviderAvatar: stringPtr(userInfo.AvatarURL),
		ProviderDataRaw: userInfo.Raw,
	}

	if token.AccessToken != "" {
		oauthAccount.AccessToken = &token.AccessToken
	}
	if token.RefreshToken != "" {
		oauthAccount.RefreshToken = &token.RefreshToken
	}
	if !token.Expiry.IsZero() {
		oauthAccount.TokenExpiresAt = &token.Expiry
	}

	if err := s.oauthRepo.Create(ctx, oauthAccount); err != nil {
		s.logger.Error("failed to create OAuth account link", zap.Error(err))
		return errors.ErrDBQuery.WithError(err)
	}

	s.logger.Info("OAuth account linked",
		zap.Uint64("userId", userID),
		zap.String("provider", string(provider)),
	)

	return nil
}

// UnlinkAccount removes an OAuth account from a user
func (s *OAuthService) UnlinkAccount(ctx context.Context, userID uint64, provider model.OAuthProvider) error {
	// Check if account exists
	accounts, err := s.oauthRepo.FindByUserID(ctx, userID)
	if err != nil {
		return errors.ErrDBQuery.WithError(err)
	}

	found := false
	for _, acc := range accounts {
		if acc.Provider == provider {
			found = true
			break
		}
	}

	if !found {
		return errors.ErrOAuthAccountNotFound
	}

	// Delete the OAuth account
	if err := s.oauthRepo.DeleteByUserAndProvider(ctx, userID, provider); err != nil {
		s.logger.Error("failed to unlink OAuth account", zap.Error(err))
		return errors.ErrDBQuery.WithError(err)
	}

	s.logger.Info("OAuth account unlinked",
		zap.Uint64("userId", userID),
		zap.String("provider", string(provider)),
	)

	return nil
}

// GetLinkedAccounts returns all OAuth accounts linked to a user
func (s *OAuthService) GetLinkedAccounts(ctx context.Context, userID uint64) (*dto.OAuthAccountsResponse, error) {
	accounts, err := s.oauthRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, errors.ErrDBQuery.WithError(err)
	}

	response := &dto.OAuthAccountsResponse{
		Accounts: make([]*dto.OAuthAccountResponse, 0, len(accounts)),
	}

	for _, acc := range accounts {
		response.Accounts = append(response.Accounts, &dto.OAuthAccountResponse{
			Provider:       string(acc.Provider),
			ProviderEmail:  acc.ProviderEmail,
			ProviderName:   acc.ProviderName,
			ProviderAvatar: acc.ProviderAvatar,
			LinkedAt:       acc.CreatedAt,
		})
	}

	return response, nil
}

// findOrCreateUser finds an existing user by OAuth account or creates a new one
func (s *OAuthService) findOrCreateUser(ctx context.Context, provider model.OAuthProvider, userInfo *oauthpkg.UserInfo, token *oauth2.Token) (*model.User, bool, error) {
	// Try to find existing OAuth account
	existingAccount, err := s.oauthRepo.FindByProviderAndUserID(ctx, provider, userInfo.ID)
	if err == nil && existingAccount != nil {
		// Found existing account, get user and update tokens
		user, err := s.userRepo.FindByID(ctx, existingAccount.UserID)
		if err != nil {
			s.logger.Error("failed to find user for OAuth account", zap.Error(err))
			return nil, false, errors.ErrDBQuery.WithError(err)
		}

		// Update OAuth account tokens
		if err := s.updateOAuthAccount(ctx, existingAccount, userInfo, token); err != nil {
			s.logger.Warn("failed to update OAuth account tokens", zap.Error(err))
		}

		// Update last login time
		now := time.Now()
		user.LastLoginAt = &now
		if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
			s.logger.Warn("failed to update last login time", zap.Error(err))
		}

		return user, false, nil
	}

	// No existing OAuth account, create new user
	user := &model.User{
		DisplayName: stringPtr(userInfo.Name),
		AvatarURL:   stringPtr(userInfo.AvatarURL),
		Status:      model.UserStatusActive,
	}

	if userInfo.Email != "" {
		user.Email = &userInfo.Email
	}

	// Create user in transaction
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create user
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// Create OAuth account
		oauthAccount := &model.OAuthAccount{
			UserID:          user.ID,
			Provider:        provider,
			ProviderUserID:  userInfo.ID,
			ProviderEmail:   stringPtr(userInfo.Email),
			ProviderName:    stringPtr(userInfo.Name),
			ProviderAvatar:  stringPtr(userInfo.AvatarURL),
			ProviderDataRaw: userInfo.Raw,
		}

		if token.AccessToken != "" {
			oauthAccount.AccessToken = &token.AccessToken
		}
		if token.RefreshToken != "" {
			oauthAccount.RefreshToken = &token.RefreshToken
		}
		if !token.Expiry.IsZero() {
			oauthAccount.TokenExpiresAt = &token.Expiry
		}

		return tx.Create(oauthAccount).Error
	})

	if err != nil {
		s.logger.Error("failed to create user from OAuth", zap.Error(err))
		return nil, false, errors.ErrDBQuery.WithError(err)
	}

	return user, true, nil
}

// updateOAuthAccount updates an existing OAuth account with new info and tokens
func (s *OAuthService) updateOAuthAccount(ctx context.Context, account *model.OAuthAccount, userInfo *oauthpkg.UserInfo, token *oauth2.Token) error {
	updates := map[string]interface{}{
		"provider_email":  userInfo.Email,
		"provider_name":   userInfo.Name,
		"provider_avatar": userInfo.AvatarURL,
		"provider_data":   userInfo.Raw,
	}

	if token.AccessToken != "" {
		updates["access_token"] = token.AccessToken
	}
	if token.RefreshToken != "" {
		updates["refresh_token"] = token.RefreshToken
	}
	if !token.Expiry.IsZero() {
		updates["token_expires_at"] = token.Expiry
	}

	return s.db.WithContext(ctx).Model(account).Updates(updates).Error
}

// isProviderEnabled checks if an OAuth provider is enabled in config
func (s *OAuthService) isProviderEnabled(cfg *config.Config, provider model.OAuthProvider) bool {
	switch provider {
	case model.OAuthProviderGoogle:
		return cfg.OAuth.Google.Enabled
	case model.OAuthProviderLine:
		return cfg.OAuth.Line.Enabled
	default:
		return false
	}
}

// stringPtr returns a pointer to a string, or nil if empty
func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

