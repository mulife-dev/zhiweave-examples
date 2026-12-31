# 有状态多组件原生应用参考样板（`stateful-service-starter`）

本目录演示包含完整依赖、网络隔离、认证授权与服务发布的原生应用包（`magic.deployment-package/v1`），适合作为账本、结算、ERP、审批等有状态业务服务的打包蓝本。完整规范见 [原生应用包规范 v1](../../specs/spec-native-application-package-v1.md)。

## 架构与依赖覆盖

- **双组件隔离**：
  - `worker`：运行于应用专属内部网络 `appInternal`，采用 `containerHealth` 探针，仅通过内部双向 TLS（`https:9443`）向 `api` 提供签名/核验能力，禁止对外暴露 Ingress。
  - `api`：运行于 `bridge` 网络，自动挂载 `/var/app/config/application.toml:ro` 并暴露 HTTP `8080` 入口，依赖 `worker` 就绪后再启动。
- **全部 4 类 `dependencies` 映射声明**：
  - `db-primary`（`database`）：PostgreSQL `schema` 隔离库，支持 `allocate` / `specified` / `external`。
  - `service-file`（`service`）：受控文件服务（`magic.file/v1`，`bound-files.read` / `bound-files.write`）。
  - `signing-keyset`（`secret`）：Ed25519 密钥环（支持上传、粘贴或平台生成）。
  - `internal-mtls-worker`（`internalMtls`）：平台自动签发并按角色隔离挂载 `ca-cert` / `server-*` / `client-*`。
- **授权与服务发布**：
  - `roles`：区分 `usage`（`ledger-viewer` / `ledger-operator`）、`management`（`ledger-admin` / `ledger-auditor`）与 `service`（`identity-ledger-api-service`）。
  - `identities`：同时声明后端 M2M 机密客户端（`service`）与前端 PKCE Public Client（`browser`）。
  - `capabilities` + `services`：声明 1 个受控 HTTP 能力并按 `targetNamespace` 发布订阅策略。

## 打包与离线校验

```bash
# 打包生成确定性 ZIP（自动计算 authorizationCatalogDigest 原始 64-hex、package.json、checksums.json 与 .sha256）
package-check pack --type native -o dist/ledger-demo-0.1.0-bundle.zip --sha256 ./native-apps/stateful-service-starter

# 离线完整校验
package-check validate --format json dist/ledger-demo-0.1.0-bundle.zip
```
