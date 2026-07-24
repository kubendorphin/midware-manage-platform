# ADR 001: 技术栈选择

## 状态
已接受

## 背景
需要构建一个轻量级的中间件管理平台，支持 Kafka、Elasticsearch、ZooKeeper 和 Redis 的管理。要求简单部署、易于维护、具有良好的用户体验。

## 决策

### 后端技术栈
- **语言**: Go 1.21+
- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite
- **认证**: JWT (golang-jwt/jwt)

### 前端技术栈
- **框架**: React 18 + TypeScript
- **构建工具**: Vite
- **UI 库**: Ant Design 5
- **路由**: React Router v6
- **状态管理**: Zustand
- **HTTP 客户端**: Axios
- **代码编辑器**: Monaco Editor

## 理由

### Go + Gin
- 编译成单一二进制文件，部署简单
- 高性能，内存占用小
- Gin 是成熟的 Web 框架，简单易用
- 强大的并发支持，适合处理多个集群连接

### SQLite
- 零配置，内嵌式数据库
- 轻量级，适合中小规模部署
- 支持完整的 SQL 功能
- 单文件存储，备份和迁移简单

### React + TypeScript
- React 生态成熟，组件丰富
- TypeScript 提供类型安全
- 大型社区支持

### Vite
- 快速的开发服务器启动
- 热模块替换 (HMR) 体验好
- 现代化的构建工具

### Ant Design
- 企业级 UI 设计
- 组件丰富完整
- 中文文档友好
- 开箱即用的表格、表单、弹窗等

### Zustand
- 轻量级状态管理 (1KB)
- API 简单直观
- 无需 Provider 包裹
- 支持持久化

## 后果

### 优点
- 部署简单：后端编译为单一可执行文件，前端为静态资源
- 轻量级：SQLite 无需独立数据库服务
- 开发效率高：成熟的框架和工具链
- 维护成本低：技术栈简单统一

### 缺点
- SQLite 并发写入能力有限（对于管理平台来说足够）
- 不适合超大规模部署（可后续升级为 PostgreSQL/MySQL）

## 备注
如果未来需要支持更大规模，可以将 SQLite 替换为 PostgreSQL 或 MySQL，GORM 支持无缝切换。
