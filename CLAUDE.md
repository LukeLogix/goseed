<!-- OPENSPEC:START -->
# OpenSpec Instructions

These instructions are for AI assistants working in this project.

Always open `@/openspec/AGENTS.md` when the request:
- Mentions planning or proposals (words like proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or big performance/security work
- Sounds ambiguous and you need the authoritative spec before coding

Use `@/openspec/AGENTS.md` to learn:
- How to create and apply change proposals
- Spec format and conventions
- Project structure and guidelines

Keep this managed block so 'openspec update' can refresh the instructions.

<!-- OPENSPEC:END -->

## Project Overview

**goseed** (Winner Spider) is a Go backend application featuring user authentication, OAuth multi-platform login, database read-write separation, and distributed configuration via ETCD. Built with Go 1.25.5 under the MIT license.

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.25.5 |
| Web Framework | Gin |
| ORM | GORM (MySQL, read-write separation via dbresolver) |
| DI Framework | uber-fx |
| Logging | zap |
| Auth | JWT (golang-jwt/v5), bcrypt |
| OAuth | Google, Line (golang.org/x/oauth2) |
| Cache/Blacklist | Redis (go-redis/v9) |
| Config | ETCD v3, environment variables |
| Testing | testify (assert/mock), net/http/httptest |
| Migrations | golang-migrate (MySQL) |

## Architecture

Strict five-layer architecture:

```
Router → Controller → Service → Repository → Model
```

| Layer | Responsibility | Location |
|-------|---------------|----------|
| Router | Route definitions, middleware binding | `internal/router/` |
| Controller | Request validation, call service, format response | `internal/controller/` |
| Service | Business logic, transactions | `internal/service/` |
| Repository | Data access via GORM, no business logic | `internal/repository/` |
| Model | GORM model definitions | `internal/model/` |

Supporting packages:

| Package | Purpose | Location |
|---------|---------|----------|
| DTO | Request/response data transfer objects | `internal/dto/` |
| Middleware | Auth, CORS, logging, recovery, request ID | `internal/middleware/` |
| Errors | Unified `AppError` type with error codes | `internal/pkg/errors/` |
| Response | Standard JSON response helpers | `internal/pkg/response/` |
| Logger | zap logger setup | `internal/pkg/logger/` |
| JWT | Token generation and validation | `internal/pkg/jwt/` |
| OAuth | Provider implementations (Google, Line) | `internal/pkg/oauth/` |
| Password | bcrypt hashing/verification | `internal/pkg/password/` |
| Token | Redis-based token blacklist | `internal/pkg/token/` |
| Transaction | DB transaction helpers | `internal/pkg/transaction/` |
| Validator | Custom validation rules | `internal/pkg/validator/` |
| TestUtil | Test helper utilities | `internal/pkg/testutil/` |

## Directory Structure

```
goseed/
├── cmd/
│   ├── main.go                    # Application entry point
│   └── migrate/main.go            # Migration URL helper tool
├── internal/
│   ├── app/                       # uber-fx app bootstrap, providers, HTTP server
│   ├── config/                    # Configuration structs, loader, ETCD, defaults
│   ├── controller/                # HTTP controllers + fx module
│   ├── database/                  # GORM (master-slave), Redis setup
│   ├── dto/                       # Request/response structs
│   ├── middleware/                 # Gin middleware
│   ├── model/                     # GORM models + fx module
│   ├── pkg/                       # Shared utility packages (see table above)
│   ├── repository/                # Data access layer + fx module
│   ├── router/                    # Route registration
│   └── service/                   # Business logic + fx module
├── migrations/                    # SQL migration files (up/down pairs)
├── openspec/                      # Spec-driven development (proposals, specs)
├── docs/                          # Documentation (CONFIGURATION.md)
├── .claude/                       # Claude skills and commands
│   ├── commands/openspec/         # OpenSpec slash commands
│   └── skills/migrate/            # Database migration skill
├── Makefile                       # Build, test, migration, ETCD targets
├── go.mod / go.sum                # Go module definition
└── CLAUDE.md                      # This file
```

## Development Rules

### Must Follow

- Layered architecture: Router → Controller → Service → Repository → Model
- Use uber-fx for dependency injection — every layer exports an `fx.Module`
- Use GORM for database operations
- Use zap for structured logging
- Use Gin as web framework
- APIs follow RESTful conventions with `/api/v1/` versioning

### Code Patterns

- **Controller**: Only parameter validation and response formatting. Business logic belongs in Service.
- **Service**: Business logic, transaction management. Depends on repositories.
- **Repository**: Only data access. No business logic. Uses `BaseRepo[T]` generics for CRUD.
- **Errors**: Use unified `AppError` type. Controller catches and returns standard format.
- **Logging**: Always use structured fields (`zap.String`, `zap.Int`, etc.).
- **DI Modules**: Each layer provides an `fx.Module` in its `module.go` file.

### Naming Conventions

| Type | Style | Example |
|------|-------|---------|
| File names | snake_case | `user_controller.go` |
| Structs | PascalCase | `UserController` |
| Interfaces | PascalCase + er suffix | `UserRepoer`, `UserServicer` |
| Methods | PascalCase | `CreateUser` |
| Constants | PascalCase | `MaxRetryCount` |
| Variables | camelCase | `userService` |

#### Layer-specific naming:

| Layer | File | Struct | Interface | Constructor |
|-------|------|--------|-----------|-------------|
| Controller | `{resource}_controller.go` | `{Resource}Controller` | — | `New{Resource}Controller` |
| Service | `{resource}_service.go` | `{Resource}Service` | `{Resource}Servicer` | `New{Resource}Service` |
| Repository | `{resource}_repo.go` | `{Resource}Repo` | `{Resource}Repoer` | `New{Resource}Repo` |
| Model | `{resource}.go` | `{Resource}` | — | `TableName()` method |
| DTO | `{resource}.go` | `{Action}{Resource}Request` / `{Resource}Response` | — | — |

### API Response Format

Success:
```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

Error:
```json
{
  "code": 2001,
  "message": "user not found",
  "data": null
}
```

Pagination (inside `data`):
```json
{
  "items": [],
  "total": 100,
  "page": 1,
  "pageSize": 20
}
```

### Error Code Ranges

| Range | Module | Examples |
|-------|--------|---------|
| 1xxx | Generic | 1001 bad request, 1002 unauthorized, 1003 forbidden |
| 2xxx | User | 2001 not found, 2002 already exists, 2003 invalid password |
| 3xxx | Auth | 3001 token expired, 3002 invalid token, 3003 missing token |
| 4xxx | Database | 4001 connection, 4002 query, 4003 not found |
| 5xxx | OAuth | 5001 provider not supported, 5002 state mismatch |

## API Routes

```
GET  /health                                    # Load balancer health check
GET  /api/v1/health                             # API health check

POST /api/v1/auth/register                      # User registration
POST /api/v1/auth/login                         # Login (email or username)
POST /api/v1/auth/refresh                       # Refresh JWT token
GET  /api/v1/auth/me                   [Auth]   # Get current user
POST /api/v1/auth/logout               [Auth]   # Logout (blacklist token)

GET  /api/v1/oauth/:provider/authorize          # OAuth authorization redirect
GET  /api/v1/oauth/:provider/callback           # OAuth callback
POST /api/v1/oauth/:provider/link      [Auth]   # Link OAuth account
DELETE /api/v1/oauth/:provider/unlink  [Auth]   # Unlink OAuth account
GET  /api/v1/oauth/accounts            [Auth]   # List linked accounts
```

## Dependency Injection (uber-fx)

App bootstrap in `internal/app/app.go`:
```go
fx.New(
    fx.Provide(provideConfig, provideLogger),
    fx.Provide(provideGinEngine, provideHTTPServer),
    database.Module, repository.Module,
    oauth.Module, controller.Module, service.Module,
    fx.Invoke(registerRoutes), fx.Invoke(runHTTPServer),
)
```

When adding a new feature:
1. Create the model in `internal/model/`
2. Create the repository in `internal/repository/` with interface
3. Create the service in `internal/service/` with interface
4. Create the controller in `internal/controller/`
5. Add constructors to respective `module.go` files
6. Register routes in `internal/router/router.go`

## Configuration

Priority (highest to lowest): ETCD → Environment variables → Defaults

Key environment variables:
- `APP_ENV` — local, development, staging, production
- `APP_DEBUG` — enable debug mode
- `HTTP_PORT` — server port (default 8080)
- `DB_MASTER_HOST`, `DB_MASTER_PORT`, `DB_MASTER_USER`, `DB_MASTER_PASS`, `DB_NAME`
- `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`
- `JWT_SECRET`, `JWT_EXPIRES_IN`
- OAuth: `OAUTH_GOOGLE_CLIENT_ID`, `OAUTH_GOOGLE_CLIENT_SECRET`, `OAUTH_LINE_CHANNEL_ID`, `OAUTH_LINE_CHANNEL_SECRET`

See `docs/CONFIGURATION.md` for full reference.

## Database

- **MySQL** with master-slave read-write separation (GORM dbresolver plugin)
- Connection pool: 10 idle, 100 max open, 1-hour lifetime
- Slow query threshold: 200ms
- **Redis** for token blacklist and caching
- **Soft deletes** via GORM `DeletedAt` field

### Migrations

Format: `{yyyymmddhhiiss}{3-digit-seq}_{snake_case_name}.up.sql` / `.down.sql`

```bash
make migrate-create     # Create new migration pair
make migrate-up         # Run all pending migrations
make migrate-down       # Rollback last migration
make migrate-version    # Show current version
make migrate-reset      # Rollback all
make migrate-force      # Force set version (recovery)
```

Requires `golang-migrate` CLI: `make install-migrate`

## Common Commands

```bash
# Run the application
go run ./cmd/main.go

# Run with ETCD config
go run ./cmd/main.go 127.0.0.1:2379

# Tests
make test               # Run all tests (verbose)
make test-short         # Run all tests (quiet)
make test-coverage      # Generate coverage report → coverage.html
make test-race          # Run with race detector

# Build
make build-tools        # Build migration helper → bin/migrate-helper
make clean              # Clean bin/

# ETCD
make etcd-put           # Upload config JSON to ETCD
```

## Testing

- Framework: `testify/assert`, `testify/require`, `testify/mock`
- Pattern: table-driven tests
- Test files: `*_test.go` in the same directory as the code
- Coverage target: core business logic >= 80%
- Existing tests: `internal/service/health_service_test.go`, `internal/pkg/jwt/jwt_test.go`, `internal/pkg/password/password_test.go`

## Git Workflow

- `master` is the stable branch
- Feature branches: `feat/xxx`, `fix/xxx`
- Commit message format: `type: subject` (e.g., `feat: add oauth login`, `fix: token refresh`)

## OpenSpec (Spec-Driven Development)

This project uses OpenSpec for managing change proposals. See `openspec/AGENTS.md` for full instructions.

- `openspec/project.md` — Project conventions and architecture standards
- `openspec/specs/` — Current truth: what IS built
- `openspec/changes/` — Proposals: what SHOULD change

Key commands:
```bash
openspec list                    # List active changes
openspec list --specs            # List specifications
openspec validate [item] --strict # Validate changes or specs
```

## Claude Skills

- `/migrate` — Generate database migration files following project conventions
- `/openspec:proposal` — Create change proposals
- `/openspec:apply` — Apply approved changes
- `/openspec:archive` — Archive completed changes

Detailed standards are in `openspec/project.md`.
