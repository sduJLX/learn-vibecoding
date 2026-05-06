# Prompt Log

这个文件用于记录使用 Cursor 进行 AI 辅助开发的过程，方便复盘和面试讲解。

## 2026-05-06

### Prompt 1

请在当前仓库下创建 vibedesk 项目，采用前后端分离结构。
后端使用 Go + Gin + GORM + SQLite，前端使用 React + Vite + TypeScript + Ant Design。
先只创建目录结构、基础配置文件、README 草稿，不要实现业务逻辑。
创建完成后请说明目录结构，并建议第一批 git commit。

### AI 做了什么

- 创建 `vibedesk/backend` 后端目录结构
- 创建 `vibedesk/frontend` 前端目录结构
- 创建 `vibedesk/docs` 文档目录
- 添加后端 `go.mod`、`.env.example` 和占位 Go 文件
- 添加前端 Vite、React、TypeScript、Ant Design 相关配置文件
- 添加项目 README 草稿和 API 草稿

### 我如何验收

- 检查目录结构是否符合前后端分离设计
- 检查是否没有提前实现业务逻辑
- 检查基础配置文件是否存在

### 遇到的问题

暂无。
