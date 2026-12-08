---
kind: build_system
name: GoHub 构建系统：go mod + justfile + air 开发工作流
category: build_system
scope:
    - '**'
source_files:
    - .justfile
    - .air.toml
    - go.mod
    - main.go
    - .env.example
---

## 1. 使用的构建系统与工具

本项目是一个 Go HTTP 服务，采用 Go 官方模块体系（`go.mod` / `go.sum`）管理依赖，没有 Makefile、Dockerfile、CI YAML 或 shell 构建脚本。本地开发与运行通过两个轻量级工具完成：

- **just**：通过根目录的 `.justfile` 定义命令别名。
- **air**：通过根目录的 `.air.toml` 配置热重载开发服务器。

运行时入口为 `main.go`，使用标准库 `flag` 解析 `--env` 参数以选择环境变量文件（如 `.env.test`），随后按固定顺序调用 `config.InitConfig` → `bootstrap.SetupLogger` → `bootstrap.SetupDB` → `bootstrap.SetupRedis` → `gin.SetMode(gin.ReleaseMode)` → `bootstrap.SetupRoute(r)` → `r.Run(...)`。

## 2. 关键文件

- `.justfile`：just 命令定义，包含 `run`（`go run main.go`）与 `rundev`（`go run main.go --env=dev`）两条命令，默认任务为 `just --list`。
- `.air.toml`：air 热重载配置，编译命令为 `go build -o ./tmp/main .`，二进制输出到 `./tmp/main`，启动入口为 `./tmp/main --env=dev`；排除 `assets, tmp, vendor, testdata` 目录与 `_test.go` 文件。
- `go.mod`：声明 module `github.com/wuvikr/gohub01`，Go 版本 `1.27`，toolchain `go1.27.4`，依赖包括 `gin-gonic/gin`、`gorm.io/gorm`、`redis/go-redis/v9`、`spf13/viper`、`go.uber.org/zap`、`mojocn/base64Captcha`、阿里云短信 SDK 等。
- `main.go`：应用唯一入口，负责命令行参数解析与初始化编排。
- `.env.example`：环境变量模板（供开发者复制为 `.env`）。

## 3. 架构与约定

- **无 Makefile/Dockerfile/CI**：仓库未提供 Makefile、Dockerfile、GitHub Actions / GitLab CI 等持续集成配置，也没有 `build*.sh` 之类的构建脚本。构建产物仅由 `go build` 直接生成到 `./tmp/main`（air 配置中指定）。
- **依赖版本锁定**：所有第三方依赖通过 `go.mod` 的 `require` 段显式声明并随 `go.sum` 提交，未使用 vendor 目录（`.air.toml` 中的 `exclude_dir` 包含 `vendor`，说明项目不期望本地 vendoring）。
- **环境切换通过命令行参数**：`main.go` 用 `flag.StringVar(&env, "env", ...)` 接收 `--env`，再传给 `config.InitConfig(env)`，从而加载对应 `.env.<name>` 文件。air 的 `entrypoint` 硬编码为 `--env=dev`，即开发模式默认使用 `.env.dev`。
- **Gin 发布模式**：`main.go` 在启动时强制设置 `gin.SetMode(gin.ReleaseMode)`，无论传入哪个 env 文件都进入 release 模式。
- **端口来自配置**：服务监听端口取自 `config.MustGet[string]("app.port")`，而非硬编码。
- **日志与中间件**：`bootstrap` 包集中初始化 logger、DB、Redis 并注册 Gin 路由与全局中间件；业务控制器位于 `app/http/controllers/api/v1`，请求校验位于 `app/requests`。

## 4. 约定与约束

- 开发运行方式：`just run`（等价于 `go run main.go`）或 `just rundev`（等价于 `go run main.go --env=dev`）。
- 热重载开发：`air` 会执行 `go build -o ./tmp/main .` 并在文件变更时重启 `./tmp/main --env=dev`，构建错误写入 `build-errors.log`。
- 环境变量文件命名约定：`--env=<name>` 对应 `.env.<name>`（见 `main.go` 中 flag 帮助文本说明）。
- 构建目标单一：只有一个可执行入口 `main.go`，无多 binary 或子命令分发逻辑。
- 未实现跨平台交叉编译、容器化镜像构建或自动化发布流程——这些在当前仓库中不存在，属于待补充项。
