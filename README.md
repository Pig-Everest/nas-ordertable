# 每日事项表 (Daily OrderTable)

全平台待办事项管理应用，支持 **Web / Android / Windows** 三端运行。
数据由家庭 **极空间 NAS** 提供存储和同步服务，支持离线操作和多人/家庭协作。

## 特性

- ✅ 全平台支持 (Web / Android / Windows) — Flutter 单代码库
- 📴 离线优先 — 断网也能用，联网自动同步
- 👨‍👩‍👧‍👦 多人协作 — 家庭共享事项表，权限管理
- 🔄 实时同步 — WebSocket 推送 + REST API
- 🎨 美观易用 — Material Design 3
- 🐳 Docker 部署 — 一键部署到 NAS

## 项目结构

```
nas-ordertable/
├── backend/          # Go 后端 API 服务
├── app/              # Flutter 跨平台应用
├── docs/             # 设计文档
│   ├── architecture.md      # 系统架构
│   ├── api-spec.md          # API 规范
│   ├── database-schema.md   # 数据库设计
│   └── sync-protocol.md     # 同步协议
└── README.md
```

## 快速开始

### 前置要求

- **Go** 1.22+
- **Flutter** 3.x+ (含 Dart)
- **Docker** & Docker Compose (用于部署)

### 后端开发

```bash
cd backend
go mod tidy
go run cmd/server/main.go
# 服务运行在 http://localhost:8080
```

### Flutter 应用

```bash
cd app
flutter pub get

# 生成 drift 数据库代码 (首次或 schema 变更后运行)
dart run build_runner build --delete-conflicting-outputs

# Web 开发
flutter run -d chrome

# Android
flutter run -d android

# Windows
flutter run -d windows
```

构建发布版本：

```bash
# Web
flutter build web --release

# Android APK
flutter build apk --release

# Windows
flutter build windows --release
```

### Docker 部署 (NAS)

```bash
cd backend
docker-compose up -d
# API 服务运行在 8080 端口
```

## 配置

后端通过环境变量配置：

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `SERVER_PORT` | 服务端口 | `8080` |
| `DB_PATH` | SQLite 数据库路径 | `./data/ordertable.db` |
| `JWT_SECRET` | JWT 签名密钥 | (必填) |
| `CORS_ORIGINS` | 允许的跨域来源 | `*` |

## 文档

- [系统架构](docs/architecture.md)
- [API 规范](docs/api-spec.md)
- [数据库设计](docs/database-schema.md)
- [同步协议](docs/sync-protocol.md)

## License

MIT
