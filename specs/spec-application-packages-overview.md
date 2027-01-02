# 织新平台应用包规范总览（模型应用包与原生应用包）

本规范定义织新平台接受的两类正式应用分发包格式：**模型应用包**（`magic.model-package/v1`）与**原生应用包**（`magic.deployment-package/v1`）。外部开发者与自动化工具只需遵循本总览、对应格式规范、JSON Schema 与离线校验工具 `package-check`，即可在无需访问平台源码的前提下完成应用包定义、打包与上线前自检。

## 1. 两类应用包定位与选型

| 维度 | 模型应用包（Model Package） | 原生应用包（Native Deployment Package） |
| --- | --- | --- |
| `runtimeType` | `model-driven` | `packaged-runtime` |
| 部署申请 `sourceKind` | `model-package` | `deployment-package` |
| 顶层清单 `package.json` `apiVersion` | `magic.model-package/v1` | `magic.deployment-package/v1` |
| 顶层清单是否含 `runtimeType` | **必填**（固定 `"model-driven"`） | **不含**（严禁添加未声明字段） |
| 运行方式 | 平台托管数据底座与网关按声明解释执行 | 独立 OCI 容器镜像（支持多组件）由安装器编排运行 |
| 适用场景 | 表单/列表/大屏/状态机/轻量脚本块类业务应用 | 自有语言后端、复杂协议、自定义前端、隔离签发器或已有容器服务 |
| 完整规范 | [模型应用包规范 v1](spec-model-application-package-v1.md) | [原生应用包规范 v1](spec-native-application-package-v1.md) |
| JSON Schema 目录 | [model-package/v1](schemas/model-package/v1/package.schema.json) | [deployment-package/v1](schemas/deployment-package/v1/package.schema.json) |

> 严禁混用两类包字段：例如模型包不得包含 OCI 镜像、Compose 或 Ingress 声明；原生包不得使用 `magic.native-orchestration/v1`、数组形式的 `dependencies` 或在 `package.json` 中写入 `runtimeType`。

## 2. 三层信息边界

平台严格区分以下三层产物，确保同一份应用包可以在多个命名空间和环境中安全复用：

1. **Release（不可变构建制品）**：仅描述已构建版本的镜像引用、不可变摘要与代码导出的权限路由目录（原生包中的 `release/release.json`、`release/image.json`、`release/authorization-catalog.json`）。不包含环境域名、命名空间、账号或密钥。
2. **Portable Package ZIP（可移植应用包）**：位于 Release 与具体环境部署之间，保持命名空间与主机地址无关。上传到平台管理台后可反复用于多个空间的安装申请。
3. **Materialized Deployment Revision（环境物化部署修订）**：在提交安装申请并选择目标命名空间、公开域名、存储与参数后，由平台在隔离 staging 目录把 `orchestration.json` 和参数物化为具体环境的 `cas.json`、`ingress.json`、`service.json` 及运行配置。物化结果绝不回写原 ZIP。

原生应用可移植 ZIP 中**严禁**预置以下环境绑定文件或目录：

- `deployment/cas.json`
- `deployment/ingress.json`
- `deployment/service.json`
- `image/oci-layout/`
- 任何 `.env`、`.env.*`、私钥（`.pem`、`.key`、`.p12`、`.pfx`、`.jks`、`.der`）或证书文件（`.crt`）

## 3. ZIP 容器与严格 JSON 安全红线

| 检查项 | 模型应用包（`magic.model-package/v1`） | 原生应用包（`magic.deployment-package/v1`） |
| --- | --- | --- |
| 媒体类型与扩展名 | `application/zip` / `.zip` | `application/zip` / `.zip` |
| 单文件数量上限 | `10,000` | `4,096` |
| 压缩包体积上限 | `64 MiB` | 按文件总数与解压总量控制 |
| 单文件解压上限 | `8 MiB`（JSON 文档） | `256 MiB` |
| 总解压体积上限 | `256 MiB` | `1 GiB` |
| 压缩比上限 | `100:1` | `200:1` |
| 文件模式限制 | 仅普通文件，禁止符号链接、setuid/setgid/sticky 与可执行位 | 仅普通文件（推荐 `0600`），禁止符号链接、特殊文件、setuid/setgid/sticky 与可执行位 |
| 路径规范 | UTF-8、`/` 分隔、禁止绝对路径、`..`、反斜杠、空字节与重复路径 | UTF-8、`/` 分隔、禁止绝对路径、`..`、反斜杠、空字节与重复路径 |
| JSON 解析策略 | 严格单文档 UTF-8 JSON，拒绝未知字段、重复键与尾随内容 | 严格单文档 UTF-8 JSON，拒绝未知字段、重复键与尾随内容 |

## 4. 统一校验与打包工作流

平台提供两层互补的离线校验手段：

1. **JSON Schema（Draft 2020-12）**：用于 IDE 自动补全、CI 快速静态检查以及约束字段类型、枚举与禁止未知字段（全部严格清单启用 `additionalProperties: false`）。Schema 入口见 [schemas/README.md](schemas/README.md)。
2. **统一离线 CLI `package-check`**：与平台在线上传预检共享同一套 Go 校验逻辑，覆盖 Schema 无法表达的跨文件语义（ZIP 权限位与压缩比、全文件 `checksums.json`、`authorizationCatalogDigest` 原始 hex 摘要、交叉引用、`networkScope` 连通性、`initialAdminRoleRefs` 场景门禁、`browser` 客户端限制及模型包六摘要与页面表单/动作准入）。

常用命令：

```bash
# 校验已打包的 ZIP 或未压缩目录（自动识别模型包 / 原生包）
package-check validate --format json ./my-app.zip
package-check validate ./my-app-source-dir

# 确定性打包原生应用源码目录（自动生成 package.json、checksums.json 与 SHA-256）
package-check pack --type native -o dist/my-app-0.1.0-bundle.zip --version 0.1.0 --sha256 ./my-app-source-dir

# 直接从模型应用定义源码目录（./definition，无需预置 package.json/checksums.json）打包，可选同步输出已校验 unpacked 目录与 JSON 摘要
package-check pack --type model -o package/package.zip --unpacked-dir package/unpacked --sha256 --format json ./definition

# 校验并重打包模型应用未压缩目录（可选 --model-revision N 覆盖修订号，仅适用于 ./definition 源码目录）
package-check pack --type model -o dist/my-model-package.zip --sha256 ./unpacked

# 查看版本与支持的包契约
package-check version --format json
```

### 4.1 独立二进制获取与校验

`package-check` 作为零运行依赖的静态单文件二进制发布，支持 5 个平台归档并附带统一 `SHA256SUMS` 校验清单：

- `package-check-<version>-linux-amd64.tar.gz`
- `package-check-<version>-linux-arm64.tar.gz`
- `package-check-<version>-darwin-amd64.tar.gz`
- `package-check-<version>-darwin-arm64.tar.gz`
- `package-check-<version>-windows-amd64.zip`

外部开发者可从公开仓库 `zhiweave-examples` 的 Releases 页面（标签 `package-check-v<version>`）下载对应归档与 `package-check-<version>-SHA256SUMS`，校验并解压后即可直接使用：

```bash
sha256sum -c package-check-<version>-SHA256SUMS --ignore-missing
tar -xzf package-check-<version>-linux-amd64.tar.gz
./package-check version --format json
```

## 5. 统一安装与生命周期边界

两类包上传至平台管理台 **应用管理 → 应用部署** 后，统一遵循“**申请 → 审批 → 执行**”流程：

- 安装申请绑定包摘要、目标命名空间、部署原因、运行参数与存储选择，生成不可变计划摘要。
- 平台审批后由后台执行器消费已审批快照与原申请人身份，不依赖前台浏览器会话。
- 原生应用的数据库口令、服务凭据与内部 mTLS 证书由平台在执行阶段按 `native-runtime.json` 声明隔离注入，绝不写入应用包或普通参数。
