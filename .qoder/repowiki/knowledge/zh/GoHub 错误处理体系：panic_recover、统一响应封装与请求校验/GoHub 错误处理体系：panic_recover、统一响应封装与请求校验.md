---
kind: error_handling
name: GoHub 错误处理体系：panic/recover、统一响应封装与请求校验
category: error_handling
scope:
    - '**'
source_files:
    - app/http/middlewares/recovery.go
    - pkg/response/response.go
    - app/requests/requests.go
    - app/http/controllers/api/v1/auth/verify_code_controller.go
    - pkg/captcha/store_redis.go
    - pkg/config/config.go
    - bootstrap/database.go
    - main.go
    - pkg/logger/gorm_logger.go
---

## 1. 使用的系统与模式

该仓库没有定义统一的业务错误码枚举或自定义 error 类型，而是采用 Go 标准库 `errors` + Gin 中间件 + 统一响应包（`pkg/response`）的组合方式处理错误。核心手段包括：

- **panic / recover**：通过 `app/http/middlewares/recovery.go` 中的 `Recovery()` Gin 中间件集中捕获所有未处理的 panic。
- **统一响应封装**：`pkg/response/response.go` 提供 `Error`、`Abort500`、`BadRequest`、`ValidationFailed`、`Success`、`JSON` 等函数，作为控制器向客户端返回错误的唯一出口。
- **请求校验失败**：`app/requests/requests.go` 基于 `govalidator` 做参数校验，校验失败时调用 `response.BadRequest` / `response.ValidationFailed`。
- **GORM 日志层错误判断**：`pkg/logger/gorm_logger.go` 使用 `errors.Is(err, gormlogger.ErrRecordNotFound)` 判断 GORM 的“记录不存在”错误。

## 2. 关键文件

- `app/http/middlewares/recovery.go` — 全局 panic 恢复中间件，是仓库中唯一的 `recover()` 入口。
- `pkg/response/response.go` — 统一 HTTP 错误响应封装。
- `app/requests/requests.go` — JSON 绑定与 govalidator 校验失败时的错误返回。
- `app/http/controllers/api/v1/auth/verify_code_controller.go` — 控制器中直接 `errors.New(...)` 并调用 `response.Abort500` 的典型用法。
- `pkg/captcha/store_redis.go` — 基础设施层返回 `errors.New(...)` 的错误示例。
- `pkg/config/config.go` — 配置加载阶段使用 `panic(fmt.Sprintf(...))` 表达不可恢复的配置错误。
- `bootstrap/database.go` — 数据库类型不支持时使用 `panic("database type is not supported")`。
- `main.go` — 启动阶段 `panic(err)` 传播初始化错误。

## 3. 架构与约定

### 3.1 Panic 恢复策略（recovery 中间件）

`Recovery()` 中间件在 `defer` 中使用 `recover()` 捕获 panic，并按以下分支处理：

1. **连接中断判定**：通过 `errors.As` 将 panic 值断言为 `*net.OpError`，再进一步用 `errors.As` 包装为 `*os.SyscallError`，检查错误字符串是否包含 `broken pipe` 或 `connection reset by peer`。命中则视为“客户端主动断开”，仅记录日志并通过 `c.Error(err.(error))` + `c.Abort()` 终止处理，不写回状态码（因为连接已关闭）。
2. **其他 panic**：记录结构化日志（含时间、错误对象、原始 HTTP 请求 dump、堆栈），然后调用 `response.Abort500(c, errors.New("panic recovery"))` 返回 500。

这意味着：**只有 `Recovery()` 这一个地方负责兜底 panic**，业务代码不应自行 `recover()`。

### 3.2 统一响应封装

`pkg/response` 提供固定签名的响应函数，HTTP 状态码由封装函数决定：

| 函数 | HTTP 状态码 | 用途 |
| --- | --- | --- |
| `JSON(c, data)` | 200 | 成功数据 |
| `Success(c)` | 200 | 无具体返回值的成功操作 |
| `Error(c, err)` | 422 UnprocessableEntity | 通用业务错误（message + error 字段） |
| `Abort500(c, err)` | 500 Internal Server Error | 服务器内部错误（如第三方发送失败） |
| `BadRequest(c, err)` | 400 Bad Request | JSON 解析失败 |
| `ValidationFailed(c, errs)` | 422 UnprocessableEntity | 表单验证失败（返回 errors map） |

### 3.3 请求校验错误路径

`app/requests/requests.go` 的 `Validator` 函数承担两类错误：

- `c.ShouldBindJSON` 失败 → `response.BadRequest(c, err)`。
- govalidator 校验失败 → `response.ValidationFailed(c, errs)`，返回 `url.Values` 形式的错误映射。

### 3.4 业务层的错误构造方式

当前业务层（以 `verify_code_controller.go` 为例）在遇到下游失败时，直接使用 `errors.New("发送短信失败")` 创建临时错误，再交给 `response.Abort500`。也就是说：**错误信息以字面量字符串形式内联在控制器中**，没有统一的错误码或错误类型定义。

### 3.5 启动阶段的 panic 约定

`pkg/config/config.go` 在配置文件缺失、加载失败、配置项不存在/类型转换失败时均使用 `panic(fmt.Sprintf(...))`；`bootstrap/database.go` 对不支持的数据库类型同样 `panic`；`main.go` 在启动初始化失败时 `panic(err)`。这些属于**进程级不可恢复错误**，由运行环境（如 supervisor / systemd）接管重启。

## 4. 观察到的约定与约束

- **panic 只用于不可恢复的启动期错误**：配置加载、数据库类型不支持、主程序初始化失败等场景使用 `panic`，其余业务错误应通过 `error` 返回值向上冒泡并在控制器中转换为 `response.*` 响应。
- **全局 panic 兜底只有一个**：`app/http/middlewares/recovery.go` 是唯一使用 `recover()` 的位置，且对 `net.OpError` 做了特殊分支处理。
- **对外错误响应必须经过 `pkg/response`**：控制器中所有 HTTP 错误都通过 `response.Error` / `response.Abort500` / `response.BadRequest` / `response.ValidationFailed` 返回，保证响应体结构一致（`message` + `error` 或 `errors` 字段）。
- **错误比较使用 `errors.Is` / `errors.As`**：仓库中仅在两处显式使用——`recovery.go` 用 `errors.As` 识别 `*net.OpError` / `*os.SyscallError`，`pkg/logger/gorm_logger.go` 用 `errors.Is` 判断 `gormlogger.ErrRecordNotFound`。
- **基础设施层返回裸 `errors.New`**：`pkg/captcha/store_redis.go` 返回 `errors.New("无法存储验证码答案")`，上层控制器据此返回 500，说明底层错误以简单字符串形式传递，没有自定义 error 类型。
- **没有统一的错误码枚举或 sentinel error 集合**：仓库中未发现类似 `ErrCodeXxx` 常量或 `var ErrXxx = errors.New(...)` 的集中定义，错误语义分散在控制器字面量中。
- **GORM 记录不存在错误被显式忽略**：`pkg/logger/gorm_logger.go` 中若 `errors.Is(err, gormlogger.ErrRecordNotFound)` 成立，则跳过日志输出，避免把正常的“查不到”当作错误记录。
