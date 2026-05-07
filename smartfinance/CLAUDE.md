# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run Commands

```bash
make build      # go build -o ./build/smartfinance ./cmd/server
make run        # go run ./cmd/server
make test       # go test ./internal/... -v
make tidy       # go mod tidy && go mod verify
make clean      # rm -rf ./build

# Single test (example)
go test ./internal/service/... -run TestPortfolioService -v
```

## Prerequisites

- Go 1.26+, MySQL 5.7+, Redis 3.0+
- Create database: `mysql -u root -p -e "CREATE DATABASE smartfinance DEFAULT CHARSET utf8mb4;"`
- Optionally: `mysql -u root -p smartfinance < scripts/seed.sql`
- Set `DEEPSEEK_API_KEY` env var for AI analysis feature
- Windows PATH: `export PATH="$PATH:/c/Program Files/Go/bin"`

## Architecture

Standard Go project layout with clean layered architecture (Handler → Service → Repository → Model).

```
cmd/server/main.go          — entrypoint: dependency wiring + graceful shutdown
internal/
  config/config.go          — Viper YAML loading + env overrides (SF_ prefix)
  database/mysql.go         — GORM init + AutoMigrate (9 tables)
  cache/redis.go            — Redis client init
  model/                    — 9 structs with GORM tags
  repository/               — 6 repos: GORM queries, return domain models
  service/                  — 7 services: business logic + caching + cross-repo orchestration
  handler/                  — 6 handler groups: param parsing → service call → response
  middleware/               — Auth, CORS, Logger, Recovery
  router/router.go          — Gin route registration, public + JWT-protected groups
  pkg/                      — jwt, hash/bcrypt, response, llm/deepseek, errors
```

### Dependency Injection Flow (all wired in main.go)

```
config → database(cfg) → *gorm.DB
config → cache(cfg)     → *redis.Client
config → jwt(cfg)       → *JWTManager
config → llm(cfg)       → *llm.Client

db → repos (UserRepo, StockRepo, FundRepo, FavoriteRepo, PortfolioRepo, AnalysisRepo)
rdb → CacheService

repos + services + jwt + llm → services (UserService, StockService, FundService, FavoriteService, PortfolioService, AnalysisService)
services → Handler struct (contains all 6 handler groups)
Handler + jwtManager → router.Setup() → *gin.Engine
```

## Key Patterns

### Error Handling

All service errors use `*apperrors.AppError` which carries `HttpCode + Code + Message`. Handler calls `response.Error(c, err)` which extracts the `AppError` and returns the appropriate HTTP status. Non-AppError errors fall through to 500.

```go
// service returns typed errors
return nil, apperrors.ErrNotFound      // → 404
return nil, apperrors.ErrDuplicateEntry // → 409
return nil, apperrors.ErrInternal       // → 500

// handler uses unified response.Error
if err != nil {
    response.Error(c, err)  // auto-extracts HttpCode from AppError
    return
}
response.Success(c, data)   // → {"code":0,"message":"success","data":...}
```

### Cache Strategy

Cache-Aside via `CacheService.GetOrSet(key, ttl, fetchFn)`. On write, call `CacheService.Delete(key)` to invalidate.

| Cache Key | TTL |
|-----------|-----|
| `stock:detail:{id}` | 5min |
| `user:favorites:{user_id}` | 10min |

StockService uses GetOrSet; FavoriteService invalidates on writes (Add/Remove). FundService does NOT cache yet.

### Handler Pattern

Each handler group follows a consistent pattern:

1. Extract `userID` from context (`c.GetUint64("user_id")`) for authenticated routes
2. Parse path params / query params / JSON body
3. Call service method
4. `response.Error(c, err)` on error, `response.Success(c, data)` on success

### Service Ownership Check

PortfolioService and FavoriteService verify resource ownership by comparing `userID` from context against the resource's `UserID` field, returning `ErrNotFound` on mismatch (to avoid leaking existence info).

### Portfolio PnL Calculation (FIFO)

1. Aggregate all trades grouped by (target_type, target_id)
2. Buys increase quantity and recalculate average cost
3. Sells decrease quantity (FIFO assumption — avg cost unaffected)
4. Current price from latest stock price or fund NAV
5. PnL = (current_price - avg_cost) × quantity

### AI Analysis Prompt Construction (analysis_service.go:132-168)

1. Fetch target data from DB (stock: name/code/sector/PE/PB + 30-day prices; fund: name/type/manager + 30-day NAVs)
2. Build structured prompt with system role (financial analyst) + reference data + user question
3. Call DeepSeek API via llm.Client (rate limited to 5 req/s, 30s timeout)
4. Store result in analysis_records

### Common Gotchas

- The project runs on Windows (Git Bash). Go is at `/c/Program Files/Go/bin`.
- `cache_service.go` returns JSON strings from GetOrSet. StockService unmarshals via `encoding/json`.
- Validator tags use `oneof=stock fund` (space-separated, not comma).
- Redis is optional: `main.go` logs a warning and sets `rdb = nil` if unavailable — CacheService handles nil client gracefully.
