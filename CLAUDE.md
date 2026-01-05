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

## Backend Development Rules

### Must Follow

- 分層架構: Router → Controller → Service → Repository → Model
- 使用 uber-fx 進行依賴注入
- 使用 GORM 進行數據庫操作
- 使用 zap 進行日誌記錄
- 使用 gin 作為 Web 框架
- API 遵循 RESTful 規範

### Code Patterns

- Controller 只做參數驗證和響應，業務邏輯放 Service
- Repository 只做數據訪問，不包含業務邏輯
- 錯誤使用統一的 `AppError` 類型
- 日誌必須使用結構化字段

### Naming Conventions

- 文件名: snake_case (`user_controller.go`)
- 結構體: PascalCase (`UserController`)
- 接口: PascalCase + er 後綴 (`UserRepository`)
- 方法: PascalCase (`CreateUser`)

### API Response Format

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

詳細規範請參考 `/openspec/project.md`