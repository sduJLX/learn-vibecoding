# SmartFinance API 项目总结

## 项目概述

SmartFinance 是一个智能财经数据服务平台，为准备字节跳动财经 AI 应用开发实习生面试而构建。使用 Go 语言全栈技术，实现了股票/基金数据管理、用户认证、投资组合管理、AI 智能分析等功能。

- **代码规模**: 41 个 Go 源文件，约 2700 行代码
- **开发时长**: 2 天（Day 1 完成，Day 2 收尾）
- **技术栈**: Go 1.26 + Gin + GORM + MySQL 5.7 + Redis + JWT + DeepSeek API

---

## 已完成工作

### 项目基础设施
| 模块 | 文件 | 状态 |
|------|------|------|
| 配置管理 | `internal/config/config.go` | Viper 加载 YAML，环境变量覆盖（`SF_` 前缀 + `DEEPSEEK_API_KEY`） |
| 数据库连接 | `internal/database/mysql.go` | GORM 初始化，连接池配置，自动迁移（9 张表） |
| Redis 连接 | `internal/cache/redis.go` | Redis 客户端初始化，Ping 健康检查 |

### 数据模型（9 个）
| 模型 | 文件 | 说明 |
|------|------|------|
| User | `internal/model/user.go` | 用户认证，bcrypt 密码哈希 |
| Stock | `internal/model/stock.go` | 股票信息（代码/名称/交易所/行业/市盈率等） |
| StockPrice | `internal/model/stock.go` | 股票日行情（开/收/高/低/涨跌幅） |
| Fund | `internal/model/fund.go` | 基金信息（代码/名称/类型/基金经理/费率） |
| FundNav | `internal/model/fund.go` | 基金净值（单位净值/累计净值/日收益率） |
| UserFavorite | `internal/model/favorite.go` | 用户收藏（多态：可收藏股票或基金） |
| Portfolio | `internal/model/portfolio.go` | 投资组合（总投资/当前价值/盈亏） |
| TradeRecord | `internal/model/portfolio.go` | 交易记录（买卖/数量/价格/FIFO 成本） |
| AnalysisRecord | `internal/model/analysis.go` | AI 分析记录（prompt/结果/token 数/延迟） |

### 工具包
| 包 | 文件 | 说明 |
|----|------|------|
| JWT | `internal/pkg/jwt/jwt.go` | HS256 签名，Generate/Validate，24h 过期 |
| Bcrypt | `internal/pkg/hash/bcrypt.go` | PasswordHash/PasswordVerify |
| 统一响应 | `internal/pkg/response/response.go` | Success/Error/BadRequest/Unauthorized |
| 自定义错误 | `internal/pkg/errors/errors.go` | AppError 类型，预定义错误常量 |
| LLM 客户端 | `internal/pkg/llm/deepseek.go` | DeepSeek API 调用，Rate Limiter，30s 超时 |

### 中间件（4 个）
| 中间件 | 文件 | 说明 |
|--------|------|------|
| Auth | `internal/middleware/auth.go` | Bearer Token 提取 + JWT 验证，注入 `user_id` |
| CORS | `internal/middleware/cors.go` | 跨域头设置 |
| Logger | `internal/middleware/logger.go` | 请求日志（方法/路径/状态码/耗时） |
| Recovery | `internal/middleware/recovery.go` | Panic 恢复，500 响应 |

### 数据访问层（6 个 Repository）
| Repository | 文件 | 关键方法 |
|------------|------|----------|
| UserRepo | `internal/repository/user_repo.go` | Create/FindByID/FindByUsername/FindByEmail/Update |
| StockRepo | `internal/repository/stock_repo.go` | CRUD + List(分页+筛选) + Search + GetPrices |
| FundRepo | `internal/repository/fund_repo.go` | CRUD + List(分页+筛选) + Search + GetNAVs |
| FavoriteRepo | `internal/repository/favorite_repo.go` | Create/Delete/DeleteByTarget/List/Exists |
| PortfolioRepo | `internal/repository/portfolio_repo.go` | Create/FindByID/ListByUser/Update/Delete + CreateTrade/ListTrades |
| AnalysisRepo | `internal/repository/analysis_repo.go` | Create/FindByID/ListByUser(分页)/Delete |

### 业务服务层（7 个 Service）
| Service | 文件 | 说明 |
|---------|------|------|
| CacheService | `internal/service/cache_service.go` | Cache-Aside 模式，GetOrSet 封装，JSON 序列化 |
| UserService | `internal/service/user_service.go` | 注册（重名校验）/登录（bcrypt 验证 + JWT 签发）/个人信息 |
| StockService | `internal/service/stock_service.go` | GetByID(Redis 缓存 5min) + List + Search + GetPrices |
| FundService | `internal/service/fund_service.go` | GetByID + List + Search + GetNAVs |
| FavoriteService | `internal/service/favorite_service.go` | Add(校验目标存在性) + Remove + List + Check + 缓存失效 |
| PortfolioService | `internal/service/portfolio_service.go` | CRUD + AddTrade(自动计算金额) + CalculatePnL(FIFO 成本法) |
| AnalysisService | `internal/service/analysis_service.go` | Analyze(构造结构化 prompt + 调 DeepSeek) + List + Delete |

### HTTP 处理器（6 个 Handler）
| Handler | 文件 | 路由 |
|---------|------|------|
| UserHandler | `internal/handler/user_handler.go` | `/auth/register`, `/auth/login`, `/auth/me` |
| StockHandler | `internal/handler/stock_handler.go` | `/stocks`, `/stocks/search`, `/stocks/:id`, `/:id/prices` |
| FundHandler | `internal/handler/fund_handler.go` | `/funds`, `/funds/search`, `/funds/:id`, `/:id/navs` |
| FavoriteHandler | `internal/handler/favorite_handler.go` | `/favorites` CRUD + `/favorites/check` |
| PortfolioHandler | `internal/handler/portfolio_handler.go` | `/portfolios` CRUD + `/:id/trades` + `/:id/pnl` |
| AnalysisHandler | `internal/handler/analysis_handler.go` | `/analysis/analyze`, `/analysis/records` |

### 入口与路由
| 文件 | 说明 |
|------|------|
| `cmd/server/main.go` | 依赖注入（构造所有依赖），HTTP 服务器启动，SIGINT/SIGTERM 优雅关闭 |
| `internal/router/router.go` | Gin 路由注册，公共路由 + JWT 保护路由分组 |

### 辅助文件
| 文件 | 说明 |
|------|------|
| `config/config.yaml` | 所有服务配置（MySQL/Redis/JWT/DeepSeek） |
| `scripts/seed.sql` | 种子数据（10 只股票 + 5 只基金 + 行情/净值） |
| `scripts/env.sh` | Windows 环境 PATH 配置 |
| `Makefile` | build/run/test/tidy 命令 |
| `.gitignore` | Go 项目忽略规则 |

---

## 未完成/待优化工作

### 高优先级
- [ ] **为 `FavoriteService.List` 添加缓存读** — 目前只在写操作时做缓存失效，列表读取仍然直接查 DB
- [ ] **为 `FundService.GetByID` 添加 Redis 缓存** — 目前股票有缓存但基金没有
- [ ] **为 `StockService.List/Search` 添加缓存** — 搜索结果缓存（TTL 120s），减少重复查询
- [ ] **统一错误处理中间件** — 目前 handler 中重复写 `if err != nil { response.Error(c, err); return }`，可用中间件统一捕获
- [ ] **请求参数校验完善** — 部分 struct tag 可能不够严格（如 `createPortfolioRequest.Description` 的 `max=255`）

### 中优先级
- [ ] **单元测试** — 目前没有任何测试文件，至少需要为 Service 层写单元测试（mock Repository）
- [ ] **API 文档** — 生成 Swagger/OpenAPI 文档，便于演示
- [ ] **Docker 化** — 编写 Dockerfile + docker-compose.yml（MySQL + Redis + App），一键启动

### 低优先级
- [ ] **分页参数抽取** — List/Search handler 中分页解析逻辑重复，可抽取公共函数
- [ ] **Rate Limiter 中间件** — 为 API 添加全局限流
- [ ] **用户角色权限** — 目前只有简单认证，没有角色/权限体系
- [ ] **WebSocket 实时推送** — 股票/基金价格变动实时推送
- [ ] **前端界面** — 目前只有后端 API，没有前端展示

---

## 项目框架

```
┌─────────────────────────────────────────────────────────┐
│  cmd/server/main.go         入口 · 依赖注入 · 优雅关闭    │
├─────────────────────────────────────────────────────────┤
│  internal/router/router.go  路由注册                     │
├─────────────────────────────────────────────────────────┤
│  internal/handler/           HTTP 处理层 (参数解析/响应)  │
├─────────────────────────────────────────────────────────┤
│  internal/middleware/        中间件 (JWT/CORS/Logger)     │
├─────────────────────────────────────────────────────────┤
│  internal/service/           业务逻辑层 (缓存/校验/组合)  │
├─────────────────────────────────────────────────────────┤
│  internal/repository/        数据访问层 (GORM)            │
├─────────────────────────────────────────────────────────┤
│  internal/model/             数据模型 (GORM tags)         │
├─────────────────────────────────────────────────────────┤
│  internal/pkg/               工具包 (jwt/hash/llm/... )  │
├─────────────────────────────────────────────────────────┤
│  config/  scripts/           配置 · 种子数据              │
└─────────────────────────────────────────────────────────┘
```

**分层依赖方向**: Handler → Service → Repository → Model

**关键设计模式**:
1. **依赖注入**: 构造函数手动注入，所有依赖在 `main.go` 中组装
2. **接口契约**: 每个 Service/Repository 定义接口，实现分离，易于 mock 测试
3. **统一错误**: `AppError` 携带 `HttpCode` + `Code` + `Message`，Handler 层统一处理
4. **Cache-Aside**: `GetOrSet` 模式，缓存未命中时回源 DB 并回写缓存
5. **优雅关闭**: `signal.Notify` 捕获 SIGINT/SIGTERM，5s 超时关闭

---

## 功能列表

### 1. 用户认证
- `POST /api/v1/auth/register` — 注册（用户名/邮箱唯一校验 + bcrypt 加密）
- `POST /api/v1/auth/login` — 登录（密码验证 + JWT 签发，24h 有效）
- `GET /api/v1/auth/me` — 获取个人信息（需 JWT）

### 2. 股票数据
- `GET /api/v1/stocks` — 股票列表（分页 + 行业筛选）
- `GET /api/v1/stocks/search?q=xxx` — 搜索股票（代码/名称模糊匹配）
- `GET /api/v1/stocks/:id` — 股票详情（Redis 缓存 5 分钟）
- `GET /api/v1/stocks/:id/prices?limit=30` — 历史行情

### 3. 基金数据
- `GET /api/v1/funds` — 基金列表（分页 + 类型筛选）
- `GET /api/v1/funds/search?q=xxx` — 搜索基金
- `GET /api/v1/funds/:id` — 基金详情
- `GET /api/v1/funds/:id/navs?limit=30` — 历史净值

### 4. 收藏管理
- `POST /api/v1/favorites` — 添加收藏（校验目标存在 + 防重复）
- `GET /api/v1/favorites` — 收藏列表
- `GET /api/v1/favorites/check?target_type=stock&target_id=1` — 检查是否已收藏
- `DELETE /api/v1/favorites/:id` — 删除收藏
- `DELETE /api/v1/favorites/target?target_type=stock&target_id=1` — 按目标删除

### 5. 投资组合 (核心功能)
- `POST /api/v1/portfolios` — 创建组合
- `GET /api/v1/portfolios` — 我的组合列表
- `GET /api/v1/portfolios/:id` — 组合详情
- `DELETE /api/v1/portfolios/:id` — 删除组合
- `POST /api/v1/portfolios/:id/trades` — 记录交易（买入/卖出）
- `GET /api/v1/portfolios/:id/trades` — 交易记录
- `GET /api/v1/portfolios/:id/pnl` — **盈亏计算（FIFO 成本法）**

### 6. AI 智能分析 (面试亮点)
- `POST /api/v1/analysis/analyze` — 提交 AI 分析请求（构造结构化 prompt + 调用 DeepSeek）
- `GET /api/v1/analysis/records` — 历史分析记录
- `DELETE /api/v1/analysis/records/:id` — 删除记录

---

## 核心业务链路

### 链路 1: 用户注册 → 登录 → 查看股票
```
用户注册 (/auth/register)
  → UserService: 校验用户名/邮箱唯一性 → bcrypt 加密密码 → 写入 DB
  → 返回 UserDTO

用户登录 (/auth/login)
  → UserService: 查找用户 → bcrypt 验证密码 → JWT 签发 → 更新最后登录时间
  → 返回 access_token + UserDTO

查看股票详情 (/stocks/:id)
  → StockService: 查询 Redis 缓存 (key: stock:detail:{id})
  → 缓存命中 → 直接返回
  → 缓存未命中 → StockRepo 查询 DB → 写入 Redis (TTL 5min) → 返回
```

### 链路 2: 收藏 → 创建组合 → 记录交易 → 计算盈亏
```
添加收藏 (/favorites POST)
  → FavoriteService: 检查是否已存在 → 校验股票/基金存在 → 写入 user_favorites
  → 删除用户收藏缓存 (key: user:favorites:{user_id})

创建投资组合 (/portfolios POST)
  → PortfolioService: 参数校验 → 写入 portfolios 表

记录买入交易 (/portfolios/:id/trades POST)
  → PortfolioService: 校验组合归属 → 计算交易金额 → 写入 trade_records
  → 更新组合总投资额

计算盈亏 (/portfolios/:id/pnl GET)
  → PortfolioService: 获取所有交易 → FIFO 计算各持仓平均成本
  → 获取最新价格 (股票取最新收盘价 / 基金取最新净值)
  → 计算市值/盈亏/盈亏百分比 → 返回持仓明细
```

### 链路 3: AI 智能分析
```
提交分析请求 (/analysis/analyze POST)
  → AnalysisService: 根据 target_type(target_id) 查询 DB
  → 股票: 拉取基本信息(名称/代码/市盈率/市净率) + 近期价格(30条)
  → 基金: 拉取基本信息(名称/类型/基金经理) + 近期净值(30条)
  → 构造结构化 prompt (系统角色 + 参考数据 + 用户问题)
  → 调用 DeepSeek API (带 rate limiter + 30s 超时)
  → 将结果存入 analysis_records
  → 返回分析结果 (含 token 消耗 / 延迟 / 模型信息)
```

### 链路 4: 缓存策略
```
写入操作 (收藏/更新):
  → Service 层执行写操作后 → CacheService.Delete(key) 使缓存失效

读取操作 (股票详情):
  → CacheService.GetOrSet(key, ttl, fetchFn)
  → 先查 Redis → 命中直接返回 JSON 字符串
  → 未命中 → 执行 fetchFn (查 DB) → JSON 序列化 → 写入 Redis → 返回
```

---

## 启动方式

```bash
# 1. 确保 MySQL 和 Redis 运行中
# 2. 创建数据库
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS smartfinance DEFAULT CHARSET utf8mb4;"

# 3. 导入种子数据（可选）
mysql -u root -p smartfinance < scripts/seed.sql

# 4. 设置 DeepSeek API Key
export DEEPSEEK_API_KEY=sk-your-key-here

# 5. 启动服务
make run
# 或: go run ./cmd/server

# 6. 测试
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"test123"}'
```

---

## 面试亮点

1. **整洁架构**: 清晰分层（Handler/Service/Repository/Model）+ 接口契约 + 依赖注入，代码可测试
2. **AI 集成**: 结构化 prompt 工程（根据目标类型动态获取财务数据 → 构造上下文 → 调用 LLM），非简单 API 封装
3. **缓存策略**: 差异化 TTL（股票 5min / 收藏 10min）+ Cache-Aside 模式 + 写入时失效
4. **金融逻辑**: 投资组合 FIFO 成本法盈亏计算，支持多标的、多笔交易
5. **工程化**: Viper 配置管理、优雅关闭、自定义错误链、请求校验、请求日志
