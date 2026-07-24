# 中间件管理平台实现计划

## 项目概述

构建一个轻量级中间件管理平台，支持 Kafka、Elasticsearch、ZooKeeper 和 Redis 的集群管理和操作。

## 架构设计

### 整体结构

```
midware-mgmt/
├── backend/                    # Go 后端
│   ├── cmd/
│   │   └── server/
│   │       └── main.go        # 应用入口
│   ├── internal/
│   │   ├── api/               # HTTP handlers
│   │   │   ├── auth/          # 认证相关接口
│   │   │   ├── kafka/         # Kafka 管理接口
│   │   │   ├── elasticsearch/ # ES 管理接口
│   │   │   ├── zookeeper/     # ZK 管理接口
│   │   │   ├── redis/         # Redis 管理接口
│   │   │   └── user/          # 用户管理接口
│   │   ├── middleware/        # 中间件（JWT、权限、日志）
│   │   ├── model/             # 数据模型
│   │   ├── service/           # 业务逻辑层
│   │   │   ├── kafka/
│   │   │   ├── elasticsearch/
│   │   │   ├── zookeeper/
│   │   │   ├── redis/
│   │   │   ├── auth/
│   │   │   └── user/
│   │   ├── repository/        # 数据访问层
│   │   ├── client/            # 外部客户端封装
│   │   │   ├── kafka/
│   │   │   ├── elasticsearch/
│   │   │   ├── zookeeper/
│   │   │   └── redis/
│   │   ├── config/            # 配置管理
│   │   └── util/              # 工具函数
│   ├── migrations/            # 数据库迁移脚本
│   ├── go.mod
│   └── go.sum
├── frontend/                   # React 前端
│   ├── public/
│   ├── src/
│   │   ├── components/        # 通用组件
│   │   ├── pages/             # 页面组件
│   │   │   ├── Auth/          # 登录页
│   │   │   ├── Kafka/         # Kafka 管理页面
│   │   │   ├── Elasticsearch/ # ES 管理页面
│   │   │   ├── ZooKeeper/     # ZK 管理页面
│   │   │   ├── Redis/         # Redis 管理页面
│   │   │   └── User/          # 用户管理页面
│   │   ├── services/          # API 调用
│   │   ├── hooks/             # 自定义 Hooks
│   │   ├── store/             # 状态管理（Zustand）
│   │   ├── types/             # TypeScript 类型定义
│   │   ├── utils/             # 工具函数
│   │   ├── App.tsx
│   │   └── index.tsx
│   ├── package.json
│   └── tsconfig.json
├── docs/
│   ├── adr/                   # 架构决策记录
│   └── agents/                # Agent 配置
├── CLAUDE.md
├── CONTEXT.md                 # 项目上下文文档
└── README.md
```

## 实现分阶段

### Phase 1: 项目初始化和基础架构（优先级：最高）

**目标：** 搭建项目骨架、数据库模型、认证系统

#### 1.1 后端初始化
- 创建 Go 模块和目录结构
- 配置 Gin 框架
- 配置 GORM + SQLite
- 定义数据库模型：
  - User（用户表）
  - Role（角色表：admin/user）
  - Permission（权限表：细粒度权限）
  - UserRole（用户角色关联）
  - UserPermission（用户权限关联）
  - Cluster（集群表：通用字段 + 类型区分）
  - KafkaCluster、ESCluster、ZKCluster、RedisCluster（特定配置）
- 实现数据库迁移

#### 1.2 认证系统
- JWT token 生成和验证
- 登录接口 `/auth/login`
- JWT 中间件：验证 token
- 权限中间件：检查用户权限
- 默认用户创建（admin/admin）

#### 1.3 用户管理 API（管理员功能）
- `GET /api/users` - 列出用户
- `POST /api/users` - 创建用户
- `PUT /api/users/:id` - 更新用户
- `DELETE /api/users/:id` - 删除用户
- `GET /api/users/:id/permissions` - 获取用户权限
- `PUT /api/users/:id/permissions` - 更新用户权限

#### 1.4 前端初始化
- 创建 React + TypeScript + Vite 项目
- 配置路由（React Router）
- 配置状态管理（Zustand 或 Context）
- 配置 UI 库（Ant Design 或 Material-UI）
- 配置 HTTP 客户端（Axios）+ JWT 拦截器
- 创建登录页面
- 创建布局组件（Header、Sidebar、Content）

### Phase 2: Kafka 管理（优先级：高）

#### 2.1 Kafka 客户端封装
- 连接管理（支持多种认证方式）
- Admin API 封装
- Consumer API 封装
- Producer API 封装（用于消息浏览）

#### 2.2 Kafka 集群管理
- `GET /api/kafka/clusters` - 列出集群
- `POST /api/kafka/clusters` - 创建集群
- `PUT /api/kafka/clusters/:id` - 更新集群
- `DELETE /api/kafka/clusters/:id` - 删除集群
- `GET /api/kafka/clusters/:id/brokers` - 获取 Broker 列表

#### 2.3 Topic 管理
- `GET /api/kafka/clusters/:id/topics` - Topic 列表
- `POST /api/kafka/clusters/:id/topics` - 创建 Topic
- `DELETE /api/kafka/clusters/:id/topics/:name` - 删除 Topic
- `GET /api/kafka/clusters/:id/topics/:name` - Topic 详情（分区信息）
- `GET /api/kafka/clusters/:id/topics/:name/config` - Topic 配置
- `PUT /api/kafka/clusters/:id/topics/:name/config` - 更新 Topic 配置

#### 2.4 分区操作
- `POST /api/kafka/clusters/:id/topics/:name/partitions` - 增加分区
- `PUT /api/kafka/clusters/:id/topics/:name/replicas` - 调整副本数
- `GET /api/kafka/clusters/:id/topics/:name/assignment` - 查看分区分配
- `PUT /api/kafka/clusters/:id/topics/:name/assignment` - 更新分区分配
- `POST /api/kafka/clusters/:id/topics/:name/reassign` - 分区迁移

#### 2.5 消费组管理
- `GET /api/kafka/clusters/:id/consumer-groups` - 消费组列表
- `GET /api/kafka/clusters/:id/consumer-groups/:name` - 消费组详情（Lag）
- `DELETE /api/kafka/clusters/:id/consumer-groups/:name` - 删除消费组
- `POST /api/kafka/clusters/:id/consumer-groups/:name/reset-offsets` - 重置偏移量

#### 2.6 消息浏览
- `GET /api/kafka/clusters/:id/topics/:name/messages` - 查询消息（按偏移量/时间戳）

#### 2.7 Broker 配置
- `GET /api/kafka/clusters/:id/brokers/:id/config` - 查看 Broker 配置
- `PUT /api/kafka/clusters/:id/brokers/:id/config` - 更新 Broker 配置

#### 2.8 前端页面
- 集群管理页面
- Topic 列表和详情页面
- 分区管理页面
- 消费组管理页面
- 消息浏览器
- Broker 配置页面

### Phase 3: Elasticsearch 管理（优先级：高）

#### 3.1 ES 客户端封装
- HTTP/HTTPS 连接
- 认证支持
- TLS 验证跳过选项

#### 3.2 ES 集群管理
- `GET /api/elasticsearch/clusters` - 列出集群
- `POST /api/elasticsearch/clusters` - 创建集群
- `PUT /api/elasticsearch/clusters/:id` - 更新集群
- `DELETE /api/elasticsearch/clusters/:id` - 删除集群
- `GET /api/elasticsearch/clusters/:id/health` - 集群健康状态

#### 3.3 索引管理
- `GET /api/elasticsearch/clusters/:id/indices` - 索引列表
- `POST /api/elasticsearch/clusters/:id/indices/:name/open` - 打开索引
- `POST /api/elasticsearch/clusters/:id/indices/:name/close` - 关闭索引
- `DELETE /api/elasticsearch/clusters/:id/indices/:name` - 删除索引
- `POST /api/elasticsearch/clusters/:id/indices/bulk-delete` - 批量删除
- `POST /api/elasticsearch/clusters/:id/indices/bulk-close` - 批量关闭

#### 3.4 Mapping 和 Settings
- `GET /api/elasticsearch/clusters/:id/indices/:name/mapping` - 获取 Mapping
- `PUT /api/elasticsearch/clusters/:id/indices/:name/mapping` - 更新 Mapping
- `GET /api/elasticsearch/clusters/:id/indices/:name/settings` - 获取 Settings
- `PUT /api/elasticsearch/clusters/:id/indices/:name/settings` - 更新 Settings

#### 3.5 节点信息
- `GET /api/elasticsearch/clusters/:id/nodes` - 节点列表（含资源使用率）

#### 3.6 索引模板
- `GET /api/elasticsearch/clusters/:id/templates` - 模板列表
- `POST /api/elasticsearch/clusters/:id/templates` - 创建模板
- `PUT /api/elasticsearch/clusters/:id/templates/:name` - 更新模板
- `DELETE /api/elasticsearch/clusters/:id/templates/:name` - 删除模板
- `POST /api/elasticsearch/clusters/:id/templates/bulk-delete` - 批量删除

#### 3.7 ILM 策略
- `GET /api/elasticsearch/clusters/:id/ilm/policies` - 策略列表
- `POST /api/elasticsearch/clusters/:id/ilm/policies` - 创建策略
- `PUT /api/elasticsearch/clusters/:id/ilm/policies/:name` - 更新策略
- `DELETE /api/elasticsearch/clusters/:id/ilm/policies/:name` - 删除策略
- `POST /api/elasticsearch/clusters/:id/ilm/policies/bulk-delete` - 批量删除

#### 3.8 Dev Console
- `POST /api/elasticsearch/clusters/:id/console` - 代理 ES 请求

#### 3.9 前端页面
- 集群管理页面
- 索引管理页面（含 Mapping/Settings 编辑器）
- 节点监控页面
- 索引模板管理页面
- ILM 策略管理页面
- Dev Console 页面（Monaco Editor）

### Phase 4: ZooKeeper 管理（优先级：中）

#### 4.1 ZK 客户端封装
- 连接管理（支持 SASL 认证）
- ZNode 操作封装

#### 4.2 ZK 集群管理
- `GET /api/zookeeper/clusters` - 列出集群
- `POST /api/zookeeper/clusters` - 创建集群
- `PUT /api/zookeeper/clusters/:id` - 更新集群
- `DELETE /api/zookeeper/clusters/:id` - 删除集群
- `GET /api/zookeeper/clusters/:id/stats` - 集群统计

#### 4.3 ZNode 操作
- `GET /api/zookeeper/clusters/:id/nodes` - 获取子节点（树状结构）
- `GET /api/zookeeper/clusters/:id/nodes/:path` - 获取节点数据和 Stat
- `POST /api/zookeeper/clusters/:id/nodes` - 创建节点
- `PUT /api/zookeeper/clusters/:id/nodes/:path` - 更新节点数据
- `DELETE /api/zookeeper/clusters/:id/nodes/:path` - 删除节点
- `GET /api/zookeeper/clusters/:id/nodes/:path/acl` - 获取 ACL
- `PUT /api/zookeeper/clusters/:id/nodes/:path/acl` - 设置 ACL

#### 4.4 前端页面
- 集群管理页面
- ZNode 浏览器（树形结构 + 详情面板）
- 集群统计页面

### Phase 5: Redis 管理（优先级：中）

#### 5.1 Redis 客户端封装
- 支持集群/哨兵/主从/单节点模式
- 连接池管理

#### 5.2 Redis 集群管理
- `GET /api/redis/clusters` - 列出集群
- `POST /api/redis/clusters` - 创建集群
- `PUT /api/redis/clusters/:id` - 更新集群
- `DELETE /api/redis/clusters/:id` - 删除集群
- `GET /api/redis/clusters/:id/info` - 集群信息统计

#### 5.3 KV 操作
- `GET /api/redis/clusters/:id/keys` - 获取 Key 列表（支持 pattern 搜索）
- `GET /api/redis/clusters/:id/keys/:key` - 获取 Key 值和类型
- `POST /api/redis/clusters/:id/keys` - 创建/更新 Key
- `DELETE /api/redis/clusters/:id/keys/:key` - 删除 Key
- `GET /api/redis/clusters/:id/keys/:key/ttl` - 获取 TTL
- `PUT /api/redis/clusters/:id/keys/:key/ttl` - 设置 TTL

#### 5.4 前端页面
- 集群管理页面
- Key 浏览器（搜索、分页、类型图标）
- Key 编辑器（支持 String/Hash/List/Set/ZSet）
- 集群统计页面

### Phase 6: 权限系统集成（优先级：中）

#### 6.1 权限定义
定义权限常量：
- `kafka.cluster.create/edit/delete`
- `kafka.topic.create/edit/delete`
- `kafka.consumer_group.delete/reset`
- `elasticsearch.cluster.create/edit/delete`
- `elasticsearch.index.create/edit/delete`
- `zookeeper.cluster.create/edit/delete`
- `zookeeper.node.create/edit/delete`
- `redis.cluster.create/edit/delete`
- `redis.key.create/edit/delete`

#### 6.2 Owner 权限实现
- 在集群创建时记录 `owner_id`
- 在权限检查中间件中判断：如果是 owner，自动放行编辑/删除操作
- 普通用户无 owner 权限需要管理员授予

#### 6.3 前端权限控制
- 根据用户权限显示/隐藏按钮和菜单
- 在状态管理中存储当前用户的权限列表

### Phase 7: 优化和完善（优先级：低）

#### 7.1 错误处理
- 统一错误响应格式
- 前端错误提示和处理

#### 7.2 日志系统
- 操作日志记录
- 请求日志中间件

#### 7.3 性能优化
- 客户端连接池
- 缓存频繁查询的数据
- 前端分页和虚拟滚动

#### 7.4 测试
- 单元测试（核心业务逻辑）
- API 集成测试

#### 7.5 部署
- Docker 镜像构建
- Docker Compose 配置
- 部署文档

## 技术选型细节

### 后端依赖

```go
require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v5 v5.2.0
    gorm.io/gorm v1.25.5
    gorm.io/driver/sqlite v1.5.4
    github.com/IBM/sarama v1.42.1          // Kafka 客户端
    github.com/elastic/go-elasticsearch/v8 v8.11.1  // ES 客户端
    github.com/go-zookeeper/zk v1.0.3      // ZooKeeper 客户端
    github.com/redis/go-redis/v9 v9.3.0    // Redis 客户端
    golang.org/x/crypto v0.17.0            // 密码加密
)
```

### 前端依赖

```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "react-router-dom": "^6.20.0",
    "antd": "^5.12.0",
    "@ant-design/icons": "^5.2.6",
    "axios": "^1.6.2",
    "zustand": "^4.4.7",
    "@monaco-editor/react": "^4.6.0"
  },
  "devDependencies": {
    "@types/react": "^18.2.43",
    "@types/react-dom": "^18.2.17",
    "@vitejs/plugin-react": "^4.2.1",
    "typescript": "^5.3.3",
    "vite": "^5.0.8"
  }
}
```

## 数据库模型设计

### 用户和权限表

```sql
-- users 表
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',  -- 'admin' or 'user'
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

-- permissions 表（权限常量）
CREATE TABLE permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code VARCHAR(100) UNIQUE NOT NULL,  -- 如 'kafka.topic.create'
    name VARCHAR(100) NOT NULL,
    category VARCHAR(50) NOT NULL,      -- 'kafka', 'elasticsearch' 等
    description TEXT
);

-- user_permissions 表（用户权限关联）
CREATE TABLE user_permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE,
    UNIQUE(user_id, permission_id)
);
```

### 集群表

```sql
-- kafka_clusters 表
CREATE TABLE kafka_clusters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    brokers TEXT NOT NULL,              -- JSON array: ["host1:9092", "host2:9092"]
    auth_type VARCHAR(20) NOT NULL,     -- 'PLAINTEXT', 'SASL_PLAIN', 'SCRAM_SHA_256', etc.
    username VARCHAR(100),
    password VARCHAR(255),
    ca_cert TEXT,                       -- TLS CA 证书
    owner_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users(id)
);

-- elasticsearch_clusters 表
CREATE TABLE elasticsearch_clusters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    nodes TEXT NOT NULL,                -- JSON array: ["http://host1:9200"]
    username VARCHAR(100),
    password VARCHAR(255),
    skip_tls_verify BOOLEAN DEFAULT FALSE,
    owner_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users(id)
);

-- zookeeper_clusters 表
CREATE TABLE zookeeper_clusters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    servers TEXT NOT NULL,              -- JSON array: ["host1:2181"]
    auth_scheme VARCHAR(20),            -- 'digest' for DIGEST-MD5
    auth_data VARCHAR(255),             -- 'username:password'
    owner_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users(id)
);

-- redis_clusters 表
CREATE TABLE redis_clusters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    mode VARCHAR(20) NOT NULL,          -- 'cluster', 'sentinel', 'replication', 'standalone'
    addresses TEXT NOT NULL,            -- JSON array: ["host1:6379"]
    password VARCHAR(255),
    master_name VARCHAR(100),           -- for sentinel mode
    database INTEGER DEFAULT 0,         -- for standalone/replication
    owner_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (owner_id) REFERENCES users(id)
);
```

## API 路由设计

```
# 认证
POST   /auth/login

# 用户管理（仅 admin）
GET    /api/users
POST   /api/users
GET    /api/users/:id
PUT    /api/users/:id
DELETE /api/users/:id
GET    /api/users/:id/permissions
PUT    /api/users/:id/permissions

# Kafka
GET    /api/kafka/clusters
POST   /api/kafka/clusters
GET    /api/kafka/clusters/:id
PUT    /api/kafka/clusters/:id
DELETE /api/kafka/clusters/:id
GET    /api/kafka/clusters/:id/topics
POST   /api/kafka/clusters/:id/topics
GET    /api/kafka/clusters/:id/topics/:name
DELETE /api/kafka/clusters/:id/topics/:name
... (详见 Phase 2)

# Elasticsearch
GET    /api/elasticsearch/clusters
POST   /api/elasticsearch/clusters
... (详见 Phase 3)

# ZooKeeper
GET    /api/zookeeper/clusters
POST   /api/zookeeper/clusters
... (详见 Phase 4)

# Redis
GET    /api/redis/clusters
POST   /api/redis/clusters
... (详见 Phase 5)
```

## 实现顺序建议

1. **Phase 1（基础架构）** — 必须首先完成，其他功能依赖于此
2. **Phase 2（Kafka）** — 功能最复杂，优先实现
3. **Phase 3（Elasticsearch）** — 功能第二复杂
4. **Phase 4（ZooKeeper）** 和 **Phase 5（Redis）** — 可并行或按需
5. **Phase 6（权限集成）** — 在主要功能完成后集成
6. **Phase 7（优化）** — 最后进行

## 关键实现细节

### JWT 认证流程

1. 用户登录 → 验证用户名密码 → 生成 JWT token（包含 user_id、role）
2. 前端存储 token 到 localStorage
3. 所有 API 请求携带 `Authorization: Bearer <token>`
4. 后端中间件验证 token → 解析出 user_id 和 role → 放入 context
5. 权限中间件检查用户是否有权限执行操作

### Owner 权限检查逻辑

```go
func CheckPermission(requiredPerm string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetInt("user_id")
        role := c.GetString("role")
        
        // Admin 拥有所有权限
        if role == "admin" {
            c.Next()
            return
        }
        
        // 检查是否是资源 Owner（如果适用）
        resourceOwnerID := getResourceOwnerID(c) // 从路径参数中获取
        if resourceOwnerID == userID {
            c.Next()
            return
        }
        
        // 检查用户是否有该权限
        if hasPermission(userID, requiredPerm) {
            c.Next()
            return
        }
        
        c.JSON(403, gin.H{"error": "Forbidden"})
        c.Abort()
    }
}
```

### Kafka 客户端连接管理

- 使用连接池模式，每个集群维护一个 Admin Client
- 支持多种 SASL 机制：PLAIN、SCRAM-SHA-256、SCRAM-SHA-512
- TLS 支持：读取 CA 证书，配置 TLS Config

### 前端状态管理

使用 Zustand 管理全局状态：

```typescript
interface AppState {
  user: User | null;
  permissions: string[];
  token: string | null;
  setAuth: (user: User, token: string, permissions: string[]) => void;
  logout: () => void;
  hasPermission: (perm: string) => boolean;
}
```

### 错误处理

后端统一错误响应格式：

```json
{
  "error": "错误消息",
  "code": "ERROR_CODE",
  "details": {}
}
```

## 开发约定

1. **代码风格** — Go 使用 `gofmt`，TypeScript 使用 Prettier + ESLint
2. **提交信息** — 使用约定式提交格式：`feat:`, `fix:`, `docs:` 等
3. **分支策略** — 功能分支从 `main` 拉取，完成后合并回 `main`
4. **API 响应格式** — 成功：`{data: ...}`，失败：`{error: ...}`
5. **日期时间** — 后端统一使用 UTC，前端展示时转换为本地时区

## 待确认事项

1. **前端 UI 库选择** — Ant Design 还是 Material-UI？（建议 Ant Design，中文文档好）
2. **状态管理** — Zustand 还是 Context API？（建议 Zustand，简单高效）
3. **后端配置方式** — 环境变量还是配置文件？（建议环境变量 + 默认值）
4. **SQLite 文件路径** — 默认 `./data/midware-mgmt.db` 可以吗？
5. **前端开发服务器端口** — 5173（Vite 默认），后端端口 8080 可以吗？

## 预估工作量

| Phase | 预估时间 |
|-------|---------|
| Phase 1: 基础架构 | 2-3 天 |
| Phase 2: Kafka 管理 | 5-7 天 |
| Phase 3: Elasticsearch 管理 | 4-5 天 |
| Phase 4: ZooKeeper 管理 | 2-3 天 |
| Phase 5: Redis 管理 | 2-3 天 |
| Phase 6: 权限集成 | 1-2 天 |
| Phase 7: 优化和测试 | 2-3 天 |
| **总计** | **18-26 天** |

## 下一步

确认架构设计和实现顺序后，开始实现 Phase 1。
