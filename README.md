# 中间件管理平台

一个轻量级的中间件管理平台，支持 Kafka、Elasticsearch、ZooKeeper 和 Redis 的集群管理和操作。

## 功能特性

### Kafka
- **集群管理** — 支持 PLAINTEXT、SASL/PLAIN、SCRAM-SHA-256/512 及 SSL 变体，多节点配置和 TLS 证书
- **Topic 管理** — 创建、删除、查看详情（分区、副本、Leader、磁盘大小）
- **分区操作** — 增加分区、调整副本数、查看/编辑分区分配、分区迁移
- **Topic 配置** — 动态查看和更新配置，支持重置为默认值
- **消费组** — 查看 Lag、删除消费组、重置偏移量（最早/最新/时间戳/指定偏移）
- **消息浏览** — 按偏移量或时间戳跨分区查询消息
- **Broker 配置** — 查看和动态更新 Broker 配置

### Elasticsearch
- **集群管理** — 支持 HTTP/HTTPS、用户名密码认证、TLS 跳过验证、多节点
- **索引管理** — 查看健康状态、Open/Close/删除索引、批量操作
- **Mapping 与 Settings** — JSON 编辑器查看和修改
- **节点监控** — 展示角色、CPU、内存、磁盘使用率
- **索引模板** — 创建、更新、删除、批量操作
- **ILM 策略** — 生命周期管理策略的增删改查
- **Dev Console** — 直接发送 HTTP 请求到 ES 集群

### ZooKeeper
- **集群管理** — 支持 DIGEST-MD5 SASL 认证
- **ZNode 浏览** — 树状导航、查看数据、Stat 元数据和 ACL
- **ZNode 操作** — 创建、更新、删除节点，设置 ACL
- **集群统计** — 查看集群统计信息

### Redis
- **集群管理** — 支持集群/哨兵/主从/单节点模式
- **KV 浏览** — 查看和搜索 Key，支持多种数据类型
- **KV 操作** — 创建、更新、删除 Key，设置 TTL
- **集群统计** — 查看集群信息统计

### 用户与权限管理
- **JWT 认证** — 无状态登录认证
- **角色控制** — Admin 拥有全部权限，User 通过细粒度权限控制
- **权限粒度** — 按操作维度授权（增删改操作）
- **Owner 权限** — 集群创建者自动拥有编辑和删除权限
- **用户管理** — 仅管理员可操作用户增删改

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端语言 | Go |
| HTTP 框架 | Gin |
| ORM | GORM |
| 数据库 | SQLite |
| 认证 | JWT |
| 前端框架 | React 18 + TypeScript |
| 构建工具 | Vite |
| UI 库 | Ant Design |
| 状态管理 | Zustand |

## 快速开始

### 前置要求

- Go 1.21+
- Node.js 18+
- pnpm (或 npm/yarn)

### 后端启动

```bash
cd backend
go mod download
go run cmd/server/main.go
```

后端服务默认运行在 `http://localhost:8080`

### 前端启动

```bash
cd frontend
pnpm install
pnpm dev
```

前端服务默认运行在 `http://localhost:5173`

### 默认账号

- 用户名: `admin`
- 密码: `admin`

## 配置

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PORT` | 后端服务端口 | `8080` |
| `DB_PATH` | SQLite 数据库文件路径 | `./data/midware-mgmt.db` |
| `JWT_SECRET` | JWT 签名密钥 | 随机生成 |
| `JWT_EXPIRE_HOURS` | JWT 过期时间（小时） | `24` |

## API 文档

API 基础路径: `/api`

### 认证

- `POST /auth/login` — 用户登录

### 用户管理（仅 Admin）

- `GET /api/users` — 用户列表
- `POST /api/users` — 创建用户
- `PUT /api/users/:id` — 更新用户
- `DELETE /api/users/:id` — 删除用户
- `GET /api/users/:id/permissions` — 获取用户权限
- `PUT /api/users/:id/permissions` — 更新用户权限

### Kafka / Elasticsearch / ZooKeeper / Redis

详见代码中的 API 路由定义。

## 部署

### Docker 部署（待实现）

```bash
docker build -t midware-mgmt .
docker run -p 8080:8080 -v ./data:/app/data midware-mgmt
```

### Docker Compose（待实现）

```bash
docker-compose up -d
```

## 开发

### 项目结构

详见 `CONTEXT.md`

### 贡献指南

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feat/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送到分支 (`git push origin feat/amazing-feature`)
5. 创建 Pull Request

## 许可证

MIT License

## 作者

kubendorphin
