# 中间件管理平台

## 项目概述

这是一个轻量级的中间件管理平台，支持 Kafka、Elasticsearch、ZooKeeper 和 Redis 的集群管理和操作。

## 核心功能

### 中间件支持
- **Kafka** — 集群、Topic、分区、消费组、消息浏览、Broker 配置管理
- **Elasticsearch** — 集群、索引、Mapping/Settings、节点监控、索引模板、ILM 策略、Dev Console
- **ZooKeeper** — 集群、ZNode 浏览和操作、ACL 管理、集群统计
- **Redis** — 支持集群/哨兵/主从/单节点模式，KV 浏览和操作、集群统计

### 认证与权限
- JWT 无状态认证
- 基于角色的访问控制（Admin/User）
- 细粒度权限控制（按操作维度）
- Owner 权限机制（集群创建者自动拥有编辑删除权限）

## 技术栈

### 后端
- **语言**: Go
- **框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite
- **认证**: JWT (golang-jwt/jwt)
- **中间件客户端**:
  - Kafka: IBM/sarama
  - Elasticsearch: elastic/go-elasticsearch
  - ZooKeeper: go-zookeeper/zk
  - Redis: redis/go-redis

### 前端
- **框架**: React 18 + TypeScript
- **构建工具**: Vite
- **UI 库**: Ant Design
- **路由**: React Router v6
- **状态管理**: Zustand
- **HTTP 客户端**: Axios
- **代码编辑器**: Monaco Editor

## 项目结构

```
midware-mgmt/
├── backend/              # Go 后端
│   ├── cmd/server/       # 应用入口
│   ├── internal/         # 内部包
│   │   ├── api/          # HTTP handlers
│   │   ├── middleware/   # 中间件（JWT、权限、日志）
│   │   ├── model/        # 数据模型
│   │   ├── service/      # 业务逻辑
│   │   ├── repository/   # 数据访问
│   │   ├── client/       # 外部客户端封装
│   │   ├── config/       # 配置管理
│   │   └── util/         # 工具函数
│   └── migrations/       # 数据库迁移
├── frontend/             # React 前端
│   ├── src/
│   │   ├── components/   # 通用组件
│   │   ├── pages/        # 页面组件
│   │   ├── services/     # API 调用
│   │   ├── hooks/        # 自定义 Hooks
│   │   ├── store/        # 状态管理
│   │   ├── types/        # TypeScript 类型
│   │   └── utils/        # 工具函数
│   └── public/
└── docs/
    └── adr/              # 架构决策记录
```

## 架构决策

详见 `docs/adr/` 目录下的架构决策记录。

## 约定和规范

### API 设计
- 基础路径: `/api`
- 认证: `/auth/login` (无需 token)
- 其他接口: 需要 JWT token，通过 `Authorization: Bearer <token>` 携带
- 响应格式:
  - 成功: `{"data": ...}`
  - 失败: `{"error": "消息", "code": "ERROR_CODE"}`

### 权限模型
- **admin 角色**: 拥有所有权限，可管理用户
- **user 角色**: 通过细粒度权限控制访问
- **Owner 权限**: 集群创建者自动拥有该集群的编辑和删除权限

### 数据库
- SQLite 文件默认路径: `./data/midware-mgmt.db`
- 自动迁移: 应用启动时自动执行
- 默认用户: `admin/admin`

### 认证流程
1. 用户登录 → 验证凭证 → 返回 JWT token
2. 前端存储 token 到 localStorage
3. 后续请求携带 token
4. 后端中间件验证 token → 提取用户信息 → 检查权限

### 客户端连接管理
- 每个集群维护独立的客户端实例
- 使用连接池避免频繁创建连接
- 支持多种认证机制和 TLS 配置

## 开发指南

### 后端开发
- 使用 `gofmt` 格式化代码
- 错误处理: 返回明确的错误信息
- 日志记录: 使用结构化日志

### 前端开发
- 使用 TypeScript 强类型
- 使用 Prettier + ESLint 格式化代码
- 组件设计: 遵循单一职责原则
- API 调用: 统一通过 services 层

### Git 提交规范
- `feat:` 新功能
- `fix:` 修复 bug
- `docs:` 文档更新
- `refactor:` 代码重构
- `test:` 测试相关
- `chore:` 构建/工具相关

## 安全考虑

- 密码使用 bcrypt 加密存储
- JWT token 设置合理的过期时间
- 敏感信息（密码、证书）加密存储
- API 接口进行权限验证
- 防止 SQL 注入（使用 ORM）
- 前端表单验证 + 后端验证

## 性能优化

- 客户端连接复用
- 分页加载大数据集
- 前端虚拟滚动（大列表）
- 适当的缓存策略
- 索引数据库查询字段
