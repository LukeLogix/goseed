# Design: OAuth Login Implementation

## Context

项目需要支持 Google 和 Line 的 OAuth 登录。后端为 Go (Gin/GORM/uber-fx)，前端为 Vue 3 SPA，前后端分离部署。

### Constraints

- 前后端分离：OAuth callback 需要将 token 传递给 SPA
- 现有基础设施：已有 User、OAuthAccount 模型和 Repository
- 安全要求：防止 CSRF、token 安全传递

## Goals / Non-Goals

### Goals

- 实现 Google 和 Line OAuth 登录
- 支持 OAuth 账号与现有用户账号绑定/解绑
- 提供邮箱/密码注册和登录表单
- 保持代码简洁，使用成熟库

### Non-Goals

- 不实现其他 OAuth 提供商（可扩展设计）
- 不实现 Account Linking UI（仅 API）
- 不实现密码重置邮件功能（后续迭代）

## Decisions

### Decision 1: OAuth Library

**选择**: `golang.org/x/oauth2`

**备选方案**:
- `markbates/goth`: 多提供商支持，但抽象层重，控制度低
- 手写 HTTP 调用：灵活但重复劳动多

**原因**:
- Google 官方维护，稳定可靠
- 轻量级，只做一件事
- 显式代码流程，易于调试

### Decision 2: State Parameter Storage

**选择**: Redis with TTL (10 minutes)

**原因**:
- 已有 Redis 基础设施
- TTL 自动过期，无需清理
- 支持分布式部署

**实现**:
```go
key: "oauth:state:{uuid}"
value: "{provider}"
ttl: 10 minutes
```

### Decision 3: Token Delivery to SPA

**选择**: URL Fragment Redirect

**流程**:
1. Backend callback: `/api/v1/oauth/google/callback?code=xxx&state=yyy`
2. Backend 处理成功后重定向: `https://app.example.com/oauth/callback#access_token=xxx&refresh_token=yyy`
3. Frontend 从 `window.location.hash` 读取 token

**原因**:
- URL fragment (#) 不会发送到服务器，相对安全
- 简单实现，无需额外存储
- 广泛使用的 OAuth Implicit Flow 变体

**备选方案**:
- Authorization Code Flow with PKCE: 更安全但复杂，需要前端发起 code exchange
- Server-side session: 需要共享 session，增加复杂度

### Decision 4: OAuth Account Handling

**新用户 (OAuth 账号首次登录)**:
1. 创建新 User（使用 OAuth 提供的 email/name/avatar）
2. 创建 OAuthAccount 关联
3. 返回 JWT token

**已绑定用户 (OAuth 账号已存在)**:
1. 通过 ProviderUserID 查找 OAuthAccount
2. 获取关联的 User
3. 更新 OAuthAccount 的 token 信息
4. 返回 JWT token

**绑定已有账号 (用户登录后绑定 OAuth)**:
1. 验证当前用户 JWT
2. 检查 OAuth 账号是否已绑定其他用户
3. 创建 OAuthAccount 关联到当前用户

### Decision 5: Provider Interface

```go
type Provider interface {
    Name() model.OAuthProvider
    GetAuthURL(state string) string
    ExchangeCode(ctx context.Context, code string) (*oauth2.Token, error)
    GetUserInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error)
}

type UserInfo struct {
    ID        string                 // Provider's user ID
    Email     string                 // May be empty
    Name      string
    AvatarURL string
    Raw       map[string]interface{} // Original response
}
```

**原因**:
- 统一接口，易于添加新提供商
- 可测试，可 mock
- 清晰分离关注点

## Risks / Trade-offs

### Risk 1: Token in URL Fragment

**风险**: URL 可能被记录在浏览器历史、书签

**缓解**:
- 前端处理完立即 `history.replaceState` 清除 URL
- Token 短期有效 (access_token: 1h, refresh_token: 7d)

### Risk 2: OAuth Provider API Changes

**风险**: Google/Line 可能更改 API

**缓解**:
- 使用官方 OAuth2 库
- 隔离 Provider 实现，易于更新

### Risk 3: Email Conflicts

**风险**: OAuth 用户 email 与已注册用户冲突

**缓解策略**:
- 首次 OAuth 登录时，如果 email 已存在:
  - 提示用户登录已有账号后绑定 OAuth
  - 不自动合并账号（安全考虑）

## Migration Plan

无需数据库迁移：
- `users` 表已存在
- `oauth_accounts` 表已存在

配置迁移：
1. 在 Google Cloud Console 创建 OAuth 凭据
2. 在 Line Developers Console 创建 Login Channel
3. 更新 etcd/config 添加 OAuth 配置

## Open Questions

1. ~~是否需要支持账号合并？~~ → 不需要，安全风险高
2. ~~Line email 权限需要审核，是否等审核通过？~~ → 先实现，email 为可选字段
