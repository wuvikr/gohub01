---
kind: external_dependency
name: 阿里云短信服务 (Aliyun SMS)
slug: aliyun-sms
category: external_dependency
category_hints:
    - vendor_identity
scope:
    - '**'
---

### 身份与角色
- 阿里云短信 SDK，用于发送验证码等短信。依赖 `github.com/alibabacloud-go/dysmsapi-20170525/v4`（通过 darabonba-openapi v2 构建客户端）。

### 集成点
- 配置项在 `.env.example` 中以 `SMS_ALIYUN_ACCESS_ID` / `SMS_ALIYUN_ACCESS_SECRET` / `SMS_ALIYUN_SIGN_NAME` / `SMS_ALIYUN_TEMPLATE_CODE` 暴露。

### 稳定用法要点
- 固定 endpoint 为 `dysmsapi.aliyuncs.com`，regionId 硬编码为 `cn-hangzhou`；若需切换区域需改此处。
- 成功判定依据是 `resp.Body.Code == "OK"`，非 nil 才视为成功。
- verify exact API/params against official docs