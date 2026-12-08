# 验证码 API

<cite>
**本文引用的文件**   
- [verify_code_controller.go](file://app/http/controllers/api/v1/auth/verify_code_controller.go)
- [api.go](file://routes/api.go)
- [verifycode.go](file://pkg/verifycode/verifycode.go)
- [store_redis.go（验证码存储）](file://pkg/verifycode/store_redis.go)
- [captcha.go](file://pkg/captcha/captcha.go)
- [store_redis.go（图片验证码存储）](file://pkg/captcha/store_redis.go)
- [captcha.go（配置）](file://etc/captcha.go)
- [verifycode.go（配置）](file://etc/verifycode.go)
- [verify_code_email.go](file://app/requests/verify_code_email.go)
- [verify_code_phone.go](file://app/requests/verify_code_phone.go)
- [sms.go](file://pkg/sms/sms.go)
- [mail.go](file://pkg/mail/mail.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：API 参考](#附录api-参考)

## 简介
本文件为验证码相关 API 的完整参考文档，覆盖以下能力：
- 图片验证码获取
- 短信验证码发送
- 邮件验证码发送
- 验证码生成、存储与验证流程
- base64Captcha 库使用方式
- Redis 存储配置与过期策略
- 第三方服务集成（阿里云短信、SMTP 邮件）
- 请求/响应示例、错误处理与安全建议
- 调试技巧与性能优化

## 项目结构
验证码功能由控制器、路由、请求校验、验证码服务、存储层以及第三方驱动组成。关键路径如下：
- 路由注册：/v1/auth/*
- 控制器：VerifyCodeController
- 验证码服务：VerifyCode（短信/邮件）
- 图片验证码：base64Captcha + Redis 存储
- 存储：Redis（统一 Key 前缀管理）
- 第三方：SMS（阿里云）、Mail（SMTP）

```mermaid
graph TB
Client["客户端"] --> Router["Gin 路由<br/>/v1/auth"]
Router --> Ctrl["VerifyCodeController"]
Ctrl --> PicCap["图片验证码服务<br/>pkg/captcha"]
Ctrl --> VcSvc["验证码服务<br/>pkg/verifycode"]
VcSvc --> SMS["短信驱动<br/>pkg/sms"]
VcSvc --> Mail["邮件驱动<br/>pkg/mail"]
PicCap --> RCap["Redis 存储图片验证码"]
VcSvc --> RVc["Redis 存储短信/邮件验证码"]
```

**图表来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [verify_code_controller.go:15-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L65)
- [captcha.go:12-64](file://pkg/captcha/captcha.go#L12-L64)
- [verifycode.go:15-105](file://pkg/verifycode/verifycode.go#L15-L105)
- [store_redis.go（图片验证码存储）:11-42](file://pkg/captcha/store_redis.go#L11-L42)
- [store_redis.go（验证码存储）:10-38](file://pkg/verifycode/store_redis.go#L10-L38)
- [sms.go:1-33](file://pkg/sms/sms.go#L1-L33)
- [mail.go:1-27](file://pkg/mail/mail.go#L1-L27)

**章节来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [verify_code_controller.go:15-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L65)

## 核心组件
- VerifyCodeController：提供图片验证码获取、短信验证码发送、邮件验证码发送接口
- VerifyCode：封装验证码生成、存储、验证逻辑，支持短信和邮件通道
- Captcha：封装 base64Captcha 的图片验证码生成与验证
- RedisStore（两套）：分别用于图片验证码与短信/邮件验证码的存储
- SMS/Mail：第三方驱动的抽象与默认实现（阿里云短信、SMTP 邮件）

**章节来源**
- [verify_code_controller.go:15-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L65)
- [verifycode.go:15-105](file://pkg/verifycode/verifycode.go#L15-L105)
- [captcha.go:12-64](file://pkg/captcha/captcha.go#L12-L64)
- [store_redis.go（验证码存储）:10-38](file://pkg/verifycode/store_redis.go#L10-L38)
- [store_redis.go（图片验证码存储）:11-42](file://pkg/captcha/store_redis.go#L11-L42)
- [sms.go:1-33](file://pkg/sms/sms.go#L1-L33)
- [mail.go:1-27](file://pkg/mail/mail.go#L1-L27)

## 架构总览
验证码 API 的整体调用链如下：
- 客户端发起 HTTP 请求到 /v1/auth 下的对应端点
- 控制器进行参数校验与业务编排
- 图片验证码通过 base64Captcha 生成并写入 Redis
- 短信/邮件验证码通过 VerifyCode 生成、写入 Redis，再调用第三方服务发送
- 验证阶段读取 Redis 中的验证码进行比对

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由 /v1/auth"
participant Ctrl as "VerifyCodeController"
participant PC as "图片验证码服务"
participant VC as "验证码服务"
participant RS as "Redis验证码"
participant RM as "Redis图片验证码"
participant S as "短信服务"
participant M as "邮件服务"
C->>R : GET /v1/auth/verify-codes/captcha
R->>Ctrl : ShowCaptcha()
Ctrl->>PC : GenerateCaptcha()
PC->>RM : Set(id, answer)
PC-->>Ctrl : id, b64s, answer
Ctrl-->>C : {captcha_id, captcha_image}
C->>R : POST /v1/auth/verify-codes/phone
R->>Ctrl : SendUsingPhone()
Ctrl->>VC : SendSMS(phone)
VC->>RS : Set(key, code)
VC->>S : Send(phone, template, data)
VC-->>Ctrl : ok
Ctrl-->>C : success
C->>R : POST /v1/auth/verify-codes/email
R->>Ctrl : SendUsingEmail()
Ctrl->>VC : SendEmail(email)
VC->>RS : Set(key, code)
VC->>M : Send(email, subject, html)
VC-->>Ctrl : err?
Ctrl-->>C : success or error
```

**图表来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [verify_code_controller.go:20-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L65)
- [captcha.go:48-64](file://pkg/captcha/captcha.go#L48-L64)
- [store_redis.go（图片验证码存储）:16-42](file://pkg/captcha/store_redis.go#L16-L42)
- [verifycode.go:38-105](file://pkg/verifycode/verifycode.go#L38-L105)
- [store_redis.go（验证码存储）:15-38](file://pkg/verifycode/store_redis.go#L15-L38)
- [sms.go:20-33](file://pkg/sms/sms.go#L20-L33)
- [mail.go:14-27](file://pkg/mail/mail.go#L14-L27)

## 详细组件分析

### 图片验证码获取
- HTTP 方法：GET
- URL 模式：/v1/auth/verify-codes/captcha
- 请求参数：无
- 响应字段：
  - captcha_id：字符串，验证码 ID
  - captcha_image：字符串，Base64 编码的图片数据
- 处理流程：
  - 调用图片验证码服务生成验证码
  - 将答案写入 Redis（带过期时间）
  - 返回 ID 与 Base64 图片

```mermaid
flowchart TD
Start(["进入 ShowCaptcha"]) --> Gen["调用图片验证码服务生成验证码"]
Gen --> Store["写入 RedisKey 前缀 + id"]
Store --> Resp["返回 {captcha_id, captcha_image}"]
Resp --> End(["结束"])
```

**图表来源**
- [verify_code_controller.go:20-33](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L33)
- [captcha.go:48-52](file://pkg/captcha/captcha.go#L48-L52)
- [store_redis.go（图片验证码存储）:16-27](file://pkg/captcha/store_redis.go#L16-L27)

**章节来源**
- [verify_code_controller.go:20-33](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L33)
- [captcha.go:48-52](file://pkg/captcha/captcha.go#L48-L52)
- [store_redis.go（图片验证码存储）:16-27](file://pkg/captcha/store_redis.go#L16-L27)

### 短信验证码发送
- HTTP 方法：POST
- URL 模式：/v1/auth/verify-codes/phone
- 请求体字段：
  - phone：手机号（必填，11 位数字）
  - captcha_id：图片验证码 ID（必填）
  - captcha_answer：图片验证码答案（必填，6 位数字）
- 响应：成功或失败（统一响应格式）
- 处理流程：
  - 校验请求参数与图片验证码
  - 生成 6 位数字验证码并写入 Redis（带过期时间）
  - 非生产环境且特殊号码跳过真实发送
  - 调用短信驱动发送模板消息

```mermaid
flowchart TD
Start(["进入 SendUsingPhone"]) --> Validate["校验 phone/captcha_id/captcha_answer"]
Validate --> Valid{"校验通过？"}
Valid --> |否| ErrResp["返回校验错误"]
Valid --> |是| Gen["生成验证码并写入 Redis"]
Gen --> DebugCheck{"非生产环境且特殊号码？"}
DebugCheck --> |是| Skip["跳过发送，直接成功"]
DebugCheck --> |否| Send["调用短信驱动发送"]
Send --> Done["返回成功"]
Skip --> Done
```

**图表来源**
- [verify_code_controller.go:35-48](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L35-L48)
- [verify_code_phone.go:17-45](file://app/requests/verify_code_phone.go#L17-L45)
- [verifycode.go:38-54](file://pkg/verifycode/verifycode.go#L38-L54)
- [store_redis.go（验证码存储）:15-23](file://pkg/verifycode/store_redis.go#L15-L23)
- [sms.go:20-33](file://pkg/sms/sms.go#L20-L33)

**章节来源**
- [verify_code_controller.go:35-48](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L35-L48)
- [verify_code_phone.go:17-45](file://app/requests/verify_code_phone.go#L17-L45)
- [verifycode.go:38-54](file://pkg/verifycode/verifycode.go#L38-L54)
- [store_redis.go（验证码存储）:15-23](file://pkg/verifycode/store_redis.go#L15-L23)
- [sms.go:20-33](file://pkg/sms/sms.go#L20-L33)

### 邮件验证码发送
- HTTP 方法：POST
- URL 模式：/v1/auth/verify-codes/email
- 请求体字段：
  - email：邮箱地址（必填，合法邮箱）
  - captcha_id：图片验证码 ID（必填）
  - captcha_answer：图片验证码答案（必填，6 位数字）
- 响应：成功或失败（统一响应格式）
- 处理流程：
  - 校验请求参数与图片验证码
  - 生成 6 位数字验证码并写入 Redis（带过期时间）
  - 非生产环境且特殊邮箱跳过真实发送
  - 调用邮件驱动发送 HTML 邮件

```mermaid
flowchart TD
Start(["进入 SendUsingEmail"]) --> Validate["校验 email/captcha_id/captcha_answer"]
Validate --> Valid{"校验通过？"}
Valid --> |否| ErrResp["返回校验错误"]
Valid --> |是| Gen["生成验证码并写入 Redis"]
Gen --> DebugCheck{"非生产环境且特殊邮箱？"}
DebugCheck --> |是| Skip["跳过发送，直接成功"]
DebugCheck --> |否| Send["调用邮件驱动发送"]
Send --> Done["返回成功"]
Skip --> Done
```

**图表来源**
- [verify_code_controller.go:50-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L50-L65)
- [verify_code_email.go:17-47](file://app/requests/verify_code_email.go#L17-L47)
- [verifycode.go:83-105](file://pkg/verifycode/verifycode.go#L83-L105)
- [store_redis.go（验证码存储）:15-23](file://pkg/verifycode/store_redis.go#L15-L23)
- [mail.go:14-27](file://pkg/mail/mail.go#L14-L27)

**章节来源**
- [verify_code_controller.go:50-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L50-L65)
- [verify_code_email.go:17-47](file://app/requests/verify_code_email.go#L17-L47)
- [verifycode.go:83-105](file://pkg/verifycode/verifycode.go#L83-L105)
- [store_redis.go（验证码存储）:15-23](file://pkg/verifycode/store_redis.go#L15-L23)
- [mail.go:14-27](file://pkg/mail/mail.go#L14-L27)

### 验证码生成、存储与验证逻辑
- 生成：
  - 图片验证码：base64Captcha 生成数字验证码，ID 与答案写入 Redis
  - 短信/邮件验证码：生成 6 位数字码，写入 Redis（Key 前缀包含应用名）
- 存储：
  - 图片验证码：Key 前缀为 app.name:captcha:，过期时间按配置（生产与非生产不同）
  - 短信/邮件验证码：Key 前缀为 app.name:verifycode:，过期时间按配置（生产与非生产不同）
- 验证：
  - 图片验证码：Compare ID 与答案，非生产环境可使用测试 key 跳过
  - 短信/邮件验证码：读取 Redis 值比对，非生产环境可对特殊号码/邮箱跳过

```mermaid
classDiagram
class VerifyCode {
+SendSMS(phone) bool
+SendEmail(email) error
+Verify(key, answer) bool
-genVerifyCode(key) string
}
class Captcha {
+GenerateCaptcha() (id,b64s,answer,err)
+VerifyCaptcha(id,answer) bool
}
class RedisStore_VerifyCode {
+Set(key,value) bool
+Get(key,clear) string
+Verify(key,answer,clear) bool
}
class RedisStore_Captcha {
+Set(key,value) error
+Get(key,clear) string
+Verify(key,answer,clear) bool
}
class SMS {
+SendMessage(phone,message) bool
}
class Mailer {
+Send(email) error
}
VerifyCode --> RedisStore_VerifyCode : "存储/验证"
VerifyCode --> SMS : "发送短信"
VerifyCode --> Mailer : "发送邮件"
Captcha --> RedisStore_Captcha : "存储/验证"
```

**图表来源**
- [verifycode.go:15-105](file://pkg/verifycode/verifycode.go#L15-L105)
- [store_redis.go（验证码存储）:10-38](file://pkg/verifycode/store_redis.go#L10-L38)
- [captcha.go:12-64](file://pkg/captcha/captcha.go#L12-L64)
- [store_redis.go（图片验证码存储）:11-42](file://pkg/captcha/store_redis.go#L11-L42)
- [sms.go:1-33](file://pkg/sms/sms.go#L1-L33)
- [mail.go:1-27](file://pkg/mail/mail.go#L1-L27)

**章节来源**
- [verifycode.go:15-105](file://pkg/verifycode/verifycode.go#L15-L105)
- [store_redis.go（验证码存储）:10-38](file://pkg/verifycode/store_redis.go#L10-L38)
- [captcha.go:12-64](file://pkg/captcha/captcha.go#L12-L64)
- [store_redis.go（图片验证码存储）:11-42](file://pkg/captcha/store_redis.go#L11-L42)

## 依赖关系分析
- 控制器依赖：
  - 请求校验器（govalidator）
  - 图片验证码服务（base64Captcha + Redis）
  - 验证码服务（短信/邮件 + Redis）
- 验证码服务依赖：
  - 配置中心（环境变量与默认值）
  - Redis 客户端
  - 短信驱动（阿里云）
  - 邮件驱动（SMTP）
- 存储层：
  - 两套 RedisStore，分别管理图片验证码与短信/邮件验证码的 Key 前缀与过期时间

```mermaid
graph LR
Ctrl["VerifyCodeController"] --> Req["请求校验器"]
Ctrl --> Pic["图片验证码服务"]
Ctrl --> Vc["验证码服务"]
Vc --> Conf["配置中心"]
Vc --> Rvc["Redis验证码"]
Vc --> Sms["短信驱动"]
Vc --> Mail["邮件驱动"]
Pic --> Rcap["Redis图片验证码"]
```

**图表来源**
- [verify_code_controller.go:15-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L65)
- [verify_code_phone.go:1-46](file://app/requests/verify_code_phone.go#L1-L46)
- [verify_code_email.go:1-48](file://app/requests/verify_code_email.go#L1-L48)
- [verifycode.go:15-105](file://pkg/verifycode/verifycode.go#L15-L105)
- [captcha.go:12-64](file://pkg/captcha/captcha.go#L12-L64)
- [store_redis.go（验证码存储）:10-38](file://pkg/verifycode/store_redis.go#L10-L38)
- [store_redis.go（图片验证码存储）:11-42](file://pkg/captcha/store_redis.go#L11-L42)
- [sms.go:1-33](file://pkg/sms/sms.go#L1-L33)
- [mail.go:1-27](file://pkg/mail/mail.go#L1-L27)

**章节来源**
- [verify_code_controller.go:15-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L15-L65)
- [verifycode.go:15-105](file://pkg/verifycode/verifycode.go#L15-L105)
- [captcha.go:12-64](file://pkg/captcha/captcha.go#L12-L64)

## 性能考虑
- Redis 存储键前缀隔离：
  - 图片验证码：app.name:captcha:*
  - 短信/邮件验证码：app.name:verifycode:*
  - 避免键冲突，便于监控与清理
- 过期时间策略：
  - 生产环境较短，非生产环境较长，便于开发调试
  - 图片验证码在验证时不删除，允许重复提交减少刷新次数
- 并发安全：
  - 单例初始化使用 sync.Once，避免重复创建资源
- 第三方服务：
  - 短信/邮件发送失败应快速失败并记录日志，避免阻塞主流程
- 缓存命中率：
  - 合理设置过期时间，降低 Redis 压力
- 网络超时与重试：
  - 对短信/邮件驱动增加超时与重试策略（建议在驱动层实现）

[本节为通用指导，无需具体文件引用]

## 故障排查指南
- 常见问题：
  - 图片验证码无效：检查 Redis 中是否存在对应 Key，确认过期时间与 Key 前缀
  - 短信发送失败：检查阿里云短信模板与签名配置，确认手机号格式
  - 邮件发送失败：检查 SMTP 服务器配置与发件人信息
  - 非生产环境跳过验证：确认 app.env 与 debug 前缀/后缀配置
- 定位步骤：
  - 查看控制器日志与错误返回
  - 检查 Redis 中验证码 Key 是否存在与过期时间
  - 核对配置文件（验证码长度、过期时间、debug 开关）
  - 检查第三方服务的连接与配额限制

**章节来源**
- [verify_code_controller.go:20-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L65)
- [verifycode.go:38-105](file://pkg/verifycode/verifycode.go#L38-L105)
- [captcha.go:48-64](file://pkg/captcha/captcha.go#L48-L64)
- [captcha.go（配置）:5-27](file://etc/captcha.go#L5-L27)
- [verifycode.go（配置）:5-26](file://etc/verifycode.go#L5-L26)

## 结论
本验证码 API 通过统一的控制器与分层设计，实现了图片验证码、短信验证码与邮件验证码的完整生命周期管理。借助 Redis 存储与第三方驱动，系统具备良好的可扩展性与可维护性。在生产环境中，建议严格配置过期时间、限流与审计日志，确保安全性与稳定性。

[本节为总结，无需具体文件引用]

## 附录：API 参考

### 获取图片验证码
- 方法：GET
- URL：/v1/auth/verify-codes/captcha
- 请求参数：无
- 响应字段：
  - captcha_id：字符串
  - captcha_image：Base64 字符串
- 错误处理：
  - 内部异常返回 500 与错误信息

**章节来源**
- [api.go:20-23](file://routes/api.go#L20-L23)
- [verify_code_controller.go:20-33](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L20-L33)

### 发送短信验证码
- 方法：POST
- URL：/v1/auth/verify-codes/phone
- 请求体字段：
  - phone：必填，11 位数字
  - captcha_id：必填
  - captcha_answer：必填，6 位数字
- 响应：成功或失败（统一响应格式）
- 错误处理：
  - 参数校验失败返回错误
  - 发送失败返回 500 与错误信息

**章节来源**
- [api.go:24-25](file://routes/api.go#L24-L25)
- [verify_code_controller.go:35-48](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L35-L48)
- [verify_code_phone.go:17-45](file://app/requests/verify_code_phone.go#L17-L45)

### 发送邮件验证码
- 方法：POST
- URL：/v1/auth/verify-codes/email
- 请求体字段：
  - email：必填，合法邮箱
  - captcha_id：必填
  - captcha_answer：必填，6 位数字
- 响应：成功或失败（统一响应格式）
- 错误处理：
  - 参数校验失败返回错误
  - 发送失败返回 500 与错误信息

**章节来源**
- [api.go:26-27](file://routes/api.go#L26-L27)
- [verify_code_controller.go:50-65](file://app/http/controllers/api/v1/auth/verify_code_controller.go#L50-L65)
- [verify_code_email.go:17-47](file://app/requests/verify_code_email.go#L17-L47)

### 验证码生成与验证流程图（短信/邮件）
```mermaid
flowchart TD
Start(["开始"]) --> Gen["生成 6 位数字验证码"]
Gen --> Store["写入 RedisKey 前缀 + key"]
Store --> EnvCheck{"非生产环境且特殊号码/邮箱？"}
EnvCheck --> |是| Skip["跳过发送，直接成功"]
EnvCheck --> |否| Send["调用第三方服务发送"]
Send --> Done(["结束"])
Skip --> Done
```

**图表来源**
- [verifycode.go:38-105](file://pkg/verifycode/verifycode.go#L38-L105)
- [store_redis.go（验证码存储）:15-23](file://pkg/verifycode/store_redis.go#L15-L23)