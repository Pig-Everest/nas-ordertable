# 数据库设计文档

## 概述

使用 SQLite 作为服务端和客户端数据库。服务端和客户端核心表结构同构，客户端额外包含同步队列和状态表。

## ER 图

```
┌──────────┐       ┌──────────────┐       ┌──────────┐
│   users  │1─────N│    tables    │1─────N│   tasks  │
│          │       │              │       │          │
│ id (PK)  │       │ id (PK)      │       │ id (PK)  │
│ username │       │ owner_id(FK) │       │ table_id │
│ password │       │ title        │       │   (FK)   │
│ ...      │       │ table_date   │       │ title    │
└──────────┘       │ ...          │       │ ...      │
                   └──────┬───────┘       └──────────┘
                          │
                   ┌──────┴───────┐
                   │ table_shares │
                   │              │
                   │ table_id(FK) │
                   │ user_id (FK) │
                   │ permission   │
                   └──────────────┘

┌──────────┐
│ sync_log │  (服务端专用)
│          │
│ user_id  │
│ entity   │
│ operation│
│ payload  │
└──────────┘
```

## 建表语句

### 用户表

```sql
CREATE TABLE IF NOT EXISTS users (
    id            TEXT PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name  TEXT NOT NULL DEFAULT '',
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
);
```

### 刷新令牌表

```sql
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id            TEXT PRIMARY KEY,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash    TEXT NOT NULL,
    expires_at    INTEGER NOT NULL,
    created_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires ON refresh_tokens(expires_at);
```

### 事项表

```sql
CREATE TABLE IF NOT EXISTS tables (
    id            TEXT PRIMARY KEY,
    owner_id      TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title         TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    table_date    TEXT NOT NULL,
    sort_order    INTEGER NOT NULL DEFAULT 0,
    color         TEXT NOT NULL DEFAULT '#2196F3',
    is_archived   INTEGER NOT NULL DEFAULT 0,
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tables_owner ON tables(owner_id);
CREATE INDEX IF NOT EXISTS idx_tables_owner_date ON tables(owner_id, table_date);
CREATE INDEX IF NOT EXISTS idx_tables_date ON tables(table_date);
```

### 任务项

```sql
CREATE TABLE IF NOT EXISTS tasks (
    id            TEXT PRIMARY KEY,
    table_id      TEXT NOT NULL REFERENCES tables(id) ON DELETE CASCADE,
    title         TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    is_completed  INTEGER NOT NULL DEFAULT 0,
    priority      INTEGER NOT NULL DEFAULT 0,
    sort_order    INTEGER NOT NULL DEFAULT 0,
    due_time      INTEGER,
    completed_at  INTEGER,
    assigned_to   TEXT,
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tasks_table ON tasks(table_id);
CREATE INDEX IF NOT EXISTS idx_tasks_completed ON tasks(table_id, is_completed);
CREATE INDEX IF NOT EXISTS idx_tasks_priority ON tasks(table_id, priority);
```

### 事项表分享

```sql
CREATE TABLE IF NOT EXISTS table_shares (
    id            TEXT PRIMARY KEY,
    table_id      TEXT NOT NULL REFERENCES tables(id) ON DELETE CASCADE,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission    TEXT NOT NULL DEFAULT 'read',
    created_at    INTEGER NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_share_unique ON table_shares(table_id, user_id);
CREATE INDEX IF NOT EXISTS idx_share_user ON table_shares(user_id);
```

### 同步日志 (服务端专用)

```sql
CREATE TABLE IF NOT EXISTS sync_log (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entity_type   TEXT NOT NULL,
    entity_id     TEXT NOT NULL,
    operation     TEXT NOT NULL,
    payload       TEXT NOT NULL,
    version       INTEGER NOT NULL DEFAULT 1,
    created_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sync_log_user ON sync_log(user_id, id);
CREATE INDEX IF NOT EXISTS idx_sync_log_entity ON sync_log(entity_type, entity_id);
```

### 客户端专用表

```sql
-- 离线操作队列 (仅客户端)
CREATE TABLE IF NOT EXISTS pending_operations (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_type   TEXT NOT NULL,
    entity_id     TEXT NOT NULL,
    operation     TEXT NOT NULL,
    payload       TEXT NOT NULL,
    created_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_pending_ops_created ON pending_operations(created_at);

-- 同步状态存储 (仅客户端)
CREATE TABLE IF NOT EXISTS sync_state (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
```

## 字段说明

### users

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT | UUID v4，主键 |
| username | TEXT | 用户名，唯一，3-32 字符 |
| password_hash | TEXT | bcrypt 哈希后的密码 |
| display_name | TEXT | 显示名称 |
| created_at | INTEGER | 创建时间 (Unix ms) |
| updated_at | INTEGER | 更新时间 (Unix ms) |

### tables

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT | UUID v4，主键 |
| owner_id | TEXT | 创建者用户 ID |
| title | TEXT | 表格标题 |
| description | TEXT | 表格描述 |
| table_date | TEXT | 日期，格式 'YYYY-MM-DD' |
| sort_order | INTEGER | 排序编号 |
| color | TEXT | 颜色标记 (hex) |
| is_archived | INTEGER | 是否归档 0/1 |
| version | INTEGER | 乐观锁版本号 |
| created_at | INTEGER | 创建时间 (Unix ms) |
| updated_at | INTEGER | 更新时间 (Unix ms) |

### tasks

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT | UUID v4，主键 |
| table_id | TEXT | 所属事项表 ID |
| title | TEXT | 任务标题 |
| description | TEXT | 任务描述 |
| is_completed | INTEGER | 是否完成 0/1 |
| priority | INTEGER | 优先级: 0=无, 1=低, 2=中, 3=高 |
| sort_order | INTEGER | 排序编号 |
| due_time | INTEGER | 截止时间 (Unix ms, 可空) |
| completed_at | INTEGER | 完成时间 (Unix ms, 可空) |
| assigned_to | TEXT | 指派用户 ID (可空) |
| version | INTEGER | 乐观锁版本号 |
| created_at | INTEGER | 创建时间 (Unix ms) |
| updated_at | INTEGER | 更新时间 (Unix ms) |

### table_shares

| 字段 | 类型 | 说明 |
|------|------|------|
| id | TEXT | UUID v4，主键 |
| table_id | TEXT | 事项表 ID |
| user_id | TEXT | 被分享用户 ID |
| permission | TEXT | 权限: 'read' / 'write' / 'admin' |
| created_at | INTEGER | 创建时间 (Unix ms) |

### sync_log

| 字段 | 类型 | 说明 |
|------|------|------|
| id | INTEGER | 自增主键 (作为同步游标) |
| user_id | TEXT | 相关用户 ID |
| entity_type | TEXT | 实体类型: 'table'/'task'/'table_share' |
| entity_id | TEXT | 实体 ID |
| operation | TEXT | 操作: 'create'/'update'/'delete' |
| payload | TEXT | 实体完整 JSON 快照 |
| version | INTEGER | 实体变更后版本号 |
| created_at | INTEGER | 创建时间 (Unix ms) |

## 性能考虑

- SQLite WAL 模式：允许并发读，提高性能
- 外键约束：`PRAGMA foreign_keys = ON`
- 索引：已为常用查询字段建立索引
- 定期清理：`sync_log` 表建议保留 90 天内记录，定期清理旧数据
