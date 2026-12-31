# 原生应用包规范（`magic.deployment-package/v1`）

本规范定义织新平台独立容器原生应用包的唯一现行结构、字段契约、安全基线、依赖注入与认证授权声明。总览与 ZIP 安全红线见 [应用包规范总览](spec-application-packages-overview.md)。

## 1. 标准 9 文件结构

可移植原生应用包（`.zip`）采用以下精确路径集合（`assets/icon.png` 或 `assets/icon.jpeg` 为可选，其余 8 个文件必填）：

```text
<app>-<version>-bundle.zip/
├── package.json                        # 包清单（magic.deployment-package/v1）
├── checksums.json                      # 全文件 SHA-256 与字节大小清单（magic.checksums/v1）
├── assets/
│   └── icon.png                        # 可选：PNG/JPEG 应用图标（≤ 512 KiB，≤ 2048×2048）
├── release/
│   ├── release.json                    # 不可变版本摘要清单（magic.release/v1）
│   ├── image.json                      # 主 OCI 镜像引用与不可变摘要（magic.image/v1）
│   └── authorization-catalog.json      # 构建导出的权限路由目录（magic.authorization-catalog/v1）
├── deployment/
│   ├── app.json                        # 核心运行声明（magic.application/v1）
│   └── native-runtime.json             # 多组件、参数、依赖与卷编排（magic.native-runtime/v1）
└── orchestration.json                  # 可移植授权、入口、能力与服务发布意图（magic.deployment-orchestration/v1）
```

> **禁止放入可移植 ZIP 的文件**：`deployment/cas.json`、`deployment/ingress.json`、`deployment/service.json`、`image/oci-layout/` 以及任何 `.env`、私钥、证书或宿主机路径配置。前三者仅在审批安装时由平台根据目标命名空间与 `orchestration.json` 动态物化。

## 2. 文件与 JSON Schema 映射

| 包内路径 | `apiVersion` | JSON Schema |
| --- | --- | --- |
| `package.json` | `magic.deployment-package/v1` | [package.schema.json](schemas/deployment-package/v1/package.schema.json) |
| `checksums.json` | `magic.checksums/v1` | [checksums.schema.json](schemas/deployment-package/v1/checksums.schema.json) |
| `release/release.json` | `magic.release/v1` | [release.schema.json](schemas/deployment-package/v1/release.schema.json) |
| `release/image.json` | `magic.image/v1` | [image.schema.json](schemas/deployment-package/v1/image.schema.json) |
| `release/authorization-catalog.json` | `magic.authorization-catalog/v1` | [authorization-catalog.schema.json](schemas/deployment-package/v1/authorization-catalog.schema.json) |
| `deployment/app.json` | `magic.application/v1` | [app.schema.json](schemas/deployment-package/v1/app.schema.json) |
| `deployment/native-runtime.json` | `magic.native-runtime/v1` | [native-runtime.schema.json](schemas/deployment-package/v1/native-runtime.schema.json) |
| `orchestration.json` | `magic.deployment-orchestration/v1` | [orchestration.schema.json](schemas/deployment-package/v1/orchestration.schema.json) |

## 3. 逐文件契约说明

### 3.1 `package.json`

| 字段 | 类型 | 必填 | 约束说明 |
| --- | --- | :---: | --- |
| `apiVersion` | `string` | 是 | 固定 `"magic.deployment-package/v1"` |
| `applicationRef` | `object` | 是 | `{ uuid, name }`，须与其余清单完全一致 |
| `releaseVersion` | `string` | 是 | 三段数字版本号（如 `"0.1.0"`），不得带 `v` 前缀 |
| `icon` | `object` | 否 | 使用包内图标时写 `{ path: "assets/icon.png", mediaType: "image/png", digest: "sha256:<64hex>" }`（也支持 `assets/icon.jpeg` 或内置 `builtin`） |

**注意**：原生包 `package.json` **没有** `runtimeType` 字段，传入会导致严格解码拒绝。

### 3.2 `checksums.json`

- `apiVersion` 固定 `"magic.checksums/v1"`。
- `files[]` 必须精确覆盖包内除 `checksums.json` 外的**全部**文件（包括 `package.json` 与 `assets/icon.png`）。
- 每项包含 `path`（归一化相对路径）、`size`（正整数，字节大小）与 `digest`（`sha256:<64-lowercase-hex>`，71 字符）。

### 3.3 `release/release.json`

| 字段 | 类型 | 必填 | 格式要求 |
| --- | --- | :---: | --- |
| `apiVersion` | `string` | 是 | 固定 `"magic.release/v1"` |
| `applicationRef` | `object` | 是 | `{ uuid, name }` |
| `version` | `string` | 是 | 三段数字版本号，须等于 `package.json.releaseVersion` |
| `imageDigest` | `string` | 是 | **必须带 `sha256:` 前缀**（71 字符），且等于 `release/image.json.digest` |
| `authorizationCatalogDigest` | `string` | 是 | **必须是无 `sha256:` 前缀的 64 位小写 hex**，等于 `release/authorization-catalog.json` 原始字节的 SHA-256 |

> **高频踩坑警示（`authorizationCatalogDigest` 前缀差异）**
>
> 为保持与既有已发布应用包完全兼容，平台对两个摘要字段采用不同格式：
>
> - 正确：`imageDigest: "sha256:84ec...cee3"`（带前缀，71 字符）
> - 正确：`authorizationCatalogDigest: "83e35d3e5bb73c9e7efb54b3561ee02608158ebb9ef343bcd40287bbdb70e0da"`（**无**前缀，64 字符）
> - 错误：`authorizationCatalogDigest: "sha256:83e35d3e..."`（会导致校验拒绝）
>
> 使用 `package-check pack --type native` 会自动按精确字节重算并写入正确格式。

### 3.4 `release/image.json`

- `apiVersion`: `"magic.image/v1"`
- `reference`: OCI 镜像仓库路径（如 `"docker.io/example/my-app"`）
- `tag`: 可选镜像标签（无标签时安装器按 `reference@digest` 固定拉取）
- `digest`: 不可变摘要 `sha256:<64-lowercase-hex>`
- `manifestDigest`: 可选，多架构 manifest list 摘要

### 3.5 `release/authorization-catalog.json`

- `apiVersion`: `"magic.authorization-catalog/v1"`
- `entries[]`: 每项声明 `ownerModule`（必须以 `"/modules/"` 开头，如 `"/modules/ledger-demo"`，严禁占用平台保留模块前缀）、`version`（**固定为 `"0.0.1"`**，不得随 `release.json.version` 递增，否则校验报 `catalog entry is invalid`）与非空 `bindings[]`（`minItems: 1`）。
- 每条 `binding` 字段：`scope`、`audience`、`privilegeModule`（须与 `ownerModule` 一致且以 `"/modules/"` 开头）、`privilegePath`、`privilegeValue`（**仅允许单权限位整数**：`1`=执行、`2`=写、`4`=读、`8`=删除；严禁使用 `3`/`5`/`6`/`7` 等组合掩码，会被校验器拒绝）、`scene`（`"usage" | "management" | "operations"`）、`namespaceMode`（`"namespace" | "platform" | "self"`）、`targetMode`（`"home" | "managed"`）、`subjectKinds[]`（`"human"` / `"service"`）、`resourceKey`（须匹配 `^[a-z0-9._-]{1,120}$`）。
- 应用若无受保护 HTTP 路由，可声明空数组 `entries: []`。

### 3.6 `deployment/app.json`

- `apiVersion`: `"magic.application/v1"`
- `applicationRef`: `{ uuid, name }`
- `releaseRef`: `{ application, version }`
- `runtime.application`: `{ pkgPrefix?, icon, catalog, description, storageRequired }`（若 `package.json` 含 `icon.path`，此处 `icon` 须精确一致）
- `runtime.listeners[]`: `{ key, protocol: "http", port, readyPath }`（`orchestration.json.ingresses[].target.listenerRef` 引用此处的 `key`）
- `runtime.directories`: 容器内标准四目录，推荐使用 `config: "/var/app/config"`、`data: "/var/app/data"`、`log: "/var/app/log"`、`temp: "/var/app/temp"`，四目录不得重叠或位于 `/dev`、`/proc`、`/run`、`/sys`
- `runtime.configuration`: 非敏感应用默认配置对象（禁止放入密码、私钥或令牌）

### 3.7 `deployment/native-runtime.json`

`apiVersion` 固定 `"magic.native-runtime/v1"`，含 `applicationRef`、`singleton`、`installationScope`（`"namespace"` 或 `"platform"`，其中 `"platform"` 仅限默认命名空间安装）、`parameters`、`install`、`components[]`、`volumes[]`、`dependencies`、`ingressTargets[]`、`identityBindings[]`。

#### `parameters` 与 `install`（安装向导参数与校验）

- `parameters` 为**对象映射**（键为参数名，上限 64 个），支持 `type`（`"string" | "integer" | "boolean"`）、`label`、`required`、`default`（字符串形式）、`enum`、`pattern`、`min`/`max`（仅 `integer`）、`visibleWhen`/`requiredWhen`（`{ key, equals }`）。
- 平台上下文注入（仅 `string` 类型，与 `defaultFrom` 互斥）：
  - `platformContext.defaultNamespace`
  - `platformContext.targetNamespace`
  - `platformContext.oauthIssuer`
  - `platformContext.casServiceEndpoint`
- `install.sections[]`：表单分组（`id`、`title`、`description?`、`fields[]`）。
- `install.constraints[]`：跨字段/跨依赖声明式规则，支持 `allOrNone`、`mutuallyExclusive`、`uniqueValues`、`tlsKeyPairMatch`、`visibleWhen`、`requiredWhen`。

#### `components[]`（容器组件与安全基线）

| 字段 | 说明与约束 |
| --- | --- |
| `key` | 组件标识，同包内唯一 |
| `image` | `magic.image/v1` 对象（必填，须含不可变 `digest`） |
| `entrypoint` / `command` | 可选字符串参数数组（上限 128 项） |
| `workingDir` | 可选容器绝对路径 |
| `user` | 推荐显式非 root 数字 UID:GID（如 `"65532:65532"`） |
| `restart` | `"no" | "always" | "unless-stopped" | "on-failure"` |
| `stopGracePeriodSeconds` | 优雅停机宽限秒数（如 `15`、`30`、`60`） |
| `readOnly` | 推荐 `true`（只读根文件系统） |
| `tmpfs` | 可选临时可写目录数组（如 `["/tmp:rw,noexec,nosuid,size=32m"]`），禁止覆盖 `/var/app/secret`、`/etc`、`/proc`、`/sys`、`/dev` 或已挂载卷 |
| `capDrop` | 推荐 `["ALL"]` |
| `networkScope` | 网络域：`""`/`"runtime"`（平台运行网络）、`"appInternal"`（应用专属内部隔离网络）、`"bridge"`（双网桥接，同时接入内部网与运行网） |
| `mountRuntimeConfig` | 可选布尔值；缺省仅挂载至唯一 `ingressTargets` 组件的 `/var/app/config/application.toml:ro` |
| `ports[]` | `{ key, port, protocol: "http"|"https"|"tcp", hostPort?, hostPortParameterRef? }`；`hostPort` 仅用于 `tcp`（`1024..65535`），避开保留端口 `6379`/`8080`/`8443`/`9090` |
| `readiness` | `http`（须含 `portRef` 与 `path`）、`tcp`（须含 `portRef`，省略 `path`）或 `containerHealth`（省略 `portRef` 与 `path`，依赖镜像 `HEALTHCHECK`）；**`appInternal` 组件强制要求 `containerHealth`** |
| `dependsOn[]` | `{ componentRef, condition: "started"|"ready", timeoutSeconds: 1..600 }`，禁止成环 |
| `mounts[]` | `{ volumeRef, target, readOnly? }`，须引用已声明的 `volumes` 且目标不重叠 |
| `environment` | 键值映射；每个值对象**必须且只能**指定以下 4 种来源之一 |

`environment` 四选一来源：

1. `literal`：固定非敏感字符串常量。
2. `parameterRef`：引用 `parameters` 中的已声明键。
3. `componentEndpointRef`：`{ component, port }`，解析为同网络可达组件的内网 URL（如 `https://<host>:9443`）。
4. `dependencyOutputRef`：`{ binding, output }`，引用 `dependencies` 中对应键的输出（见下表）。

#### 网络域可达矩阵

| 源组件 \ 目标组件 | `runtime`（或空） | `bridge` | `appInternal` |
| --- | :---: | :---: | :---: |
| `runtime`（或空） | 可达 | 可达 | **不可达** |
| `bridge` | 可达 | 可达 | 可达 |
| `appInternal` | **不可达** | 可达 | 可达 |

`appInternal` 组件禁止被 `ingressTargets` 暴露，也禁止作为运行提供方。

#### `volumes[]`（持久化存储）

- `backend`: 固定 `"localDirectory"`
- `scope`: `"component"`（仅限单一消费者）或 `"application"`
- `accessMode`: `"singleWriter"`（单一消费者）、`"sharedReadOnly"` 或 `"sharedReadWrite"`
- `consumers[]`: 允许挂载此卷的组件 `key` 数组
- `retainOnUninstall`: 固定 `true`（卸载默认保留数据）
- `capacity`: 可选字节容量上限

#### `dependencies`（必须是 JSON 对象映射，严禁写成数组）

键为依赖标识（如 `db-primary`、`service-file`、`signing-keyset`、`internal-mtls-worker`），值对象支持以下 4 类 `kind`：

| `kind` | 必填/特有字段 | 允许的 `dependencyOutputRef.output` |
| --- | --- | --- |
| `database` | `engine: "postgresql"`, `isolation: "schema"`, `provisioningModes?: ["allocate"|"specified"|"external"|"catalog"]`, `consumers[]` | `host`, `port`, `database`, `schema`, `username`, `password-file` |
| `service` | `contract`（如 `"magic.file/v1"`）, `operations[]`（如 `["bound-files.read","bound-files.write"]`）, `consumers[]` | `endpoint` |
| `secret` | `format?`（`"opaque"|"text"|"json"|"pem-cert"|"pem-key"`）, `accept?`, `inputModes?`（`"upload"|"paste"|"generate"`）, `generator?`（`"ed25519-keyset"|"random-hex-32"`）, `consumers[]` | `path` |
| `internalMtls` | `serverComponent`, `clientConsumers[]`, `consumers[]`（须严格等于 `serverComponent ∪ clientConsumers`） | `ca-cert`, `server-cert`, `server-key`, `client-cert`, `client-key` |

### 3.8 `orchestration.json`

`apiVersion` 固定 `"magic.deployment-orchestration/v1"`（**不是** `magic.native-orchestration/v1`），含 `applicationRef`、`authorization?`、`ingresses[]`、`capabilities[]?`、`services[]`。

- **`authorization`**：
  - `namespaceKey`: 推荐 `"target"`
  - `roles[]`: 每项含 `key`、`name`、`group`、`description`、`privilegeSource: { kind: "scopeRefs", refs[] }`、`scene`（`"usage"|"management"|"operations"`）、`namespaceMode`（`"namespace"|"platform"|"self"`）、`subjectKinds[]`、`humanAssignable`
  - `profiles[]`: 可选权限模板集合（引用本包内角色且 `scene` 一致）
  - `tierRoleBindings`: 可选 `{ viewer?, editor?, manager? }`；**仅限启用了 Portal 入口的应用**声明，所引角色必须为 `scene: "usage"`、`namespaceMode: "namespace"`、`humanAssignable: true` 且含 `"human"` 主体
  - `initialAdminRoleRefs[]`: 安装时初始授予管理员的角色，**严禁**包含 `usage` 或不可人工分配的角色（必须为 `scene: "management"`、`humanAssignable: true`）
  - `identities[]`:
    - `kind: "browser"`（前端 PKCE SPA Public Client）：`credentialRef` 必须为空、`roleRefs` 与 `endpointRoleRefs` 必须为空数组，且须声明非空 `redirectPaths`、`audiences`、`scopeRefs`（禁止引用平台保留 audience/scope 前缀）
    - `kind: "service"`（后端 M2M 机密客户端）：须声明 `credentialRef`、`roleRefs`（支持 `"service"` 主体），且 `endpointRoleRefs ⊆ roleRefs`，禁止声明 `redirectPaths`
  - `accounts[]` 与 `runtimeSecurityBindings[]`: 按需声明，默认留空数组 `[]`
- **`ingresses[]`**：
  - 含 `key`、`visibility`（`"external"|"internal"`）、`protocol: "http"`、`hostnamePolicy`（外部入口为 `"targetNamespaceDefault"` 或 `"allTenants"`，后者仅限 `installationScope: "platform"` 且 `transportSecurity: "required"`；内部入口留空）、`pathPrefix`、`target: { listenerRef }`（引用 `app.json.runtime.listeners[].key`）、`pathHandling`（`"preserve"|"stripPrefix"`）、`transportSecurity`（`"required"|"optional"|"disabled"`）、`authPolicy`（`"none"|"platformAuthenticated"`）。
  - 可选 `portal`: `{ enabled, showName?, icon?, category?, description?, launchPath?, openMode?: "sameTab"|"newTab" }`。同一应用最多一个启用 Portal 的外部入口。
  - 可选独立访问入口与匿名路由（仅限 `visibility: "external"`、`protocol: "http"`、`transportSecurity: "required"`）：
    - `standalone`: `{ enabled, mode?: "directPrefix"|"ingressAlias", defaultEntryKey?, supportedChromes?: ["app"|"minimal"|"none"], embedCapable? }`。启用后可通过 `/apps/<instanceKey>/` 提供统一 H5/移动端或轻量集成入口；`defaultEntryKey` 若非空必须匹配 `standaloneEntries[].key`。
    - `standaloneEntries[]`（上限 32 项）: `{ key, showName, launchPath, platforms?: ["desktop"|"mobile"], allowAnonymous? }`；若 `allowAnonymous: true`，其 `launchPath` 必须被至少一条 `anonymousRoutes[].pathPrefix` 按路径边界覆盖。
    - `anonymousRoutes[]`（上限 32 项）: `{ key, pathPrefix, methods: ["GET"|"HEAD"|"POST"|"OPTIONS"], rateLimitRPS?: 1..100, rateLimitBurst?: 1..200, description? }`。`pathPrefix` 必须为非根相对子路径且避开 `/api`、`/oauth`、`/.well-known`、`/panel`、`/portal`、`/workbench`、`/login`、`/assets`、`/apps` 等平台保留前缀；严禁在未显式声明时由运维侧强制开启匿名访问。
    - 当声明了 `standaloneEntries` 或 `anonymousRoutes` 时，`standalone.enabled` 必须为 `true`。
- **`capabilities[]` 与 `services[]`**：
  - 若声明 `capabilities[]`，至少须有一个 `services[]` 条目引用。
  - 每项 `capability` 声明 `key`、`showName`、`componentRef`、`portRef`、`upstreamPath`、`operation`（HTTP 方法、路径模板等元数据）。
  - 每项 `service` 声明 `key`、`showName`、`catalog`、`description`、`capabilityRefs[]` 与 `publication`（`visibility`: `"targetNamespace" | "allNamespaces"`、`allowSubscription`、`requireApproval`、`maxSubscriptions`、`maxQPS`、`dailyQuota`）。

## 4. OCI 容器与前端 PKCE SSO 运行基线

1. **容器镜像**：使用非 root `USER 65532:65532`、exec 形式 `ENTRYPOINT`、`STOPSIGNAL SIGTERM`、`127.0.0.1` loopback `HEALTHCHECK`（对 `appInternal` + `containerHealth` 必需），禁止在镜像内固化密码、私钥或租户域名。
2. **浏览器 OAuth2 PKCE SSO**：换票请求与 Bearer API 请求一律设置 `credentials: "omit"` 并携带 `client_namespace`；使用 `S256` 质询与 `nonce`；与宿主门户之间的 `postMessage` 双向严格校验 `event.origin === window.location.origin`（跨域嵌入场景必须校验白名单中的精确 `https://` Origin），禁止使用 `"*"`。
3. **跨域 `iframe` 与匿名隔离**：跨域嵌入统一采用 First-Party Popup PKCE + 同源 `BroadcastChannel` / `opener.postMessage` 换取内存态 Token（严禁将 `access_token` 落盘或通过 URL 传递）；`anonymousRoutes[]` 与认证路由物理隔离，仅按实例管理员显式启用并受限流与最长 90 天有效期约束。
4. **非 root 凭据权限**：声明 `identityBindings` 的组件，其运行凭据会按组件数字 `UID:GID` 以 `0600` 权限隔离挂载到 `/var/app/secret/runtime/authorization/<credentialRef>`。
