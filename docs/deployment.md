# 极空间 NAS 部署指南

## 架构

```
极空间 NAS
├── Docker
│   ├── ordertable-api (Go 后端)
│   └── ordertable-nginx (可选，Web 前端)
└── 内网穿透
    └── 公网访问 → https://your-nas.example.com
```

## 1. 部署后端

### 1.1 准备环境

极空间 NAS 的 Docker 功能位于：**应用中心 → Docker**

### 1.2 上传项目

将 `backend/` 目录上传到 NAS 共享文件夹，例如：
`/YourShare/docker/ordertable/`

### 1.3 配置环境变量

```bash
# 通过 SSH 进入 NAS，或在 Docker 管理界面设置
cd /YourShare/docker/ordertable/

# 创建环境变量文件
cp .env.example .env
# 编辑 .env，设置 JWT_SECRET
nano .env
```

### 1.4 启动服务

```bash
docker-compose up -d
```

### 1.5 验证

```bash
curl http://localhost:8080/api/v1/sync/status
```

## 2. 部署 Flutter Web (可选)

### 2.1 构建

```bash
cd app
flutter build web --release
```

### 2.2 上传

将 `app/build/web/` 目录上传到 NAS：
`/YourShare/docker/ordertable/web/`

### 2.3 使用 Nginx

取消 `docker-compose.yml` 中 Nginx 部分的注释，然后重启：
```bash
docker-compose up -d
```

## 3. 配置内网穿透

### 3.1 方式一：极空间自带 DDNS

1. 进入极空间管理界面 → **网络设置** → **DDNS**
2. 配置域名（或使用极空间提供的免费域名）
3. 设置端口转发：外网端口 → NAS 内网 8080

### 3.2 方式二：frp (如果极空间不支持)

在 NAS 上另部署 frp 客户端，将 8080 端口暴露到公网。

## 4. 客户端配置

### Android

1. 安装 APK（通过 USB 或下载链接）
2. 打开 App → 设置 → 填写服务器地址（你的公网域名）
3. 注册/登录

### Windows

1. 下载 Windows 安装包
2. 安装后启动
3. 设置 → 填写服务器地址
4. 登录

### Web

直接访问：`https://your-nas.example.com`

## 5. 安全建议

1. **修改默认 JWT 密钥**：在 `.env` 中设置强密码
2. **启用 HTTPS**：配置 SSL 证书（Let's Encrypt 或自签）
3. **设置防火墙规则**：限制访问来源 IP
4. **定期备份数据库**：
   ```bash
   cp /YourShare/docker/ordertable/data/ordertable.db /YourShare/backup/ordertable_$(date +%Y%m%d).db
   ```
5. **定期清理同步日志**（在 Go 代码中已内置自动清理逻辑）
