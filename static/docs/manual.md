# heimaopay 商户后台及对接操作手册

欢迎使用 heimaopay 纯U直连支付网关！本手册将指导您完成后台操作与 API 接口对接。

## 一、登录说明

请向平台超级管理员获取您的专属商户登录账号和密码。

在浏览器中访问商户登录专属地址：<https://usdt.heimaopay.top/#/merchant/login>

输入账号密码即可进入商户工作台。

## 二、工作台与查单

- **工作台**：登录后可查看今日订单数、今日交易额、成功率等核心数据。
- **订单查询**：进入「我的订单」页面，可查看所有交易记录，支持按订单号、状态筛选。

## 三、API 对接指南

### 3.1 签名规则（重要）

1. 取所有非空参数（`sign` 本身除外）。
2. 按参数名 **ASCII 升序** 排列。
3. 拼成 `key1=value1&key2=value2&...`。
4. 末尾追加 `&key=商户密钥`。
5. 对整串做 MD5，转 32 位大写。

### 3.2 统一支付接口（UnifiedOrder）

- **请求 URL**：`POST https://usdt.heimaopay.top/api/pay/unifiedOrder`

**请求参数：**

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| mchNo | string | 是 | 商户号，如 `1001` |
| mchOrderNo | string | 是 | 商户订单号，需唯一 |
| productId | string | 否 | 商品名称 |
| amount | int | 是 | 金额，单位：分（10 USDT 约填 6670） |
| notifyUrl | string | 是 | 异步回调地址，须公网可访问 |
| returnUrl | string | 否 | 支付完成跳转地址 |
| clientIp | string | 否 | 用户 IP |
| reqTime | int | 否 | 请求时间戳（秒） |
| sign | string | 是 | 签名 |

**返回示例：**

```json
{
  "code": 0,
  "msg": "SUCCESS",
  "data": {
    "payOrderId": "UMeeRZPTt5rcXqgodO",
    "mchOrderNo": "P10U10011794446712",
    "orderState": 1,
    "payDataType": "payUrl",
    "payData": "https://usdt.heimaopay.top/pay/checkout/UMeeRZPTt5rcXqgodO"
  }
}
```

### 3.3 订单查询接口（OrderQuery）

- **请求 URL**：`POST https://usdt.heimaopay.top/api/pay/orderQuery`
- **请求参数**：`mchNo`、`payOrderId` 或 `mchOrderNo`（二者必传其一，优先使用 `payOrderId`）、`sign`

## 四、异步回调通知（Notify）

支付成功后，系统会向您的 `notifyUrl` 发送 POST 请求（JSON）：

- **主要字段**：`mchNo`、`payOrderId`、`mchOrderNo`、`amount`、`orderState`（2 为成功）、`sign`
- **必须返回**：字符串 `SUCCESS`（大小写敏感），否则系统会重复推送。
- **重试机制**：若未返回 `SUCCESS`，系统将按指数退避策略重试。

## 五、密钥管理

您可以在「API 对接」页面查看和重置您的 API 密钥。一旦重置，旧密钥立即失效，请务必在您的服务器端同步更新。

> **密钥安全**：`key` 用于签名，切勿泄露到前端 / 公开仓库。
