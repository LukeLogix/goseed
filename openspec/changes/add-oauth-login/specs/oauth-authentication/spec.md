## ADDED Requirements

### Requirement: OAuth Provider Configuration

系统 SHALL 支持通过配置文件配置 OAuth 提供商（Google、Line）的凭据和设置。

#### Scenario: Valid OAuth configuration
- **WHEN** OAuth 配置包含有效的 ClientID、ClientSecret 和 RedirectURL
- **THEN** 系统启动时加载配置并初始化对应的 OAuth Provider

#### Scenario: OAuth provider disabled
- **WHEN** OAuth 提供商配置中 Enabled 为 false
- **THEN** 该提供商的登录端点返回 503 Service Unavailable

---

### Requirement: OAuth Authorization Redirect

系统 SHALL 提供端点将用户重定向到 OAuth 提供商的授权页面。

#### Scenario: Redirect to Google OAuth
- **WHEN** 用户访问 `GET /api/v1/oauth/google/authorize`
- **THEN** 系统生成随机 state 参数存入 Redis（TTL 10分钟）
- **AND** 重定向到 Google OAuth 授权 URL，包含 client_id、redirect_uri、scope、state 参数

#### Scenario: Redirect to Line OAuth
- **WHEN** 用户访问 `GET /api/v1/oauth/line/authorize`
- **THEN** 系统生成随机 state 参数存入 Redis（TTL 10分钟）
- **AND** 重定向到 Line OAuth 授权 URL，包含 client_id、redirect_uri、scope、state 参数

#### Scenario: Unsupported provider
- **WHEN** 用户访问 `GET /api/v1/oauth/unknown/authorize`
- **THEN** 返回错误 5001 "OAuth provider not supported"

---

### Requirement: OAuth Callback Handling

系统 SHALL 处理 OAuth 提供商的回调，验证 state，交换 code 获取 token，并创建或查找用户。

#### Scenario: Successful OAuth login (new user)
- **WHEN** OAuth 回调包含有效的 code 和 state
- **AND** state 在 Redis 中存在且未过期
- **AND** 该 OAuth 账号未关联任何用户
- **THEN** 系统交换 code 获取 access_token
- **AND** 使用 token 获取用户信息（ID、email、name、avatar）
- **AND** 创建新 User 记录（使用 OAuth 提供的信息）
- **AND** 创建 OAuthAccount 记录关联到新用户
- **AND** 生成 JWT token pair
- **AND** 重定向到前端回调 URL，token 在 URL fragment 中

#### Scenario: Successful OAuth login (existing user)
- **WHEN** OAuth 回调包含有效的 code 和 state
- **AND** 该 OAuth 账号已关联用户
- **THEN** 更新 OAuthAccount 的 token 信息
- **AND** 生成 JWT token pair
- **AND** 重定向到前端回调 URL，token 在 URL fragment 中

#### Scenario: Invalid state parameter
- **WHEN** OAuth 回调的 state 参数无效或已过期
- **THEN** 重定向到前端回调 URL，error 在 URL fragment 中

#### Scenario: OAuth code exchange failure
- **WHEN** 与 OAuth 提供商交换 code 失败
- **THEN** 重定向到前端回调 URL，error 在 URL fragment 中

---

### Requirement: OAuth Account Linking

已登录用户 SHALL 能够将 OAuth 账号绑定到其现有账号。

#### Scenario: Link OAuth to current user
- **GIVEN** 用户已登录（有效 JWT）
- **WHEN** 请求 `POST /api/v1/oauth/:provider/link` 包含有效的 code 和 state
- **AND** 该 OAuth 账号未绑定其他用户
- **THEN** 创建 OAuthAccount 记录关联到当前用户
- **AND** 返回成功响应

#### Scenario: OAuth account already linked to another user
- **GIVEN** 用户已登录
- **WHEN** 请求绑定的 OAuth 账号已绑定其他用户
- **THEN** 返回错误 5006 "OAuth account already linked to another user"

---

### Requirement: OAuth Account Unlinking

已登录用户 SHALL 能够解除 OAuth 账号与其账号的绑定。

#### Scenario: Unlink OAuth from current user
- **GIVEN** 用户已登录且有绑定的 OAuth 账号
- **WHEN** 请求 `DELETE /api/v1/oauth/:provider/unlink`
- **THEN** 删除对应的 OAuthAccount 记录
- **AND** 返回成功响应

#### Scenario: OAuth account not found
- **GIVEN** 用户已登录但未绑定指定 OAuth 提供商
- **WHEN** 请求解绑
- **THEN** 返回错误 5007 "OAuth account not found"

---

### Requirement: List Linked OAuth Accounts

已登录用户 SHALL 能够查看其绑定的所有 OAuth 账号。

#### Scenario: List linked accounts
- **GIVEN** 用户已登录
- **WHEN** 请求 `GET /api/v1/oauth/accounts`
- **THEN** 返回用户绑定的所有 OAuth 账号列表（provider、email、name、avatar、linked_at）

---

### Requirement: OAuth Error Codes

系统 SHALL 为 OAuth 相关错误定义专用错误码 (5xxx)。

#### Scenario: OAuth error response format
- **WHEN** OAuth 操作失败
- **THEN** 返回标准 API 响应格式，code 为 5xxx 系列
- **AND** message 描述具体错误原因
