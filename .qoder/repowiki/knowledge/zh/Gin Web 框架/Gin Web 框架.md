---
kind: external_dependency
name: Gin Web 框架
slug: gin
category: external_dependency
category_hints:
    - framework_behavior
scope:
    - '**'
---

### 身份与角色
- Go HTTP 框架，作为本项目 Web 层基础。

### 集成点
- `app/http/controllers/api/v1/base_api_controller.go` 中定义 BaseController，封装请求解析、响应统一格式等通用逻辑，业务控制器继承它。

### 稳定用法要点
- 项目采用 controller 分层结构（`app/http/controllers/api/v1/*`），路由集中在 `routes/api.go`，中间件在 `app/http/middlewares/`；新增接口应遵循该约定。