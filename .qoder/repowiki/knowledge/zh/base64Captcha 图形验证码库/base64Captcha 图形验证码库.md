---
kind: external_dependency
name: base64Captcha 图形验证码库
slug: base64captcha
category: external_dependency
category_hints:
    - sdk_real_api
scope:
    - '**'
---

### 身份与角色
- 生成 base64 图形验证码的第三方库。

### 集成点
- `pkg/captcha/captcha.go` 封装生成逻辑，`pkg/captcha/store_redis.go` 将验证码存入 Redis 以跨请求校验。

### 稳定用法要点
- 验证码 ID 与内容分离：先生成后存 Redis，校验时按 ID 取回比对；store 抽象在 `store_interface.go`，可替换实现。