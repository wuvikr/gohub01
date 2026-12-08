---
kind: logging_system
name: 基于 zap + lumberjack 的日志系统
category: logging_system
scope:
    - '**'
source_files:
    - pkg/logger/logger.go
    - pkg/logger/logger_util.go
    - pkg/logger/gorm_logger.go
    - etc/log.go
    - bootstrap/logger.go
    - app/http/middlewares/logger.go
    - app/http/middlewares/recovery.go
    - bootstrap/database.go
---

## 1. 使用的框架与工具

- 核心日志库：`go.uber.org/zap`（结构化日志、Level、Encoder、WriteSyncer）。
- 日志轮转：`gopkg.in/natefinch/lumberjack.v2`，按大小/数量/天数滚动并可选压缩。
- HTTP 层日志中间件：基于 `github.com/gin-gonic/gin` 的 `gin.HandlerFunc`。
- GORM 集成：通过自定义 `GormLogger` 实现 `gorm.io/gorm/logger.Interface`，将 SQL 语句、耗时、受影响行数等字段输出到同一 zap logger。

## 2. 关键文件

- `pkg/logger/logger.go` — 全局 `*zap.Logger` 单例、初始化入口 `InitLogger`、编码器 `getEncoder`、写入器 `getLogWriter`。
- `pkg/logger/logger_util.go` — 包级便捷函数 `Warn/Error/Debug/Info/ErrorStr` 以及 `DebugJson/InfoJson/WarnJson/ErrorJson`，统一以 `moduleName` 作为第一个 field key 记录模块名。
- `pkg/logger/gorm_logger.go` — `GormLogger` 结构体及 `LogMode/Error/Info/Warn/Trace` 方法，慢查询阈值默认 `200ms`。
- `etc/log.go` — 通过 `init()` 向 `pkg/config` 注册 `log.*` 配置项（`level/type/filename/max_size/max_backup/max_age/compress`），默认值来自环境变量 `LOG_LEVEL/LOG_TYPE/LOG_NAME/LOG_MAX_SIZE/LOG_MAX_BACKUP/LOG_MAX_AGE/LOG_COMPRESS`。
- `bootstrap/logger.go` — `SetupLogger()` 从 `config.MustGet` 读取上述配置并调用 `logger.InitLogger`。
- `app/http/middlewares/logger.go` — Gin 请求日志中间件，记录 status、method+URL、query、ip、user-agent、耗时、request_body/response_body，并按状态码分级别输出。
- `app/http/middlewares/recovery.go` — panic 恢复中间件，使用 `logger.Error` 记录堆栈。
- `main.go` — 启动时首先调用 `bootstrap.SetupLogger()`，确保后续所有组件都能访问全局 logger。

## 3. 架构与约定

### 3.1 初始化顺序
应用启动流程为：加载配置 → `bootstrap.SetupLogger()` → 初始化数据库/Redis → 注册路由 → 启动 HTTP。日志必须在其他组件之前初始化，因为 `pkg/database`、`pkg/redis`、`pkg/mail` 等都在初始化过程中直接调用 `logger.Error/Debug/Info`。

### 3.2 全局单例
`pkg/logger` 包内暴露一个包级变量 `var Logger *zap.Logger`，并通过 `zap.ReplaceGlobals(Logger)` 替换 zap 的全局实例，使 `zap.L()` 也能指向该实例。

### 3.3 编码格式与环境区分
- `getEncoder()` 根据 `config.MustGet[string]("app.env") == "local"` 分支选择编码器：
  - `local`：`zapcore.NewConsoleEncoder` + `CapitalColorLevelEncoder`（终端彩色高亮）。
  - 非 local：`zapcore.NewJSONEncoder`（生产 JSON 格式）。
- 公共字段键固定为：`time`、`level`、`logger`、`caller`、`message`、`stacktrace`；时间格式为 `2006-01-02 15:04:05`；级别大写；Caller 使用短路径。
- `zap.AddCaller()` + `zap.AddCallerSkip(1)` 用于修正封装一层后的调用行号；`zap.AddStacktrace(zap.ErrorLevel)` 仅在 Error 及以上打印堆栈。

### 3.4 写入目标（sink）
- `getLogWriter()` 根据 `log.type` 决定文件名：`daily` 时将 `logs.log` 替换为 `YYYY-MM-DD.log`。
- 写入器使用 `lumberjack.Logger`，参数来自 `log.filename/max_size/max_backup/max_age/compress`。
- `local` 环境使用 `zapcore.NewMultiWriteSyncer` 同时输出到 `os.Stdout` 和文件；非 local 仅输出到文件。

### 3.5 GORM 日志集成
`GormLogger.Trace` 在每次 SQL 执行后记录结构化字段：`sql`、`time`（耗时）、`rows`（影响行数）。当 `err != nil` 时：
- 若错误是 `gormlogger.ErrRecordNotFound`，输出 `Warn("Database ErrRecordNotFound", ...)`；
- 否则追加 `zap.Error(err)` 并以 `Error("Database Error", ...)` 输出。
慢查询判断：`elapsed > SlowThreshold`（默认 200ms）时输出 `Warn("Database Slow Log", ...)`；最后无条件以 `Debug("Database Query", ...)` 输出所有 SQL。
注意：`bootstrap/database.go` 中实际传入的是 `logger.Default.LogMode(logger.Info)`（GORM 内置 logger），而非 `pkg/logger.GormLogger`，因此当前 GORM SQL 日志走的是 GORM 默认实现，未接入本项目的 zap 输出。

### 3.6 HTTP 中间件日志
`middlewares.Logger()` 包装 `gin.ResponseWriter` 捕获响应体，对 POST/PUT/DELETE 额外记录 `request_body` 与 `response_body`。状态码映射：
- `4xx` → `logger.Warn("HTTP WARNING" + status, ...)`
- `5xx` → `logger.Error("HTTP ERROR" + status, ...)`
- 其余 → `logger.Debug("HTTP ACCESS LOG", ...)`

### 3.7 业务层调用约定
业务代码通过 `pkg/logger` 提供的便捷函数调用，第一个参数为模块名（如 `"captcha.NewCaptcha().GenerateCaptcha()"`、`"发送邮件信息"`、`"redis connect error"`），后续以 `zap.Field` 形式附加结构化字段。`ErrorStr(moduleName, message string)` 是字符串消息的快捷方式，内部转为 `zap.String("msg", message)`。

## 4. 约定与约束

- **日志级别**：由 `log.level` 配置项（环境变量 `LOG_LEVEL`，默认 `debug`）经 `zapcore.Level.UnmarshalText` 解析；解析失败时在控制台打印提示并要求修改 `etc/log.go` 中的 `log.level`。
- **日志类型**：`log.type` 支持 `single`（单文件）与 `daily`（按日期生成 `YYYY-MM-DD.log`）。
- **日志文件路径**：`log.filename`（环境变量 `LOG_NAME`，默认 `storage/logs/logs.log`），配合 `max_size`(M)、`max_backup`、`max_age`(天)、`compress` 由 lumberjack 管理。
- **环境差异**：`app.env == "local"` 时同时输出到 stdout 并使用彩色控制台编码器；生产环境仅写文件并使用 JSON 编码器。
- **结构化字段键**：统一使用 `time`、`level`、`logger`、`caller`、`message`、`stacktrace`，新增字段应遵循相同命名风格。
- **模块名**：所有 `pkg/logger` 便捷函数均以 `moduleName` 作为首个 field key，便于按模块过滤日志。
- **慢查询阈值**：`GormLogger.SlowThreshold` 默认 `200ms`，超过阈值以 Warn 级别输出 `Database Slow Log`。
- **调用者信息**：启用 `AddCaller` 与 `AddCallerSkip(1)`，调用点显示为相对包路径（如 `types/converter.go:17`）。
- **堆栈输出**：仅在 `ErrorLevel` 及以上级别附带 stacktrace。
- **GORM 日志接入现状**：`bootstrap/database.go` 使用 `logger.Default.LogMode(logger.Info)`，未使用 `pkg/logger.GormLogger`，因此 SQL 日志未进入本项目 zap 输出管线（这是一个可改进点）。
