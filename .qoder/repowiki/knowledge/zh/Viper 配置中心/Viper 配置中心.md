---
kind: external_dependency
name: Viper 配置中心
slug: viper
category: external_dependency
category_hints:
    - framework_behavior
scope:
    - '**'
---

### 身份与角色
- 配置加载库，统一从环境变量 / 配置文件读取应用配置。

### 集成点
- `pkg/config/config.go` 对外暴露 `MustGet[T](key)` 等类型安全取值方法，所有模块通过 `config.MustGet[string]("xxx")` 获取配置。

### 稳定用法要点
- 配置键命名采用点号分隔（如 `database.mysql.host`、`sms.aliyun.access_key_id`、`mail.smtp.host`），与环境变量名（大写+下划线）一一对应。