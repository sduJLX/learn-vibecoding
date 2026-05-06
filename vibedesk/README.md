# VibeDesk

VibeDesk 是一个用于练习 AI 辅助工程开发的轻量级智能工单协作系统。

当前阶段只包含前后端分离项目骨架、基础配置文件和文档草稿，暂不包含业务逻辑实现。

## 技术栈

### Backend

- Go 1.22+
- Gin
- GORM
- SQLite

### Frontend

- React
- Vite
- TypeScript
- Ant Design
- Axios
- React Router

## 目录结构

```text
vibedesk/
  backend/
    cmd/server/              # 后端服务入口
    internal/config/         # 配置加载
    internal/db/             # 数据库初始化
    internal/handler/        # HTTP handler
    internal/middleware/     # 中间件
    internal/model/          # 数据模型
    internal/repository/     # 数据访问层
    internal/router/         # 路由注册
    internal/service/        # 业务服务层
    .env.example
    go.mod
  frontend/
    src/api/                 # API 请求封装
    src/assets/              # 静态资源
    src/components/          # 通用组件
    src/layouts/             # 页面布局
    src/pages/               # 页面
    src/router/              # 前端路由
    src/types/               # TypeScript 类型
    src/utils/               # 工具函数
    .env.example
    package.json
    vite.config.ts
  docs/
    api.md
    prompt-log.md
```

## 本地开发计划

### Backend

```bash
cd vibedesk/backend
go mod tidy
go run ./cmd/server
```

### Frontend

```bash
cd vibedesk/frontend
npm install
npm run dev
```

## MVP 功能规划

1. 用户注册、登录、JWT 鉴权
2. 工单创建、列表、详情、状态流转、负责人分配
3. 工单评论
4. Dashboard 统计
5. AI mock 排查建议
6. 前后端接口联调

## AI 辅助开发约定

- 每次只让 AI 完成一个小模块
- 每个模块完成后运行本地验证
- 每个阶段拆分独立 Git commit
- 在 `docs/prompt-log.md` 记录关键 Prompt、AI 输出、验收方式和排查过程
