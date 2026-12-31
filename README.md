# 织新平台官方示例仓库（zhiweave-examples）

本仓库集中归档 **织新 ZhiWeave（织新平台）** 的官方公开示例，包含 **7 款可导入模型驱动应用包**、**原生应用 PKCE SSO 最小脚手架** 与 **多语言 `sk_` API Key 调用范例**，配套官网与文档中心使用。

- **官方网站**：[https://www.muidea.com/](https://www.muidea.com/)
- **帮助中心**：[https://www.muidea.com/docs/](https://www.muidea.com/docs/)
- **在线演示环境**：[https://panel.mulife.vip](https://panel.mulife.vip)
- **部署仓库**：[zhiweave-deploy](https://github.com/mulife-dev/zhiweave-deploy)
- **模型包格式**：多文件页面契约（`application/pages/index.json`）

## 目录结构

```text
zhiweave-examples/
├── go.mod                      # 无外部依赖 Go 模块（支持 go run ./api-clients/go）
├── model-apps/                 # 7 款官方模型驱动应用（definition/ 源文件 + package/ 可导入 ZIP 与校验清单）
├── native-apps/                # 原生容器应用参考样板（最小 SSO 与有状态多组件）
├── specs/                      # 应用包权威规范与 Draft 2020-12 JSON Schema（模型包 + 原生包）
├── api-clients/                # 多语言 sk_ API Key 服务调用示例（cURL / Go / Python / Node.js）
├── scripts/verify-examples.mjs # 零依赖完整性、多文件页面契约、Go 编译、语法、链接与公开合规校验
└── .github/workflows/verify.yml
```

## 1. 模型驱动应用示例（`model-apps/`）

### 企业级完整参考模型（4 款）

| 应用 | 实体 / 字段 | 页面 / 导航 / 数据源 | 实体动作 / 应用动作 | 脚本块 | 开放能力 | 模型包 |
| --- | :---: | :---: | :---: | :---: | :---: | :---: |
| [设备管理](model-apps/device-management/README.md) (`device-management`) | 6 / 113 | 12 / `tree` / 15 | 11 / 1 | 5 | 24 | [ZIP](model-apps/device-management/package/package.zip) (71.4 KiB, `9b6415d4e653`) |
| [棋牌室预订管理](model-apps/chess-room-booking/README.md) (`chess-room-booking`) | 13 / 254 | 26 / `tree` / 57 | 25 / 1 | 5 | 46 | [ZIP](model-apps/chess-room-booking/package/package.zip) (133.0 KiB, `ddebb5515833`) |
| [供应商库存与补货管理](model-apps/vendor-managed-inventory/README.md) (`vendor-managed-inventory`) | 12 / 222 | 28 / `tree` / 44 | 29 / 1 | 5 | 44 | [ZIP](model-apps/vendor-managed-inventory/package/package.zip) (106.1 KiB, `113e289806c2`) |
| [渠道会员积分中心](model-apps/member-loyalty/README.md) (`member-loyalty`) | 7 / 115 | 14 / `tree` / 20 | 15 / 1 | 6 | 24 | [ZIP](model-apps/member-loyalty/package/package.zip) (68.7 KiB, `bbe12a279f4d`) |

### 轻量快速体验模型（3 款）

| 应用 | 实体 / 字段 | 页面 / 导航 / 数据源 | 适用演示点 | 开放能力 | 模型包 |
| --- | :---: | :---: | --- | :---: | :---: |
| [设备资产管理（轻量展示）](model-apps/device-ops/README.md) (`device-ops`) | 2 / 15 | 5 / `tree` / 7 | 树形冻结页面与增改表单工作台 | 10 | [ZIP](model-apps/device-ops/package/package.zip) (12.8 KiB, `add29e0d402f`) |
| [会议室预订（轻量展示）](model-apps/room-booking/README.md) (`room-booking`) | 2 / 16 | 5 / `top` / 7 | 顶部冻结页面、防撞期约束与表单工作台 | 10 | [ZIP](model-apps/room-booking/package/package.zip) (13.2 KiB, `92eaf5edce64`) |
| [客户服务工单（轻量展示）](model-apps/support-desk/README.md) (`support-desk`) | 3 / 20 | 0 / `auto-shell` / 0 | 零页面自动实体运行壳与关联引用 | 15 | [ZIP](model-apps/support-desk/package/package.zip) (5.7 KiB, `1997d69a5785`) |

## 2. 原生应用接入样板与规范（`native-apps/`、`specs/`）

- **规范与 JSON Schema（`specs/`）**：[应用包规范总览](specs/spec-application-packages-overview.md)、[模型应用包规范 v1](specs/spec-model-application-package-v1.md)、[原生应用包规范 v1](specs/spec-native-application-package-v1.md)、[Draft 2020-12 JSON Schema 索引](specs/schemas/README.md)。
- [minimal-sso-starter](native-apps/minimal-sso-starter/README.md)：最小原生容器应用 SSO 接入样板，覆盖 `release/*`、`deployment/{app,native-runtime}.json`、`orchestration.json`（`magic.deployment-orchestration/v1`）、`internalMtls` 依赖与零依赖浏览器 OAuth2 PKCE S256 + `nonce` 客户端 `web/sso-client.js`。
- [stateful-service-starter](native-apps/stateful-service-starter/README.md)：有状态多组件原生应用参考样板，覆盖 `database`（PostgreSQL schema 隔离）、`service`（`magic.file/v1`）、`secret`（Ed25519 密钥环）、`internalMtls`、`appInternal`/`bridge` 网络隔离、CAS 人类/服务身份与服务能力发布。

## 3. 服务调用示例（`api-clients/`）

- [api-clients](api-clients/README.md)：基于租户域名与 `Authorization: ApiKey sk_<YOUR_KEY>` 契约的零第三方依赖示例，提供 [cURL](api-clients/curl/invoke.sh)、[Go](api-clients/go/main.go)（`go run ./api-clients/go`）、[Python](api-clients/python/invoke.py) 与 [Node.js](api-clients/node/invoke.mjs) 四个版本。

## 4. 导入与快速体验

1. 从上方表格下载任意 `model-apps/<app>/package/package.zip`（建议先在对应目录执行 `sha256sum -c SHA256SUMS` 校验完整性）。
2. 登录织新平台管理台 → **功能管理 → 应用管理 → 应用部署 → 模型包** 上传 ZIP。
3. 按统一 3 步安装向导提交安装申请，在 **部署审批** 中选择数据库与运行承载实例后完成安装与授权。

## 5. 本地校验

仓库自带零依赖校验脚本（CI 自动执行），验证全部 `SHA256SUMS`、`unpacked/checksums.json`、多文件 `application/pages/index.json` 契约、JSON 解析、原生清单契约、`go vet`/`go build`、多语言语法、Markdown 相对链接及公开合规（含 `.json`）：

```bash
node scripts/verify-examples.mjs
```

### 独立 `package-check` CLI 二进制

如只需离线校验或确定性打包模型应用包 / 原生应用包（无需克隆平台源码），可在本仓库 **Releases** 下载 `package-check-v<version>` 对应的单文件二进制归档（支持 `linux`/`darwin` `amd64`+`arm64` `.tar.gz` 与 `windows/amd64` `.zip`）及 `package-check-<version>-SHA256SUMS`：

```bash
sha256sum -c package-check-<version>-SHA256SUMS --ignore-missing
tar -xzf package-check-<version>-linux-amd64.tar.gz
./package-check version --format json
./package-check validate --format json ./model-apps/support-desk/package/package.zip
```

## 许可证

本仓库采用 [MIT License](LICENSE)。
