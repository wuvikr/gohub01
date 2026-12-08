---
kind: configuration_system
name: 基于 Viper + .env 的环境配置系统
category: configuration_system
scope:
    - '**'
source_files:
    - pkg/config/config.go
    - main.go
    - etc/app.go
    - etc/database.go
    - etc/redis.go
    - etc/log.go
    - etc/mail.go
    - etc/sms.go
    - etc/captcha.go
    - etc/verifycode.go
    - .env.example
---

## 概述

GoHub 使用 `spf13/viper` 作为底层配置库，配合 `.env` 文件与环境变量前缀，实现“环境变量 → 配置文件 → 默认值”的三层加载。所有业务子系统的配置项在 `etc/` 目录下通过 `init()` 注册到全局 `pkg/config` 单例中，由 `main.go` 统一启动加载。

## 核心组件

- **`pkg/config/config.go`**：封装 viper 实例、配置函数注册表 `ConfigFuncs`，以及泛型读取 API `Get[T]` / `GetWithDefault[T]` / `MustGet[T]`。
- **`etc/*.go`**：每个子系统一个文件（`app.go`、`database.go`、`redis.go`、`log.go`、`mail.go`、`sms.go`、`captcha.go`、`verifycode.go`），在 `init()` 中调用 `config.Add(name, func() map[string]any)` 注册命名空间。
- **`main.go`**：解析 `--env` 命令行参数，调用 `config.InitConfig(env)`，随后依次初始化 logger / DB / Redis / Gin 路由。
- **`.env.example`**：提供全部可配置键的模板。

## 加载顺序与优先级

`pkg/config` 的 `init()` 完成以下基础设置：

1. `viper.SetConfigType("env")` — 指定 env 格式。
2. `viper.AddConfigPath(".")` — 从当前工作目录查找。
3. `viper.SetEnvPrefix("appenv")` — 环境变量名以 `APPENV_` 为前缀。
4. `viper.AutomaticEnv()` — 自动将环境变量映射到已注册的 key。

`InitConfig(env)` 的执行流程：

1. `loadEnv(envSuffix)`：若传入非空 `envSuffix`，则要求 `.env.<suffix>` 文件存在（不存在直接 `panic`）；否则回退到 `.env`。随后 `viper.ReadInConfig()` 加载文件并 `viper.WatchConfig()` 开启热重载。
2. 遍历 `ConfigFuncs`，对每个 name 执行其闭包，把返回的 `map[string]any` 写入 viper（`viper.Set(name, fn())`）。

因此实际优先级为：**环境变量（含 `APPENV_` 前缀） > .env 文件中的同名键 > 各 `etc/*.go` 中 `GetWithDefault` 提供的默认值**。注意 `AddConfigPath(".")` 使 viper 优先查找当前目录下的 `.env`，而 `SetEnvPrefix("appenv")` 仅影响环境变量名前缀，不影响 `.env` 文件内的键名——`.env` 文件中应写不带前缀的键（如 `APP_ENV`），这与 `bootstrap/database.go` 等读取路径一致。

## 配置命名空间约定

| 命名空间 | 来源文件 | 说明 |
|---|---|---|
| `app` | `etc/app.go` | name / env / debug / key / url / port / timezone |
| `database` | `etc/database.go` | type / mysql.* / sqlite.db_file |
| `redis` | `etc/redis.go` | host / port / username / password / db |
| `log` | `etc/log.go` | level / type / filename / max_size / max_backup / max_age / compress |
| `mail` | `etc/mail.go` | smtp.* / from.* |
| `sms` | `etc/sms.go` | aliyun.* |
| `captcha` | `etc/captcha.go` | height / width / length / maxskew / dotcount / expire_time / debug_expire_time / testing_key |
| `verifycode` | `etc/verifycode.go` | code_length / expire_time / debug_* |

## 读取 API 与类型约束

`ConfigValue` 接口限定支持的泛型类型：`string | int | int64 | float64 | bool | map[string]string`。`Get[T]` 内部使用 `spf13/cast` 做运行时类型转换；类型不匹配时返回 `(零值, false)`。

- `Get[T](path)` — 返回值和是否成功。
- `GetWithDefault[T](path, defaultValue)` — 缺失时返回默认值。
- `MustGet[T](path)` — 缺失或类型错误时 `panic`。

各子系统按需要选择 API：`redis.go` 对必填项使用 `MustGet[string]`（如 `REDIS_HOST`、`REDIS_PORT`），其余可选项使用 `GetWithDefault`。

## 启动编排中的配置消费

`main.go` 固定顺序：`flag.Parse()` → `config.InitConfig(env)` → `bootstrap.SetupLogger()` → `bootstrap.SetupDB()` → `bootstrap.SetupRedis()` → `gin.SetMode(gin.ReleaseMode)` → `bootstrap.SetupRoute(r)` → `r.Run(":" + config.MustGet[string]("app.port"))`。

`etc/app.go` 中 `env` 字段默认值为 `"production"`，但 `main.go` 强制 `gin.SetMode(gin.ReleaseMode)`，即 Gin 始终运行在 release 模式，与 `APP_DEBUG` 无关。

## 关键约束与约定

1. **新增配置必须走 `etc/<name>.go` 的 `init()` + `config.Add(...)`**，否则不会进入 `InitConfig` 的批量注册阶段。
2. **`.env.<suffix>` 文件必须存在**：`loadEnv` 在检测到 `envSuffix` 非空时会 `os.Stat` 检查，不存在则 `panic`。
3. **环境变量前缀为 `APPENV_`**：例如 `APPENV_APP_ENV` 会覆盖 `.env` 中的 `APP_ENV`。
4. **`.env` 文件内键名不带 `APPENV_` 前缀**，与 `.env.example` 保持一致（如 `APP_ENV`、`DB_HOST`）。
5. **配置键路径使用点号分隔**：如 `app.name`、`database.mysql.host`、`sms.aliyun.template_code`，对应 viper 的嵌套 map 结构。
6. **支持热重载**：`viper.WatchConfig()` 已启用，但 `etc/*.go` 的闭包只在 `InitConfig` 时执行一次，运行时修改 `.env` 不会重新计算 `etc` 闭包，需配合外部机制刷新。
7. **`map[string]string` 是唯一的 map 支持类型**：`Get[map[string]string]` 可用，其他 map 类型会被拒绝。
8. **`TIMEZONE` 未加 `APP_` 前缀**：`etc/app.go` 中 `timezone` 读取的是 `TIMEZONE` 而非 `APP_TIMEZONE`，属于特例，需注意一致性。
9. **`app.env` 默认值为 `"production"`**，但 `main.go` 未使用该值控制 Gin 模式，Gin 模式硬编码为 `ReleaseMode`。

## 依赖

- `github.com/spf13/viper` — 配置加载与监听。
- `github.com/spf13/cast` — 运行时类型转换。
- `go.mod` 中声明了上述依赖。
