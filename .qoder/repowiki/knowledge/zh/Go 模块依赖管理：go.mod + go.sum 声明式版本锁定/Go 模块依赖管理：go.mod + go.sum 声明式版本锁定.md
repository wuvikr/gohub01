---
kind: dependency_management
name: Go 模块依赖管理：go.mod + go.sum 声明式版本锁定
category: dependency_management
scope:
    - '**'
source_files:
    - go.mod
    - go.sum
    - main.go
---

## 1. 使用的系统/方法

本项目采用 Go 官方模块系统（Go Modules）进行第三方依赖管理，核心文件为根目录的 `go.mod` 与 `go.sum`。未使用 vendor 目录、`GOPRIVATE` 私有代理或自定义 GOPROXY，也未见 `package.json` 等前端包管理器配置。

- 模块路径：`github.com/wuvikr/gohub01`
- Go 语言版本：`go 1.27`，并显式指定 `toolchain go1.27.4`（强制工具链版本）
- 依赖声明方式：`require` 块中直接列出所有顶层依赖及其精确语义化版本号

## 2. 关键文件

- `go.mod`：模块声明、Go/toolchain 版本、`require` 依赖列表（含 direct 与 indirect 两类）
- `go.sum`：依赖校验和（由 `go mod tidy` 生成，用于构建时完整性校验）
- `main.go`：应用入口，通过 `_ "github.com/wuvikr/gohub01/etc"` 空导入触发 `etc/*.go` 中的 `init()` 完成配置注册，间接引入各子包依赖

## 3. 架构与约定

- **集中式声明**：所有第三方库在 `go.mod` 的 `require` 段内以 `module version` 形式声明，无分散的 `import` 之外的版本来源。
- **direct / indirect 分层**：`go.mod` 将直接依赖（如 `gin-gonic/gin`、`gorm.io/gorm`、`redis/go-redis/v9`、`spf13/viper`、`alibabacloud-go/dysmsapi-20170525` 等）与间接依赖（`// indirect` 注释标记）分开列出，便于人工维护与升级。
- **版本锁定**：每个依赖均带精确版本（如 `v1.10.0`、`v1.25.12`、`v9.7.0`），而非分支或 latest，保证可重复构建。
- **工具链锁定**：`toolchain go1.27.4` 确保不同开发者/CI 环境使用相同 Go 编译器版本。
- **启动期初始化模式**：`main.go` 通过空导入 `etc` 包触发其 `init()` 函数完成配置加载，从而把依赖初始化逻辑下沉到 `pkg/config` 与各 `etc/*.go` 子配置文件中，业务层仅消费已初始化的全局单例。

## 4. 约定与约束

- **依赖更新方式**：应通过 `go get <module>@<version>` 或 `go mod tidy` 修改 `go.mod` 与 `go.sum`；仓库中未发现自动化依赖升级脚本或 Dependabot/Renovate 配置文件。
- **私有仓库/代理**：`go.mod` 中未出现 `replace` 指令、`proxy` 或 `GOPRIVATE` 相关配置，说明项目未对接私有 Go 模块代理或镜像源。
- **vendor 策略**：仓库根目录不存在 `vendor/` 目录，依赖从远程 Go 模块代理下载后缓存至本地 `GOPATH/pkg/mod`，构建产物不携带依赖源码。
- **版本一致性约束**：`go.sum` 必须随 `go.mod` 一起提交（`.gitignore` 未忽略它），任何 `go get`/`go mod tidy` 改动需同时提交两文件以保证 CI 可复现。
- **Go 版本约束**：`go.mod` 顶部 `go 1.27` 与 `toolchain go1.27.4` 共同构成最低语言版本与工具链版本门槛，低于该版本的 Go 将无法解析该模块。

## 5. 主要依赖一览（direct）

| 用途 | 模块 | 版本 |
|---|---|---|
| HTTP 框架 | `github.com/gin-gonic/gin` | v1.10.0 |
| ORM | `gorm.io/gorm` + `gorm.io/driver/mysql` + `gorm.io/driver/sqlite` | v1.25.12 / v1.5.7 |
| Redis | `github.com/redis/go-redis/v9` | v9.7.0 |
| 配置 | `github.com/spf13/viper` + `cast` | v1.19.0 / v1.6.0 |
| 日志 | `go.uber.org/zap` + `lumberjack.v2` | v1.27.0 / v2.2.1 |
| 验证码 | `github.com/mojocn/base64Captcha` | v1.3.8 |
| 短信 | `github.com/alibabacloud-go/dysmsapi-20170525/v4` | v4.1.1 |
| 邮件 | `gopkg.in/gomail.v2` | v2.0.0-20160411212932-... |
| 请求校验 | `github.com/thedevsaddam/govalidator` | v1.9.10 |
