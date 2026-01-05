# 基础框架完善进度

## 步骤 0: 准备工作
- [x] 提交当前进度 (git commit)

## 第一阶段: 核心数据层

### Step 1: Model 层
- [x] 创建 `internal/model/base.go` - 基础模型
- [x] 创建 `internal/model/user.go` - User GORM 模型
- [x] 创建 `internal/model/oauth_account.go` - OAuth 模型
- [x] 创建 `internal/model/module.go` - fx 模块

### Step 2: GORM 集成
- [x] 创建 `internal/database/gorm.go` - GORM 连接管理
- [x] 添加 GORM 依赖到 go.mod
- [x] 实现读写分离 (gorm.io/plugin/dbresolver)
- [x] 连接池配置、慢查询日志

### Step 3: Repository 层
- [x] 创建 `internal/repository/base_repo.go` - 通用 CRUD
- [x] 创建 `internal/repository/user_repo.go` - 用户 Repository
- [x] 创建 `internal/repository/oauth_account_repo.go` - OAuth Repository
- [x] 更新 `internal/repository/module.go`

### Step 4: 请求参数验证
- [x] 创建 `internal/pkg/validator/validator.go`
- [x] 创建 `internal/dto/user.go` 添加 binding 标签
- [x] 集成到 gin engine

## 第二阶段: 认证安全

### Step 5: JWT 工具
- [x] 创建 `internal/pkg/jwt/jwt.go` - Token 生成/验证

### Step 6: 认证中间件
- [x] 创建 `internal/middleware/auth.go`
- [x] Context 存储用户信息

### Step 7: 事务管理
- [x] 创建 `internal/pkg/transaction/transaction.go`
- [x] 与 GORM 集成

## 第三阶段: 测试框架

### Step 8: 测试基础设施
- [x] 添加 testify 依赖
- [x] 创建 `internal/pkg/testutil/testutil.go` - 测试工具函数
- [x] 添加 Makefile 测试命令 (test, test-coverage, test-race)

### Step 9: 示例测试
- [x] `internal/service/health_service_test.go`
- [x] `internal/pkg/jwt/jwt_test.go`
