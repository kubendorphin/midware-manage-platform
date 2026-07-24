# ADR 002: 权限模型设计

## 状态
已接受

## 背景
需要设计一个灵活的权限系统，支持：
1. 管理员拥有所有权限
2. 普通用户通过细粒度权限控制
3. 资源创建者自动拥有该资源的编辑和删除权限

## 决策

### 角色设计
- **admin**: 管理员角色，拥有所有权限，可管理用户
- **user**: 普通用户角色，通过权限表控制访问

### 权限粒度
按操作维度划分权限：
- `<service>.<resource>.<action>`
- 例如：`kafka.cluster.create`、`kafka.topic.delete`、`elasticsearch.index.edit`

### Owner 权限机制
- 每个集群记录创建者的 `owner_id`
- 权限检查逻辑：
  1. 如果是 admin，直接通过
  2. 如果是资源的 owner，允许编辑和删除
  3. 否则检查用户是否拥有对应的细粒度权限

### 数据库设计
```sql
-- 用户表
users (id, username, password_hash, role)

-- 权限表（预定义权限常量）
permissions (id, code, name, category, description)

-- 用户权限关联表
user_permissions (id, user_id, permission_id)

-- 集群表（示例）
kafka_clusters (id, name, ..., owner_id)
```

### 中间件实现
- `RequireAdmin()`: 要求 admin 角色
- `RequirePermission(code)`: 检查用户是否有指定权限（admin 自动通过）
- `RequireOwnerOrPermission(ownerGetter, code)`: 检查是否是 owner 或有权限

## 理由

### 简单灵活
- 两种角色足够覆盖大部分场景
- 细粒度权限支持精确控制
- Owner 机制避免了复杂的 RBAC 系统

### 易于扩展
- 新增服务只需添加新的权限常量
- 可以后续扩展为更复杂的 RBAC

### 用户友好
- 用户创建的资源默认可以管理，符合直觉
- 管理员可以为其他用户授权

## 后果

### 优点
- 实现简单，易于理解
- 权限检查性能好（数据库查询简单）
- 满足大部分企业内部使用场景

### 缺点
- 不支持用户组（可后续扩展）
- 不支持权限继承（对于管理平台非必需）

## 备注
如果未来需要更复杂的权限模型（如用户组、权限继承），可以引入 Casbin 等权限框架。
