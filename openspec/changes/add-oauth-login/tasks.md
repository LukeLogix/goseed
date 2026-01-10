# Tasks: Add OAuth Login

## 1. Backend - Configuration & Foundation

- [x] 1.1 Add `OAuthConfig` and `OAuthProviderConfig` structs to `internal/config/config.go`
- [x] 1.2 Add OAuth error definitions (5xxx) to `internal/pkg/errors/errors.go`
- [x] 1.3 Add `golang.org/x/oauth2` dependency to `go.mod`

## 2. Backend - OAuth Package

- [x] 2.1 Create `internal/pkg/oauth/provider.go` - Provider interface and UserInfo struct
- [x] 2.2 Create `internal/pkg/oauth/state.go` - State management with Redis (generate, validate, delete)
- [x] 2.3 Create `internal/pkg/oauth/google.go` - Google OAuth implementation
- [x] 2.4 Create `internal/pkg/oauth/line.go` - Line OAuth implementation
- [x] 2.5 Create `internal/pkg/oauth/module.go` - fx module for OAuth providers

## 3. Backend - OAuth DTO

- [x] 3.1 Create `internal/dto/oauth.go` - OAuth request/response DTOs

## 4. Backend - OAuth Service

- [x] 4.1 Create `internal/service/oauth_service.go` with methods:
  - `GetAuthURL(provider)` - Generate authorization URL
  - `HandleCallback(provider, code, state)` - Process OAuth callback
  - `LinkAccount(userID, provider, code, state)` - Link OAuth to existing user
  - `UnlinkAccount(userID, provider)` - Remove OAuth link
  - `GetLinkedAccounts(userID)` - List user's OAuth accounts

## 5. Backend - OAuth Controller & Router

- [x] 5.1 Create `internal/controller/oauth_controller.go` with endpoints:
  - `GET /oauth/:provider/authorize` - Redirect to OAuth provider
  - `GET /oauth/:provider/callback` - Handle OAuth callback
  - `POST /oauth/:provider/link` - Link OAuth (requires auth)
  - `DELETE /oauth/:provider/unlink` - Unlink OAuth (requires auth)
  - `GET /oauth/accounts` - List linked accounts (requires auth)
- [x] 5.2 Update `internal/router/router.go` to include OAuth routes
- [x] 5.3 Update `internal/service/module.go` to provide OAuthService
- [x] 5.4 Update `internal/controller/module.go` to provide OAuthController

## 6. Frontend - Types & API

- [x] 6.1 Create `src/types/auth.ts` - Auth-related TypeScript types
- [x] 6.2 Create `src/api/auth.ts` - Auth API service (login, register, logout, me, OAuth URLs)

## 7. Frontend - User Store Enhancement

- [x] 7.1 Update `src/stores/user.ts`:
  - Rename `token` to `accessToken`, add `refreshToken`
  - Add `setTokens(response)` method
  - Add `fetchCurrentUser()` method
  - Update logout to call API

## 8. Frontend - Views

- [x] 8.1 Create `src/views/Register.vue` - Registration form with validation
- [x] 8.2 Create `src/views/OAuthCallback.vue` - Handle OAuth redirect and token extraction
- [x] 8.3 Update `src/views/Login.vue`:
  - Add email/password login form
  - Keep OAuth buttons with proper URLs
  - Add link to register page

## 9. Frontend - Router & API Client

- [x] 9.1 Update `src/router/index.ts` - Add `/register` and `/oauth/callback` routes
- [x] 9.2 Update `src/api/request.ts`:
  - Use `access_token` key
  - Add token refresh logic on 401

## 10. Configuration & Documentation

- [x] 10.1 Update `etcd-env.example.json` with OAuth configuration example
- [x] 10.2 Add Google OAuth setup instructions to README
- [x] 10.3 Add Line OAuth setup instructions to README

## 11. Testing

- [ ] 11.1 Add unit tests for OAuth state management
- [ ] 11.2 Add unit tests for OAuth service
- [ ] 11.3 Add integration tests for OAuth callback flow
