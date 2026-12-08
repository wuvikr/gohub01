# API 参考文档

<cite>
**本文引用的文件**   
- [main.go](file://main.go)
- [routes/api.go](file://routes/api.go)
- [app/http/controllers/api/v1/auth/signup_controller.go](file://app/http/controllers/api/v1/auth/signup_controller.go)
- [app/http/controllers/api/v1/auth/verify_code_controller.go](file://app/http/controllers/api/v1/auth/verify_code_controller.go)
- [app/http/controllers/api/v1/base_api_controller.go](file://app/http/controllers/api/v1/base_api_controller.go)
- [app/requests/requests.go](file://app/requests/requests.go)
- [app/requests/signup_request.go](file://app/requests/signup_request.go)
- [app/requests/verify_code_email.go](file://app/requests/verify_code_email.go)
- [app/requests/verify_code_phone.go](file://app/requests/verify_code_phone.go)
- [pkg/response/response.go](file://pkg/response/response.go)
- [pkg/captcha/captcha.go](file://pkg/captcha/captcha.go)
- [pkg/verifycode/verifycode.go](file://pkg/verifycode/verifycode.go)
- [etc/app.go](file://etc/app.go)
- [etc/sms.go](file://etc/sms.go)
- [etc/mail.go](file://etc/mail.go)
- [etc/verifycode.go](file://etc/verifycode.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能与速率限制](#性能与速率限制)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：调试与监控](#附录：调试与监控)

## 简介
本文件为 GoHub01 的 RESTful API 参考文档，聚焦于 v1 版本的用户认证相关接口，包括手机号/邮箱是否已注册、图片验证码获取、以及通过手机号或邮箱发送验证码。文档涵盖 HTTP 方法、URL 模式、请求/响应格式、错误处理策略、安全考虑、版本信息、常见用例、客户端实现建议与性能优化技巧，并提供调试与监控方法。

## 项目结构
- 入口与初始化：应用启动时加载配置、初始化日志、数据库、Redis，并设置 Gin 路由。
- 路由定义：所有 v1 接口统一在 /v1 下，认证相关接口位于 /v1/auth。
- 控制器层：包含用户注册前校验（手机号/邮箱是否存在）和验证码相关操作（生成图片验证码、发送短信/邮件验证码）。
- 请求验证：统一的 JSON 绑定与字段校验，返回标准化错误。
- 通用响应：统一的 JSON 成功/失败/验证失败/服务器错误响应。
- 第三方能力：图片验证码（base64Captcha + Redis）、短信（阿里云）、邮件（SMTP）、验证码存储（Redis）。

```mermaid
graph TB
A["main.go<br/>应用启动"] --> B["bootstrap.SetupRoute<br/>注册路由"]
B --> C["routes/api.go<br/>/v1 路由组"]
C --> D["auth.SignupController<br/>手机号/邮箱存在性检查"]
C --> E["auth.VerifyCodeController<br/>图片验证码/发送验证码"]
E --> F["pkg/captcha<br/>生成与校验图片验证码"]
E --> G["pkg/verifycode<br/>生成与发送短信/邮件验证码"]
G --> H["pkg/sms<br/>阿里云短信"]
G --> I["pkg/mail<br/>SMTP 邮件"]
D --> J["app/models/user<br/>用户模型查询"]
D --> K["pkg/response<br/>统一响应"]
E --> K
```

**图表来源**
- [main.go:13-53](file://main.go#L13-L53)
- [routes/api.go:8-29](file://routes/api.go#L8-L29)
- [app/http/controllers/api/v1/auth/signup_controller.go:11-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L38)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:15-64](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L64)
- [pkg/captcha/captcha.go:12-63](file://pkg/captcha/captcha.go#L12-L63)
- [pkg/verifycode/verifycode.go:15-104](file://pkg/verifycode/verifycode.go#L15-L104)
- [pkg/response/response.go:10-50](file://pkg/response/response.go#L10-L50)

**章节来源**
- [main.go:13-53](file://main.go#L13-L53)
- [routes/api.go:8-29](file://routes/api.go#L8-L29)

## 核心组件
- 路由注册：/v1/auth 下的子路由集中管理认证相关端点。
- 控制器：
  - SignupController：提供手机号/邮箱是否已注册的查询。
  - VerifyCodeController：提供图片验证码展示、短信验证码发送、邮件验证码发送。
- 请求验证：统一的 Validator 封装，负责 JSON 绑定与规则校验，返回结构化错误。
- 响应封装：统一的成功、失败、验证失败、服务器错误响应格式。
- 验证码服务：
  - 图片验证码：基于 base64Captcha，使用 Redis 存储，支持测试环境跳过验证。
  - 业务验证码：生成 6 位数字码，存入 Redis，支持开发环境固定码与特殊号码/邮箱跳过发送。
- 外部集成：阿里云短信、SMTP 邮件。

**章节来源**
- [routes/api.go:8-29](file://routes/api.go#L8-L29)
- [app/http/controllers/api/v1/auth/signup_controller.go:11-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L38)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:15-64](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L64)
- [app/requests/requests.go:12-41](file://app/requests/requests.go#L12-L41)
- [pkg/response/response.go:10-50](file://pkg/response/response.go#L10-L50)
- [pkg/captcha/captcha.go:12-63](file://pkg/captcha/captcha.go#L12-L63)
- [pkg/verifycode/verifycode.go:15-104](file://pkg/verifycode/verifycode.go#L15-L104)

## 架构总览
下图展示了从客户端到控制器的调用链，以及验证码与消息通道的交互流程。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Router as "Gin 路由(/v1)"
participant Ctrl as "VerifyCodeController"
participant Captcha as "pkg/captcha"
participant VC as "pkg/verifycode"
participant SMS as "pkg/sms(阿里云)"
participant Mail as "pkg/mail(SMTP)"
participant Resp as "pkg/response"
Client->>Router : GET /v1/auth/verify-codes/captcha
Router->>Ctrl : ShowCaptcha()
Ctrl->>Captcha : GenerateCaptcha()
Captcha-->>Ctrl : {id, b64s}
Ctrl->>Resp : Success(JSON)
Resp-->>Client : {captcha_id, captcha_image}
Client->>Router : POST /v1/auth/verify-codes/phone
Router->>Ctrl : SendUsingPhone()
Ctrl->>VC : SendSMS(phone)
alt 非生产且特殊号码
VC-->>Ctrl : true(跳过发送)
else 正常发送
VC->>SMS : Send(phone, template, code)
SMS-->>VC : bool
end
Ctrl->>Resp : Success(JSON)
Resp-->>Client : {success : true,message : "操作成功"}
Client->>Router : POST /v1/auth/verify-codes/email
Router->>Ctrl : SendUsingEmail()
Ctrl->>VC : SendEmail(email)
alt 非生产且特殊邮箱
VC-->>Ctrl : nil(跳过发送)
else 正常发送
VC->>Mail : Send({from,to,subject,html})
Mail-->>VC : error
end
Ctrl->>Resp : Success(JSON)
Resp-->>Client : {success : true,message : "操作成功"}
```

**图表来源**
- [routes/api.go:8-29](file://routes/api.go#L8-L29)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:20-64](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L64)
- [pkg/captcha/captcha.go:48-63](file://pkg/captcha/captcha.go#L48-L63)
- [pkg/verifycode/verifycode.go:38-104](file://pkg/verifycode/verifycode.go#L38-L104)
- [pkg/response/response.go:10-50](file://pkg/response/response.go#L10-L50)

## 详细接口说明

### 通用约定
- 基础路径：/v1
- 认证方式：当前未启用鉴权中间件；如需鉴权，可在路由组上挂载中间件。
- Content-Type：JSON 请求需设置 application/json。
- 响应格式：
  - 成功：{ success: true, message: "操作成功" }
  - 验证失败：{ message: "请求验证不通过，具体请查看 errors", errors: {...} }
  - 解析错误：{ message: "请求解析错误...", errors: "..."}
  - 服务器错误：{ message: "服务器内部错误，请稍后再试", error: "..." }

**章节来源**
- [routes/api.go:8-29](file://routes/api.go#L8-L29)
- [pkg/response/response.go:10-50](file://pkg/response/response.go#L10-L50)

### 手机号是否已注册
- 方法：POST
- URL：/v1/auth/signup/phone/exist
- 请求体：
  - phone: string，必填，11 位数字
- 响应体：
  - exist: boolean
- 错误：
  - 参数校验失败：422，errors 包含字段级错误
  - 其他异常：500

**章节来源**
- [routes/api.go:14-18](file://routes/api.go#L14-L18)
- [app/http/controllers/api/v1/auth/signup_controller.go:15-26](file://app/http/controllers/api/v1/auth/signup_controller.go#L15-L26)
- [app/requests/signup_request.go:9-26](file://app/requests/signup_request.go#L9-L26)
- [app/requests/requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [pkg/response/response.go:38-50](file://pkg/response/response.go#L38-L50)

### 邮箱是否已注册
- 方法：POST
- URL：/v1/auth/signup/email/exist
- 请求体：
  - email: string，必填，邮箱格式，长度 4~30
- 响应体：
  - exist: boolean
- 错误：
  - 参数校验失败：422，errors 包含字段级错误
  - 其他异常：500

**章节来源**
- [routes/api.go:17-18](file://routes/api.go#L17-L18)
- [app/http/controllers/api/v1/auth/signup_controller.go:28-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L28-L38)
- [app/requests/signup_request.go:28-47](file://app/requests/signup_request.go#L28-L47)
- [app/requests/requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [pkg/response/response.go:38-50](file://pkg/response/response.go#L38-L50)

### 获取图片验证码
- 方法：GET
- URL：/v1/auth/verify-codes/captcha
- 请求体：无
- 响应体：
  - captcha_id: string
  - captcha_image: string（Base64 编码的图片数据）
- 错误：
  - 生成失败：500，error 包含错误信息

**章节来源**
- [routes/api.go:20-22](file://routes/api.go#L20-L22)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:20-33](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L33)
- [pkg/captcha/captcha.go:48-52](file://pkg/captcha/captcha.go#L48-L52)
- [pkg/response/response.go:31-36](file://pkg/response/response.go#L31-L36)

### 发送手机验证码
- 方法：POST
- URL：/v1/auth/verify-codes/phone
- 请求体：
  - phone: string，必填，11 位数字
  - captcha_id: string，必填
  - captcha_answer: string，必填，6 位数字
- 行为：
  - 校验图片验证码（captcha_id + captcha_answer）
  - 生成 6 位数字验证码并存储至 Redis
  - 非生产环境且手机号以特定前缀开头时跳过实际发送
  - 否则调用阿里云短信发送模板消息
- 响应体：
  - { success: true, message: "操作成功" }
- 错误：
  - 参数校验失败：422
  - 图片验证码错误：422（追加字段错误）
  - 发送失败：500

**章节来源**
- [routes/api.go:23-24](file://routes/api.go#L23-L24)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:35-48](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L35-L48)
- [app/requests/verify_code_phone.go:10-45](file://app/requests/verify_code_phone.go#L10-L45)
- [pkg/captcha/captcha.go:54-63](file://pkg/captcha/captcha.go#L54-L63)
- [pkg/verifycode/verifycode.go:38-54](file://pkg/verifycode/verifycode.go#L38-L54)
- [etc/verifycode.go:5-25](file://etc/verifycode.go#L5-L25)
- [etc/sms.go:5-17](file://etc/sms.go#L5-L17)
- [pkg/response/response.go:31-50](file://pkg/response/response.go#L31-L50)

### 发送邮件验证码
- 方法：POST
- URL：/v1/auth/verify-codes/email
- 请求体：
  - email: string，必填，邮箱格式
  - captcha_id: string，必填
  - captcha_answer: string，必填，6 位数字
- 行为：
  - 校验图片验证码（captcha_id + captcha_answer）
  - 生成 6 位数字验证码并存储至 Redis
  - 非生产环境且邮箱以特定后缀结尾时跳过实际发送
  - 否则通过 SMTP 发送邮件
- 响应体：
  - { success: true, message: "操作成功" }
- 错误：
  - 参数校验失败：422
  - 图片验证码错误：422（追加字段错误）
  - 发送失败：500

**章节来源**
- [routes/api.go:25-26](file://routes/api.go#L25-L26)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:50-64](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L50-L64)
- [app/requests/verify_code_email.go:10-47](file://app/requests/verify_code_email.go#L10-L47)
- [pkg/captcha/captcha.go:54-63](file://pkg/captcha/captcha.go#L54-L63)
- [pkg/verifycode/verifycode.go:83-104](file://pkg/verifycode/verifycode.go#L83-L104)
- [etc/mail.go:7-26](file://etc/mail.go#L7-L26)
- [etc/verifycode.go:5-25](file://etc/verifycode.go#L5-L25)
- [pkg/response/response.go:31-50](file://pkg/response/response.go#L31-L50)

## 依赖关系分析
- 控制器依赖：
  - SignupController 依赖 requests 验证器与 user 模型查询。
  - VerifyCodeController 依赖 requests 验证器、captcha 图片验证码、verifycode 业务验证码、sms/mail 通道。
- 验证器依赖：
  - govalidator 进行字段规则校验，自定义规则用于图片验证码校验。
- 存储依赖：
  - Redis 用于图片验证码与业务验证码的存储与过期管理。
- 配置依赖：
  - app.env、app.name、app.port 等影响运行环境与端口。
  - verifycode.debug_* 影响开发与测试行为。
  - sms.aliyun.* 与 mail.smtp.* 影响外部通道。

```mermaid
classDiagram
class BaseAPIController
class SignupController {
+IsPhoneExist(c)
+IsEmailExist(c)
}
class VerifyCodeController {
+ShowCaptcha(c)
+SendUsingPhone(c)
+SendUsingEmail(c)
}
class RequestsValidator {
+Validator(c, request, fn) bool
}
class CaptchaService {
+GenerateCaptcha() (id,b64s,answer,err)
+VerifyCaptcha(id,answer) bool
}
class VerifyCodeService {
+SendSMS(phone) bool
+SendEmail(email) error
+Verify(key,answer) bool
}
class ResponseHelper {
+Success(c)
+ValidationFailed(c, errs)
+Abort500(c, err)
+BadRequest(c, err)
}
SignupController --> RequestsValidator : "使用"
VerifyCodeController --> RequestsValidator : "使用"
VerifyCodeController --> CaptchaService : "生成/校验"
VerifyCodeController --> VerifyCodeService : "发送验证码"
VerifyCodeController --> ResponseHelper : "统一响应"
SignupController --> ResponseHelper : "统一响应"
```

**图表来源**
- [app/http/controllers/api/v1/base_api_controller.go:1-5](file://app/http/controllers/api/v1/base_api_controller.go#L1-L5)
- [app/http/controllers/api/v1/auth/signup_controller.go:11-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L38)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:15-64](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L64)
- [app/requests/requests.go:12-41](file://app/requests/requests.go#L12-L41)
- [pkg/captcha/captcha.go:12-63](file://pkg/captcha/captcha.go#L12-L63)
- [pkg/verifycode/verifycode.go:15-104](file://pkg/verifycode/verifycode.go#L15-L104)
- [pkg/response/response.go:10-50](file://pkg/response/response.go#L10-L50)

**章节来源**
- [app/http/controllers/api/v1/auth/signup_controller.go:11-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L38)
- [app/http/controllers/api/v1/auth/verify_code_controller.go:15-64](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L64)
- [app/requests/requests.go:12-41](file://app/requests/requests.go#L12-L41)
- [pkg/captcha/captcha.go:12-63](file://pkg/captcha/captcha.go#L12-L63)
- [pkg/verifycode/verifycode.go:15-104](file://pkg/verifycode/verifycode.go#L15-L104)
- [pkg/response/response.go:10-50](file://pkg/response/response.go#L10-L50)

## 性能与速率限制
- 验证码存储：
  - 图片验证码与业务验证码均使用 Redis 存储，具备自动过期机制，避免无限增长。
- 发送通道：
  - 短信与邮件发送为外部调用，建议在网关层增加限流（如按 IP 或手机号/邮箱维度），防止滥用。
- 开发环境优化：
  - 非生产环境可跳过验证码校验与发送，提升本地调试效率。
- 建议：
  - 对 /v1/auth/verify-codes/* 接口实施速率限制（例如每分钟 N 次）。
  - 对短信/邮件发送增加重试与退避策略，避免雪崩。
  - 监控 Redis 键空间大小与 TTL，确保缓存健康。

[本节为通用指导，无需引用具体文件]

## 故障排查指南
- 参数校验失败：
  - 检查请求体字段是否符合规则（手机号 11 位、邮箱格式、验证码 6 位）。
  - 查看响应中的 errors 对象定位具体字段。
- 图片验证码错误：
  - 确认前端是否正确携带 captcha_id 与 captcha_answer。
  - 非生产环境可使用测试 key 跳过校验。
- 发送失败：
  - 检查短信模板与签名配置、SMTP 主机与凭据。
  - 关注 500 响应中的 error 信息。
- 日志与调试：
  - 启动时已初始化 Logger，关键错误会记录日志。
  - 可通过环境变量 APP_ENV 切换环境，便于本地调试。

**章节来源**
- [app/requests/requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [pkg/captcha/captcha.go:54-63](file://pkg/captcha/captcha.go#L54-L63)
- [pkg/verifycode/verifycode.go:38-104](file://pkg/verifycode/verifycode.go#L38-L104)
- [etc/app.go:5-30](file://etc/app.go#L5-L30)
- [etc/sms.go:5-17](file://etc/sms.go#L5-L17)
- [etc/mail.go:7-26](file://etc/mail.go#L7-L26)

## 结论
GoHub01 的认证相关 API 提供了手机号/邮箱存在性检查、图片验证码获取与发送、以及短信/邮件验证码发送能力。系统采用统一的请求验证与响应封装，结合 Redis 存储验证码，并通过阿里云短信与 SMTP 邮件完成外部通道集成。建议在网关层增加速率限制与安全策略，完善监控与日志，以提升稳定性与安全性。

[本节为总结，无需引用具体文件]

## 附录：调试与监控
- 调试工具：
  - 使用 curl 或 Postman 调用接口，注意设置 Content-Type 为 application/json。
  - 非生产环境可利用 debug 配置跳过验证码校验与发送，加速联调。
- 监控方法：
  - 观察 Redis 中验证码键的 TTL 与数量，确保过期策略生效。
  - 关注短信/邮件发送成功率与延迟，必要时接入告警。
  - 利用应用日志输出关键步骤的错误信息，快速定位问题。

[本节为通用指导，无需引用具体文件]