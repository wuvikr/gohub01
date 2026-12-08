---
kind: external_dependency
name: Redis 缓存
slug: redis
category: external_dependency
category_hints:
    - client_constraint
scope:
    - '**'
---

### 身份与角色
- Redis 客户端，用于验证码、图形验证码等存储。

### 集成点
- `bootstrap/redis.go` 负责初始化，`pkg/redis` 提供访问入口；验证码相关 store 实现位于 `pkg/captcha/store_redis.go`、`pkg/verifycode/store_redis.go`。

### 稳定用法要点
- 连接参数来自 `.env.example`：`REDIS_HOST`、`REDIS_PORT`、`REDIS_USERNAME`、`REDIS_PASSWORD`、`REDIS_DATABASE`。