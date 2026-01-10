# Change: Add OAuth Login (Google & Line) and Frontend Auth Forms

## Why

用户需要使用 Google 和 Line 进行社交登录，以及传统的邮箱/密码注册登录。后端已有 User 和 OAuthAccount 模型基础设施，但缺少 OAuth 服务实现。前端已有基础框架，但登录页面尚未功能化。

## What Changes

### Backend (Go)

- **NEW**: OAuth 配置结构 (`OAuthConfig` in `config.go`)
- **NEW**: OAuth 包 (`internal/pkg/oauth/`) - 提供者接口、Google/Line 实现、State 管理
- **NEW**: OAuth Service (`internal/service/oauth_service.go`)
- **NEW**: OAuth Controller (`internal/controller/oauth_controller.go`)
- **NEW**: OAuth DTO (`internal/dto/oauth.go`)
- **MODIFIED**: Router 添加 OAuth 路由
- **MODIFIED**: Error 定义添加 OAuth 错误码 (5xxx)
- **MODIFIED**: fx Module 注册新服务

### Frontend (Vue 3)

- **NEW**: 类型定义 (`src/types/auth.ts`)
- **NEW**: Auth API 服务 (`src/api/auth.ts`)
- **NEW**: 注册页面 (`src/views/Register.vue`)
- **NEW**: OAuth 回调页面 (`src/views/OAuthCallback.vue`)
- **MODIFIED**: 登录页面添加表单 (`src/views/Login.vue`)
- **MODIFIED**: User Store 增强 token 管理 (`src/stores/user.ts`)
- **MODIFIED**: Router 添加新路由

## Technical Approach

### OAuth Flow (Backend → Frontend SPA)

1. 前端重定向到 `GET /api/v1/oauth/:provider/authorize`
2. 后端生成 state 存入 Redis，重定向到 OAuth 提供商
3. 用户授权后，提供商回调到 `GET /api/v1/oauth/:provider/callback`
4. 后端验证 state、交换 code、获取用户信息、创建/查找用户、生成 JWT
5. 后端重定向到前端 `https://app.example.com/oauth/callback#access_token=xxx&refresh_token=yyy`
6. 前端从 URL fragment 读取 token 并存储

### Library Choices

- **Backend OAuth**: `golang.org/x/oauth2` (官方库，轻量级，显式控制)
- **Frontend**: 无需额外库 (原生 redirect + URLSearchParams)

## Impact

- Affected specs: `oauth-authentication` (new), `frontend-auth` (new)
- Affected code:
  - Backend: `internal/config/`, `internal/pkg/oauth/`, `internal/service/`, `internal/controller/`, `internal/dto/`, `internal/router/`
  - Frontend: `src/types/`, `src/api/`, `src/views/`, `src/stores/`, `src/router/`
- New dependencies: `golang.org/x/oauth2`
