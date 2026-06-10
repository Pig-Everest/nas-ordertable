# 同步协议设计文档

## 1. 概述

本应用采用 **离线优先 (Offline-First)** 架构。每台设备有完整的本地 SQLite 数据库，所有读写操作直接作用于本地数据库。同步引擎负责在设备联网时将本地变更推送到服务端，并从服务端拉取其他设备的变更。

## 2. 核心原则

- **本地数据库是唯一真相来源 (Source of Truth)**：UI 永远从本地 DB 读取
- **乐观写入**：用户操作立即反映到 UI，不等待网络
- **最终一致性**：所有设备最终达到数据一致
- **增量同步**：只传输变更，不传输全量数据（首次同步除外）

## 3. 同步流程

### 3.1 状态机

```
                    ┌─────────────────┐
                    │   App 启动      │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │  检查网络状态    │
                    └────────┬────────┘
                             │
              ┌──────────────┼──────────────┐
              │ 在线                        │ 离线
    ┌─────────▼─────────┐         ┌────────▼────────┐
    │ 1. Push 本地变更   │         │ 等待网络恢复     │
    │ 2. Pull 远程变更   │         │ (监听网络变化)    │
    │ 3. 更新 cursor     │         └────────┬────────┘
    │ 4. 连接 WebSocket  │                  │ 网络恢复
    └─────────┬─────────┘                  │
              │                    ┌────────▼────────┐
              │                    │ 触发同步流程     │
              └────────────────────┤ (同上)           │
                                   └─────────────────┘
```

### 3.2 详细步骤

#### 步骤 1: Push (推送本地变更)

1. 查询本地 `pending_operations` 表，获取所有未同步的操作
2. 按创建时间排序，组装为请求体
3. 调用 `POST /api/v1/sync/push`
4. 服务端逐条处理：
   - 对于 `create` 操作 → 插入新记录，写入 sync_log
   - 对于 `update` 操作 → 检查 version 是否匹配，匹配则更新，不匹配则返回冲突
   - 对于 `delete` 操作 → 标记删除（软删除或级联删除），写入 sync_log
5. 客户端收到响应后：
   - `applied` → 删除对应的 pending_operation
   - `conflict` → 保留 pending_operation，等待 pull 后重试
   - `rejected` → 删除 pending_operation（无法恢复的错误）

#### 步骤 2: Pull (拉取远程变更)

1. 从本地 `sync_state` 读取 `last_sync_cursor`
2. 调用 `GET /api/v1/sync/pull?cursor=<last_cursor>&limit=500`
3. 将返回的 `changes` 逐条写入本地数据库：
   - `create` → INSERT 到对应表
   - `update` → UPDATE 对应记录（覆盖本地数据）
   - `delete` → DELETE 对应记录
   - **重要：写入本地 DB 时不产生新的 pending_operation**
4. 更新 `last_sync_cursor` 为返回的 `next_cursor`
5. 如果 `has_more: true`，继续拉取直到 `has_more: false`

#### 步骤 3: 冲突重试

pull 完成后，对于步骤 1 中标记为 `conflict` 的 pending_operation：
1. 从本地 DB 读取该实体的最新版本
2. 以服务端版本为基础，重新应用本地修改
3. 更新 version 为服务端最新版本
4. 下次 push 时重新提交

#### 步骤 4: WebSocket 连接

1. Push/Pull 完成后，连接 WebSocket
2. 收到 `change` 消息 → 触发 Pull 拉取最新数据
3. 连接断开 → 5 秒后重连

### 3.3 首次同步（全量同步）

新设备首次登录后的同步流程：

```
App 启动 → 登录成功
    │
    ▼
GET /api/v1/sync/pull?cursor=0&limit=500
    │  (cursor=0 表示全量同步)
    ▼
服务端返回该用户可见的所有数据
(自己创建的 + 被分享的 tables + tasks)
    │
    ▼
客户端逐条写入本地 SQLite
    │
    ▼
记录 next_cursor，完成首次同步
```

## 4. 冲突解决策略

### 4.1 基于版本的乐观锁 (Primary)

- 每个实体 (table, task) 有 `version` 字段
- 更新时必须携带当前 version
- 服务端检查 version 是否匹配：
  - 匹配 → 更新成功，version += 1
  - 不匹配 → 返回冲突

### 4.2 冲突解决规则

| 场景 | 规则 |
|------|------|
| 两个设备同时更新同一字段 | Last-Write-Wins (以最新时间戳为准) |
| 两个设备同时更新不同字段 | 合并两个更新 |
| 设备 A 更新 vs 设备 B 删除 | 删除优先 |
| 同时完成同一任务 | 都标记为完成（幂等） |
| 同时取消完成同一任务 | 以最新操作为准 |

### 4.3 客户端冲突处理流程

```
收到 conflict 响应
    │
    ▼
1. Pull 最新服务端数据
    │
    ▼
2. 获取本地最新版本
    │
    ▼
3. 比较三个版本:
   - 原始版本 (Base)
   - 本地版本 (Local)
   - 服务端版本 (Server)
    │
    ├── Server == Local  → 无冲突，清理 pending_op
    │
    ├── 不同字段变更     → 合并变更，生成新 version
    │
    └── 同一字段变更     → 以更新时间戳较新的为准
    │
    ▼
4. 将合并结果保存到本地 DB
5. 生成新的 pending_operation（含合并后的数据 + 新 version）
6. 下次 push 时提交
```

## 5. 离线操作队列

### 5.1 队列表结构

```sql
CREATE TABLE pending_operations (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_type   TEXT NOT NULL,     -- 'table' | 'task' | 'table_share'
    entity_id     TEXT NOT NULL,     -- 实体 UUID
    operation     TEXT NOT NULL,     -- 'create' | 'update' | 'delete'
    payload       TEXT NOT NULL,     -- 实体完整 JSON
    created_at    INTEGER NOT NULL   -- 操作时间戳
);
```

### 5.2 队列写入时机

每次本地写操作（创建/更新/删除）都需要：
1. 写入对应的实体表
2. 写入 pending_operations 队列

这两步在同一事务中完成，保证原子性。

### 5.3 队列清理时机

- Push 成功后删除对应记录
- 冲突解决后生成新记录，删除旧记录
- App 退出时可保留，下次启动后继续同步

## 6. WebSocket 实时同步

### 6.1 连接管理

```
┌──────────┐         ┌──────────┐
│  Client  │         │  Server  │
└────┬─────┘         └────┬─────┘
     │     ws://...?token │
     │───────────────────▶│
     │                    │── 验证 JWT
     │◀───────────────────│── 注册到 Hub
     │                    │
     │     ping (30s)     │
     │───────────────────▶│
     │◀──── pong ────────│
     │                    │
     │  ◀── change push ──│── 数据变更时
     │                    │
     │  ◀── change push ──│── 其他设备变更时
```

### 6.2 消息类型

| Type | 方向 | 说明 |
|------|------|------|
| `ping` | Client → Server | 心跳 |
| `pong` | Server → Client | 心跳响应 |
| `change` | Server → Client | 数据变更通知 |
| `error` | Server → Client | 错误信息 |

### 6.3 重连策略

- 断线后延时 5 秒重连
- 每次重连延时翻倍（5s, 10s, 20s, 40s）
- 最大重连间隔 60 秒
- 重连成功后重置延时

## 7. 同步触发时机

| 触发条件 | 说明 |
|----------|------|
| App 启动 | 登录后立即执行首次同步 |
| 网络恢复 | 从离线恢复到在线 |
| WebSocket 推送 | 收到 change 消息后 2 秒 |
| 定时轮询 | 每 30 秒（仅在 WebSocket 断开时） |
| 手动触发 | 用户下拉刷新 |

## 8. 数据一致性保障

### 8.1 事务保证

- 本地写操作：实体写入 + pending_operation 写入在同一事务
- 服务端写操作：实体变更 + sync_log 写入在同一事务
- Pull 写入：所有变更在同一事务中应用

### 8.2 幂等性

- sync_log 通过 cursor (自增 ID) 保证每条变更只应用一次
- 同一个 cursor 的变更重复 pull 不会出错（INSERT OR REPLACE / UPDATE 幂等）
- 创建操作使用 INSERT OR IGNORE

### 8.3 数据校验

- 每次同步完成后，可选地进行数据校验
- 比较客户端和服务端的实体 counts 和 checksums
- 不一致时触发全量同步
