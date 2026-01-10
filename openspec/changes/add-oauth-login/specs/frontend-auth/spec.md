## ADDED Requirements

### Requirement: User Registration Form

前端 SHALL 提供用户注册表单，包含必要字段和验证。

#### Scenario: Successful registration
- **GIVEN** 用户在注册页面
- **WHEN** 填写有效的 email、password、confirm password
- **AND** 点击提交
- **THEN** 调用后端注册 API
- **AND** 成功后自动登录并跳转到首页

#### Scenario: Password mismatch validation
- **WHEN** password 和 confirm password 不一致
- **THEN** 显示错误提示 "Passwords do not match"

#### Scenario: Email already registered
- **WHEN** 提交的 email 已被注册
- **THEN** 显示后端返回的错误信息

---

### Requirement: User Login Form

前端 SHALL 提供邮箱/密码登录表单。

#### Scenario: Successful login
- **GIVEN** 用户在登录页面
- **WHEN** 填写有效的 identifier（email 或 username）和 password
- **AND** 点击登录
- **THEN** 调用后端登录 API
- **AND** 成功后存储 token 并跳转到首页

#### Scenario: Invalid credentials
- **WHEN** 登录凭据无效
- **THEN** 显示错误提示

---

### Requirement: OAuth Login Buttons

前端登录页面 SHALL 显示 OAuth 登录按钮。

#### Scenario: Click Google login
- **WHEN** 用户点击 "Login with Google" 按钮
- **THEN** 重定向到 `/api/v1/oauth/google/authorize`

#### Scenario: Click Line login
- **WHEN** 用户点击 "Login with Line" 按钮
- **THEN** 重定向到 `/api/v1/oauth/line/authorize`

---

### Requirement: OAuth Callback Handling

前端 SHALL 处理 OAuth 回调并提取 token。

#### Scenario: Successful OAuth callback
- **WHEN** 用户被重定向到 `/oauth/callback#access_token=xxx&refresh_token=yyy`
- **THEN** 从 URL fragment 提取 token
- **AND** 存储到 localStorage 和 Pinia store
- **AND** 获取当前用户信息
- **AND** 跳转到首页

#### Scenario: OAuth callback with error
- **WHEN** 用户被重定向到 `/oauth/callback#error=xxx&error_description=yyy`
- **THEN** 显示错误信息
- **AND** 提供返回登录页面的链接

---

### Requirement: Token Storage and Management

前端 SHALL 安全存储和管理 JWT token。

#### Scenario: Store tokens after login
- **WHEN** 登录（邮箱或 OAuth）成功
- **THEN** 存储 access_token 和 refresh_token 到 localStorage
- **AND** 更新 Pinia user store

#### Scenario: Attach token to API requests
- **WHEN** 发起需要认证的 API 请求
- **THEN** 自动在 Authorization header 添加 Bearer token

#### Scenario: Handle 401 response
- **WHEN** API 返回 401 Unauthorized
- **THEN** 清除存储的 token
- **AND** 重定向到登录页面

---

### Requirement: Navigation Guards

前端路由 SHALL 保护需要认证的页面。

#### Scenario: Access protected route without login
- **WHEN** 未登录用户访问需要认证的路由
- **THEN** 重定向到登录页面

#### Scenario: Access login/register when already logged in
- **WHEN** 已登录用户访问登录或注册页面
- **THEN** 重定向到首页
