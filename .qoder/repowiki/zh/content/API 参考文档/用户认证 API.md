# 用户认证 API

<cite>
**本文引用的文件**
- [signup_controller.go](file://app/http/controllers/api/v1/auth/signup_controller.go)
- [api.go](file://routes/api.go)
- [signup_request.go](file://app/requests/signup_request.go)
- [user_model.go](file://app/models/user/user_model.go)
- [user_util.go](file://app/models/user/user_util.go)
- [response.go](file://pkg/response/response.go)
- [requests.go](file://app/requests/requests.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可用性建议](#性能与可用性建议)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)

## 简介
本文件为用户认证相关的两个查询型 API 的参考文档，覆盖手机号存在性检查与邮箱存在性检查。内容包括：HTTP 方法、URL 模式、请求参数、响应格式、实现细节（请求验证规则、数据库查询逻辑、错误处理）、示例以及客户端集成最佳实践。

## 项目结构
与这两个接口直接相关的代码分布在以下位置：
- 路由注册：routes/api.go
- 控制器：app/http/controllers/api/v1/auth/signup_controller.go
- 请求校验规则：app/requests/signup_request.go
- 模型与查询工具：app/models/user/user_model.go、app/models/user/user_util.go
- 通用响应封装：pkg/response/response.go
- 统一验证入口：app/requests/requests.go

```mermaid
graph TB
Client["客户端"] --> Router["路由层<br/>routes/api.go"]
Router --> Ctrl["控制器<br/>SignupController"]
Ctrl --> Req["请求校验<br/>signup_request.go + requests.go"]
Ctrl --> Model["数据访问<br/>user_util.go"]
Model --> DB["数据库"]
Ctrl --> Resp["响应封装<br/>response.go"]
```

**图表来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [signup_controller.go:11-39](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L39)
- [signup_request.go:9-47](file://app/requests/signup_request.go#L9-L47)
- [user_util.go:5-17](file://app/models/user/user_util.go#L5-L17)
- [response.go:10-50](file://pkg/response/response.go#L10-L50)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)

**章节来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [signup_controller.go:11-39](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L39)
- [signup_request.go:9-47](file://app/requests/signup_request.go#L9-L47)
- [user_model.go:5-14](file://app/models/user/user_model.go#L5-L14)
- [user_util.go:5-17](file://app/models/user/user_util.go#L5-L17)
- [response.go:10-50](file://pkg/response/response.go#L10-L50)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)

## 核心组件
- 路由层：将 /v1/auth 下的子路径绑定到 SignupController 的方法。
- 控制器：接收请求、调用校验器、执行数据查询并返回 JSON。
- 请求校验：基于 govalidator 的规则定义，对 phone/email 进行必填、格式、长度等校验。
- 数据访问：通过 GORM 统计匹配记录数，返回布尔结果。
- 响应封装：统一使用 response.JSON 返回 200 状态码及业务数据；校验失败时返回 422 并附带 errors。

**章节来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [signup_controller.go:11-39](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L39)
- [signup_request.go:9-47](file://app/requests/signup_request.go#L9-L47)
- [user_util.go:5-17](file://app/models/user/user_util.go#L5-L17)
- [response.go:10-50](file://pkg/response/response.go#L10-L50)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)

## 架构总览
下图展示了从 HTTP 请求到数据库查询再到响应的完整流程。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由层<br/>routes/api.go"
participant S as "控制器<br/>SignupController"
participant V as "校验器<br/>requests.go + signup_request.go"
participant U as "数据访问<br/>user_util.go"
participant D as "数据库"
participant RS as "响应封装<br/>response.go"
C->>R : POST /v1/auth/signup/{phone|email}/exist
R->>S : 分发到 IsPhoneExist/IsEmailExist
S->>V : 解析JSON并执行字段校验
alt 校验失败
V-->>RS : ValidationFailed(422, errors)
RS-->>C : {message, errors}
else 校验通过
S->>U : IsPhoneExist(phone)/IsEmailExist(email)
U->>D : SELECT COUNT(*) WHERE ...
D-->>U : count
U-->>S : bool(exist)
S->>RS : JSON({exist : bool})
RS-->>C : {exist : true|false}
end
```

**图表来源**
- [api.go:8-29](file://routes/api.go#L8-L29)
- [signup_controller.go:15-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L15-L38)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [signup_request.go:13-46](file://app/requests/signup_request.go#L13-L46)
- [user_util.go:5-17](file://app/models/user/user_util.go#L5-L17)
- [response.go:10-50](file://pkg/response/response.go#L10-L50)

## 详细接口说明

### 接口一：手机号存在性检查
- 名称：SignupPhoneExist
- 方法：POST
- URL：/v1/auth/signup/phone/exist
- 鉴权：无
- 请求体（JSON）：
  - phone: string，必填，11位数字
- 成功响应（200）：
  - exist: boolean，true 表示已注册，false 表示未注册
- 常见错误：
  - 422 请求验证不通过：当 phone 缺失或不符合规则时返回 errors 列表
  - 400 请求解析错误：当 JSON 无法解析时返回 message 与 errors

请求示例
```json
{
  "phone": "13800138000"
}
```

成功响应示例
```json
{
  "exist": false
}
```

校验规则
- phone: required, digits:11
- 对应消息：手机号为必填项；手机号长度必须为 11 位的数字

数据库查询逻辑
- 统计 User 表中 phone 等于传入值的记录数，若大于 0 则返回 true

错误处理
- 解析失败：返回 400，包含 message 和 errors
- 校验失败：返回 422，包含 message 和 errors
- 业务成功：返回 200，包含 exist 字段

**章节来源**
- [api.go:14-18](file://routes/api.go#L14-L18)
- [signup_controller.go:15-26](file://app/http/controllers/api/v1/auth/signup_controller.go#L15-L26)
- [signup_request.go:9-26](file://app/requests/signup_request.go#L9-L26)
- [user_util.go:12-17](file://app/models/user/user_util.go#L12-L17)
- [response.go:23-50](file://pkg/response/response.go#L23-L50)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)

### 接口二：邮箱存在性检查
- 名称：SignupEmailExist
- 方法：POST
- URL：/v1/auth/signup/email/exist
- 鉴权：无
- 请求体（JSON）：
  - email: string，必填，符合邮箱格式，长度 4~30
- 成功响应（200）：
  - exist: boolean，true 表示已注册，false 表示未注册
- 常见错误：
  - 422 请求验证不通过：当 email 缺失或不符合规则时返回 errors 列表
  - 400 请求解析错误：当 JSON 无法解析时返回 message 与 errors

请求示例
```json
{
  "email": "user@example.com"
}
```

成功响应示例
```json
{
  "exist": true
}
```

校验规则
- email: required, email, min:4, max:30
- 对应消息：email为必填项；email格式错误；email长度需大于 4；email长度需小于 30

数据库查询逻辑
- 统计 User 表中 email 等于传入值的记录数，若大于 0 则返回 true

错误处理
- 解析失败：返回 400，包含 message 和 errors
- 校验失败：返回 422，包含 message 和 errors
- 业务成功：返回 200，包含 exist 字段

**章节来源**
- [api.go:14-18](file://routes/api.go#L14-L18)
- [signup_controller.go:28-38](file://app/http/controllers/api/v1/auth/signup_controller.go#L28-L38)
- [signup_request.go:28-47](file://app/requests/signup_request.go#L28-L47)
- [user_util.go:5-10](file://app/models/user/user_util.go#L5-L10)
- [response.go:23-50](file://pkg/response/response.go#L23-L50)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)

## 依赖关系分析
- 路由层依赖控制器，控制器依赖请求校验和数据访问模块，最终通过响应封装返回结果。
- 控制器与校验器之间通过统一的 Validator 函数解耦，便于复用与扩展。
- 数据访问层仅暴露存在性判断函数，保持控制器简洁。

```mermaid
classDiagram
class SignupController {
+IsPhoneExist(c)
+IsEmailExist(c)
}
class Requests {
+Validator(c, request, validatorFunc) bool
}
class SignupRequestRules {
+SignupPhoneExist(data) url.Values
+SignupEmailExist(data) url.Values
}
class UserModelUtil {
+IsPhoneExist(phone) bool
+IsEmailExist(email) bool
}
class Response {
+JSON(c, data)
+ValidationFailed(c, errors)
+BadRequest(c, err)
}
SignupController --> Requests : "调用校验"
Requests --> SignupRequestRules : "使用规则"
SignupController --> UserModelUtil : "查询存在性"
SignupController --> Response : "返回结果"
```

**图表来源**
- [signup_controller.go:11-39](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L39)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [signup_request.go:13-46](file://app/requests/signup_request.go#L13-L46)
- [user_util.go:5-17](file://app/models/user/user_util.go#L5-L17)
- [response.go:10-50](file://pkg/response/response.go#L10-L50)

**章节来源**
- [signup_controller.go:11-39](file://app/http/controllers/api/v1/auth/signup_controller.go#L11-L39)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [signup_request.go:13-46](file://app/requests/signup_request.go#L13-L46)
- [user_util.go:5-17](file://app/models/user/user_util.go#L5-L17)
- [response.go:10-50](file://pkg/response/response.go#L10-L50)

## 性能与可用性建议
- 索引优化：建议在 User 表的 phone 与 email 字段建立唯一索引，提升 Count 查询性能并保证唯一性。
- 缓存策略：对于高频查询，可在 Redis 中缓存“已存在”的结果，设置较短过期时间以降低数据库压力。
- 限流保护：对同一 IP 或账号的频繁查询进行限流，防止滥用。
- 幂等性与重试：GET/POST 查询型接口天然幂等，客户端可安全重试；但需注意避免重复发送验证码等副作用接口。
- 日志与监控：记录慢查询与异常，结合 APM 监控接口耗时与错误率。

[本节为通用指导，无需引用具体文件]

## 故障排查指南
- 400 请求解析错误
  - 现象：message 提示请求解析错误，errors 包含解析详情
  - 原因：请求体不是合法 JSON 或 Content-Type 不正确
  - 处理：确保以 application/json 提交 JSON 文本
- 422 请求验证不通过
  - 现象：message 提示验证不通过，errors 列出具体字段错误
  - 原因：phone 非 11 位数字，或 email 格式/长度不符合规则
  - 处理：根据 errors 修正参数后重试
- 业务返回 exist=false
  - 含义：该手机号/邮箱尚未注册
  - 处理：允许继续注册流程
- 数据库连接异常
  - 现象：服务端内部错误或超时
  - 处理：检查数据库配置与连接池，查看后端日志定位问题

**章节来源**
- [response.go:23-50](file://pkg/response/response.go#L23-L50)
- [requests.go:24-41](file://app/requests/requests.go#L24-L41)
- [signup_request.go:13-46](file://app/requests/signup_request.go#L13-L46)

## 结论
手机号与邮箱存在性检查接口采用清晰的三层结构：路由分发、控制器编排、校验与数据访问分离。通过统一的校验与响应封装，接口具备良好的一致性与可维护性。建议在生产环境完善索引、缓存与限流策略，并结合日志监控保障稳定性与性能。

[本节为总结，无需引用具体文件]