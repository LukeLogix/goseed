# Project Context

## Purpose
建立一個可靠、可擴充的網路爬蟲，收集並整理公開網站資料，供後續分析使用。

## Tech Stack
- Go (go.mod: module `winner-spider`, Go 1.25.5)
- 標準庫 HTTP client 與 context（連線與取消）
- MySQL（資料儲存）

## Project Conventions

### Code Style
- 依照 Go 慣例命名與封裝
- 使用 `gofmt` 格式化
- 函式保持小而清楚；明確處理錯誤

### Architecture Patterns
- 基本框架：scheduler -> fetcher -> parser -> storage
- fetcher/parser 使用介面抽象，方便替換與擴充
- 使用 context 控制任務取消

### Testing Strategy
- 解析與 URL 正規化做單元測試
- 用 `net/http/httptest` 模擬 HTTP 回應
- 小型 fixture 站點做整合測試

### Git Workflow
- `main` 為穩定分支
- 功能以分支開發（如 `feat/xxx`、`fix/xxx`）
- 提交訊息簡短清楚，格式建議：`type: subject`（例：`feat: add parser`）

## Domain Context
- 依規定處理 robots.txt（如需遵守）
- 爬取禮節：限速、重試與退避、設定 User-Agent
- 避免抓取需要登入或私人內容

## Important Constraints
- 不得超過目標網站限速
- 只保存允許的資料，避免個資/敏感資訊
- 任務可取消，必要時可安全續跑

## External Dependencies
- MySQL 服務（連線資訊後續補充）
