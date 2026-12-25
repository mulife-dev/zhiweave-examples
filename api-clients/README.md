# 多语言 `sk_` API Key 服务调用示例（`api-clients/`）

本目录提供零第三方依赖的服务网关调用范例，统一通过环境变量注入租户域名、服务标识与 `sk_` API Key，避免将凭据硬编码进源码或 URL。

## 环境变量约定

| 变量名 | 说明 | 示例值 |
| --- | --- | --- |
| `ZHIWEAVE_BASE_URL` | 绑定该订阅 API Key 的租户域名 | `https://<tenant>.example.com` |
| `ZHIWEAVE_SERVICE_KEY` | 已发布服务的不可变 `service_key` | `device_service` |
| `ZHIWEAVE_OPERATION` | 接口操作名 | `query` |
| `ZHIWEAVE_API_KEY` | 门户订阅签发的 `sk_` API Key | `sk_<YOUR_KEY>` |

## 示例清单

- [cURL](curl/invoke.sh)：`bash api-clients/curl/invoke.sh`
- [Go（标准库 `net/http`）](go/main.go)：`go run ./api-clients/go`
- [Python（标准库 `urllib.request`）](python/invoke.py)：`python3 api-clients/python/invoke.py`
- [Node.js（18+ 原生 `fetch`）](node/invoke.mjs)：`node api-clients/node/invoke.mjs`

详细服务发布、路由映射与 `sk_` 零停机轮换指引见：[服务开放与订阅调用](https://www.muidea.com/docs/guides/service-catalog/)。
