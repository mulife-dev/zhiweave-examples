# 原生应用最小 SSO 接入脚手架（`minimal-sso-starter`）

本目录提供与织新平台现行 `magic.deployment-package/v1` 契约严格对齐的最小原生容器应用骨架，可直接打包校验（完整字段规范见 [原生应用包规范 v1](../../specs/spec-native-application-package-v1.md)）。

| 文件 | 对应契约 / 用途 |
| --- | --- |
| [Dockerfile](Dockerfile) | 非 root（`65532:65532`）、loopback `HEALTHCHECK`、exec `ENTRYPOINT`、`STOPSIGNAL SIGTERM`、零密钥 `ENV` 基线 |
| [assets/icon.png](assets/icon.png) | 应用图标（PNG，≤ `512 KiB`，≤ `2048×2048`） |
| [release/release.json](release/release.json) | `magic.release/v1`（`imageDigest` 带 `sha256:` 前缀，`authorizationCatalogDigest` 为无前缀 64 位小写 hex） |
| [release/image.json](release/image.json) | `magic.image/v1`（主镜像引用与不可变摘要） |
| [release/authorization-catalog.json](release/authorization-catalog.json) | `magic.authorization-catalog/v1`（代码导出的权限路由目录） |
| [deployment/app.json](deployment/app.json) | `magic.application/v1`（应用元信息、HTTP listener 与四标准目录） |
| [deployment/native-runtime.json](deployment/native-runtime.json) | `magic.native-runtime/v1`（`dependencies` 对象映射、`internalMtls`、`appInternal`/`bridge` 隔离与 `mountRuntimeConfig`） |
| [orchestration.json](orchestration.json) | `magic.deployment-orchestration/v1`（`browser` Public Client、`initialAdminRoleRefs`、`tierRoleBindings` 与 Portal Ingress） |
| [web/sso-client.js](web/sso-client.js) | 零依赖 ES Module OAuth2 PKCE S256 + `nonce` 换票客户端（`credentials: "omit"`、`client_namespace` 与同源 `postMessage`） |
| [web/embed-bridge.js](web/embed-bridge.js) | 零依赖独立入口与跨域 `iframe` 桥接示例（`magicplatform.embed/v2`、`ResizeObserver`、`?chrome=minimal\|none` 与 First-Party Popup PKCE） |

## 打包与离线校验

```bash
# 打包生成可上传部署 ZIP（自动生成 package.json、checksums.json 与 .sha256）
package-check pack --type native -o dist/minimal-sso-0.1.0-bundle.zip --sha256 ./native-apps/minimal-sso-starter

# 校验已生成的 ZIP 包
package-check validate --format json dist/minimal-sso-0.1.0-bundle.zip
```

## 关键安全约束

- `kind: "browser"` 属于 Public Client：**严禁**配置 `credentialRef`、`roleRefs` 或 `endpointRoleRefs`。
- `initialAdminRoleRefs` 仅允许引用 `scene: "management"` 且 `humanAssignable: true` 的角色。
- 所有 `/oauth/token` 与 Bearer API 请求均须设置 `credentials: "omit"` 并携带 `client_namespace`。
- `postMessage` 发送与接收双端必须严格核验 `event.origin === window.location.origin`（跨域嵌入场景核验实例白名单精确 `https://` Origin），禁止使用 `"*"`。
- 独立入口（`/apps/<instanceKey>/`）中的 `anonymousRoutes[]` 必须与认证路由物理隔离，仅允许非根子路径与显式方法，且默认关闭、须由实例管理员显式启用并设置最长 90 天有效期。
- 完整教程与上线前自检清单见官方文档：[原生应用打包与 SSO 接入实战](https://www.muidea.com/docs/guides/native-app-sdk-integration/)。
