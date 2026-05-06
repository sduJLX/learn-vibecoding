# API 草稿

当前文档是接口设计草稿，具体字段会在后续业务实现阶段补充。

## Health

```text
GET /health
```

## Auth

```text
POST /api/auth/register
POST /api/auth/login
GET  /api/auth/me
```

## Tickets

```text
GET    /api/tickets
POST   /api/tickets
GET    /api/tickets/:id
PUT    /api/tickets/:id
DELETE /api/tickets/:id
PATCH  /api/tickets/:id/status
PATCH  /api/tickets/:id/assignee
```

## Comments

```text
GET  /api/tickets/:id/comments
POST /api/tickets/:id/comments
```

## Dashboard

```text
GET /api/dashboard/stats
```

## AI Suggestion

```text
POST /api/tickets/:id/ai-suggestion
```
