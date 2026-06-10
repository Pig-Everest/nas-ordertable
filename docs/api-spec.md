# API 接口规范

## 基础信息

- **Base URL**: `http://<nas-host>:8080/api/v1`
- **Content-Type**: `application/json`
- **认证方式**: JWT Bearer Token (`Authorization: Bearer <access_token>`)

## 通用响应格式

```json
// 成功
{
  "code": 0,
  "message": "ok",
  "data": { ... }
}

// 失败
{
  "code": <error_code>,
  "message": "<error description>",
  "data": null
}
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 40001 | 参数校验失败 |
| 40100 | 未认证 (Token 缺失或无效) |
| 40101 | Token 已过期 |
| 40300 | 无权限 |
| 40400 | 资源不存在 |
| 40900 | 冲突 (如同一用户名) |
| 40901 | 版本冲突 (同步冲突) |
| 50000 | 服务器内部错误 |

---

## 1. 认证 API

### 1.1 注册

```
POST /api/v1/auth/register
```

**请求体:**
```json
{
  "username": "zhangsan",
  "password": "secure_password_123",
  "display_name": "张三"
}
```

**成功响应 (201):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "user": {
      "id": "uuid",
      "username": "zhangsan",
      "display_name": "张三"
    }
  }
}
```

### 1.2 登录

```
POST /api/v1/auth/login
```

**请求体:**
```json
{
  "username": "zhangsan",
  "password": "secure_password_123"
}
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "access_token": "eyJhbGciOi...",
    "refresh_token": "dGhpcyBpcyBh...",
    "expires_in": 900,
    "user": {
      "id": "uuid",
      "username": "zhangsan",
      "display_name": "张三"
    }
  }
}
```

### 1.3 刷新令牌

```
POST /api/v1/auth/refresh
```

**请求体:**
```json
{
  "refresh_token": "dGhpcyBpcyBh..."
}
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "access_token": "eyJhbGciOi...",
    "refresh_token": "bmV3IHJlZnJl...",
    "expires_in": 900
  }
}
```

### 1.4 登出

```
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "refresh_token": "dGhpcyBpcyBh..."
}
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

### 1.5 获取当前用户

```
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "uuid",
    "username": "zhangsan",
    "display_name": "张三",
    "created_at": 1717920000000
  }
}
```

---

## 2. 事项表 API

### 2.1 获取事项表列表

```
GET /api/v1/tables?date=2026-06-09&archived=false
Authorization: Bearer <access_token>
```

查询参数:
- `date` (可选): 按日期筛选 'YYYY-MM-DD'
- `archived` (可选): 是否显示归档 'true'/'false'，默认 'false'

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "tables": [
      {
        "id": "uuid",
        "owner_id": "uuid",
        "title": "今日工作",
        "description": "",
        "table_date": "2026-06-09",
        "sort_order": 0,
        "color": "#2196F3",
        "is_archived": false,
        "version": 3,
        "task_count": 5,
        "completed_count": 3,
        "created_at": 1717920000000,
        "updated_at": 1717920000000
      }
    ]
  }
}
```

### 2.2 创建事项表

```
POST /api/v1/tables
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "title": "今日工作",
  "description": "今天要做的事情",
  "table_date": "2026-06-09",
  "color": "#2196F3"
}
```

**成功响应 (201):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "title": "今日工作",
    "description": "今天要做的事情",
    "table_date": "2026-06-09",
    "sort_order": 0,
    "color": "#2196F3",
    "is_archived": false,
    "version": 1,
    "created_at": 1717920000000,
    "updated_at": 1717920000000
  }
}
```

### 2.3 获取事项表详情

```
GET /api/v1/tables/:id
Authorization: Bearer <access_token>
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "uuid",
    "owner_id": "uuid",
    "title": "今日工作",
    "description": "今天要做的事情",
    "table_date": "2026-06-09",
    "sort_order": 0,
    "color": "#2196F3",
    "is_archived": false,
    "version": 3,
    "tasks": [
      {
        "id": "uuid",
        "table_id": "uuid",
        "title": "完成需求文档",
        "description": "编写PRD",
        "is_completed": false,
        "priority": 3,
        "sort_order": 0,
        "due_time": 1718000000000,
        "completed_at": null,
        "assigned_to": null,
        "version": 1,
        "created_at": 1717920000000,
        "updated_at": 1717920000000
      }
    ],
    "shares": [
      {
        "user_id": "uuid",
        "username": "lisi",
        "display_name": "李四",
        "permission": "write"
      }
    ],
    "created_at": 1717920000000,
    "updated_at": 1717920000000
  }
}
```

### 2.4 更新事项表

```
PUT /api/v1/tables/:id
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "title": "今日工作 (更新)",
  "description": "修改后的描述",
  "color": "#4CAF50",
  "version": 3
}
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "uuid",
    "version": 4,
    "updated_at": 1717920100000
  }
}
```

### 2.5 删除事项表

```
DELETE /api/v1/tables/:id
Authorization: Bearer <access_token>
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": null
}
```

### 2.6 分享事项表

```
POST /api/v1/tables/:id/share
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "username": "lisi",
  "permission": "write"
}
```

### 2.7 取消分享

```
DELETE /api/v1/tables/:id/share/:userId
Authorization: Bearer <access_token>
```

---

## 3. 任务 API

### 3.1 获取任务列表

```
GET /api/v1/tables/:tableId/tasks
Authorization: Bearer <access_token>
```

### 3.2 创建任务

```
POST /api/v1/tables/:tableId/tasks
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "title": "完成需求文档",
  "description": "编写PRD",
  "priority": 3,
  "due_time": 1718000000000,
  "assigned_to": null
}
```

### 3.3 获取任务详情

```
GET /api/v1/tasks/:id
Authorization: Bearer <access_token>
```

### 3.4 更新任务

```
PUT /api/v1/tasks/:id
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "title": "完成需求文档 v2",
  "is_completed": true,
  "priority": 2,
  "version": 1
}
```

### 3.5 删除任务

```
DELETE /api/v1/tasks/:id
Authorization: Bearer <access_token>
```

### 3.6 批量排序

```
PUT /api/v1/tasks/reorder
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "table_id": "uuid",
  "tasks": [
    {"id": "uuid-1", "sort_order": 0},
    {"id": "uuid-2", "sort_order": 1},
    {"id": "uuid-3", "sort_order": 2}
  ]
}
```

---

## 4. 同步 API

### 4.1 推送本地变更

```
POST /api/v1/sync/push
Authorization: Bearer <access_token>
```

**请求体:**
```json
{
  "operations": [
    {
      "entity_type": "task",
      "entity_id": "uuid",
      "operation": "update",
      "payload": "{\"id\":\"uuid\",\"title\":\"买菜\",\"version\":2,...}",
      "client_timestamp": 1717920000000
    }
  ]
}
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "results": [
      {
        "entity_id": "uuid",
        "status": "applied",
        "server_version": 3
      }
    ]
  }
}
```

status 可能的值:
- `applied` — 成功应用
- `conflict` — 版本冲突
- `rejected` — 被拒绝 (如权限不足)

### 4.2 拉取服务端变更

```
GET /api/v1/sync/pull?cursor=0&limit=500
Authorization: Bearer <access_token>
```

查询参数:
- `cursor` — 上次同步的 sync_log.id，首次传 0
- `limit` — 每次拉取数量，默认 500

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "changes": [
      {
        "cursor": 1,
        "entity_type": "task",
        "entity_id": "uuid",
        "operation": "update",
        "payload": { ... },
        "version": 3,
        "created_at": 1717920000000
      }
    ],
    "next_cursor": 1,
    "has_more": false
  }
}
```

### 4.3 同步状态

```
GET /api/v1/sync/status
Authorization: Bearer <access_token>
```

**成功响应 (200):**
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "latest_cursor": 42,
    "pending_count": 0
  }
}
```

---

## 5. WebSocket

### 连接

```
ws://<nas-host>:8080/ws?token=<access_token>
```

连接成功后，服务端会在有相关数据变更时推送消息。

### 推送消息格式

```json
{
  "type": "change",
  "data": {
    "entity_type": "task",
    "entity_id": "uuid",
    "operation": "update",
    "table_id": "uuid",
    "timestamp": 1717920000000
  }
}
```

客户端收到推送后，应调用 `/sync/pull` 拉取最新数据。

### 心跳

- 客户端每 30 秒发送 ping
- 服务端回复 pong
- 60 秒无心跳断开连接

---

## 版本历史

| 版本 | 日期 | 变更 |
|------|------|------|
| 1.0 | 2026-06-09 | 初始版本 |
