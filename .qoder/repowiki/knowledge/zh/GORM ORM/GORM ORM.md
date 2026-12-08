---
kind: external_dependency
name: GORM ORM
slug: gorm
category: external_dependency
category_hints:
    - client_constraint
scope:
    - '**'
---

### 身份与角色
- Go ORM，配合 mysql/sqlite 驱动使用。

### 集成点

### 稳定用法要点
- 支持两种后端：`database.type=mysql` 时 DSN 拼接含 `charset=utf8mb4&parseTime=True&multiStatements=true&loc=Local`；`database.type=sqlite` 时使用 `database.sqlite.db_file` 指定文件路径。默认日志模式为 `logger.Info`。