# 模型应用包规范（`magic.model-package/v1`）

本规范定义织新平台 `runtimeType: "model-driven"` 模型应用包的唯一现行结构、字段契约、完整性摘要与准入红线。总览与安全红线见 [应用包规范总览](spec-application-packages-overview.md)。

## 1. 标准目录结构

模型应用分为源码编写目录（`definition/`）与可分发冻结包（`package.zip` / `package/unpacked/`）。冻结包根目录结构如下：

```text
<model-package.zip>/
├── package.json                        # 包清单与六摘要入口（必填）
├── checksums.json                      # 全文件 SHA-256 与字节大小清单（必填）
├── application/
│   ├── metadata.json                   # 应用元数据、存储与内置授权声明（必填）
│   ├── entities/
│   │   └── <entityName>.json           # 单层实体定义（字段、写规则、块绑定、开放能力）
│   ├── pages/
│   │   ├── index.json                  # 多文件页面总索引（必填）
│   │   ├── pages/<pageKey>.json        # 独立页面定义
│   │   ├── data-sources/<key>.json     # 独立数据源定义
│   │   └── entity-views/<entity>.json  # 实体展示视图配置
│   └── blocks/
│       ├── index.json                  # 功能块总索引（必填）
│       └── <blockDir>/
│           ├── definition.json         # 功能块元信息、入出参与源码清单
│           └── *.go                    # 显式列出的源码文件
├── assets/                             # 可选：静态图片资源
│   ├── index.json                      # 资源索引（magic.application-assets/v1）
│   ├── icon.png                        # 可选：应用图标（png 或 jpeg）
│   └── <assetFile>
└── bootstrap/                          # 可选：参考数据初始化
    └── reference-data/
        ├── index.json
        └── *.json
```

> 禁止使用已废弃的单文件页面格式 `application/pages/definition.json`，也不得在同一个包中同时存在旧路径 `model/application.json` 与 `application/metadata.json`。

## 2. 核心 JSON 文件与 Schema 映射

| 包内路径 | `apiVersion` / `schemaVersion` | JSON Schema |
| --- | --- | --- |
| `package.json` | `magic.model-package/v1` | [package.schema.json](schemas/model-package/v1/package.schema.json) |
| `checksums.json` | `magic.checksums/v1` | [checksums.schema.json](schemas/model-package/v1/checksums.schema.json) |
| `application/metadata.json` | —（含 `authorization.apiVersion: magic.application-authorization/v1`） | [application-metadata.schema.json](schemas/model-package/v1/application-metadata.schema.json) |
| `application/entities/*.json` | —（含 `writeRules.apiVersion: magic.entity-write-rules/v1`） | [entity.schema.json](schemas/model-package/v1/entity.schema.json) |
| `application/pages/index.json` | `magic.application-ui/v1` | [pages-index.schema.json](schemas/model-package/v1/pages-index.schema.json) |
| `application/blocks/index.json` | `magic.application-function-blocks/v1` | [blocks-index.schema.json](schemas/model-package/v1/blocks-index.schema.json) |
| `application/blocks/<dir>/definition.json` | — | [block-definition.schema.json](schemas/model-package/v1/block-definition.schema.json) |
| `assets/index.json` | `magic.application-assets/v1` | [assets-index.schema.json](schemas/model-package/v1/assets-index.schema.json) |

## 3. 逐文件契约说明

### 3.1 `package.json`

| 字段 | 类型 | 必填 | 约束说明 |
| --- | --- | :---: | --- |
| `apiVersion` | `string` | 是 | 固定 `"magic.model-package/v1"` |
| `kind` | `string` | 是 | 固定 `"ApplicationModelPackage"` |
| `runtimeType` | `string` | 是 | 固定 `"model-driven"` |
| `icon` | `object` | 否 | `{ path?, mediaType?, digest?, builtin? }`；图片文件 ≤ `512 KiB`、≤ `2048 × 2048` 像素（PNG/JPEG），`digest` 格式为 `sha256:<64hex>` |
| `application` | `object` | 是 | `{ uuid, key, displayName, version, modelRevision }`（`modelRevision` 为正整数） |
| `content` | `object` | 是 | 显式文件路径与摘要索引：`application`、`entities[]`（`{key, path}`）、`checksums`、`pages`、`functionBlocks`、`modelDigest`、`artifactDigest`、`pageDigest`、`functionBlocksDigest`，以及可选 `assets`、`referenceData` |
| `requirements` | `array` | 是 | 平台合同依赖数组 `{ kind, key, version }`（如 `ui-contract` / `magic.application-ui` / `v1`、`function-block-contract` / `magic.application-function-blocks` / `v1`） |

### 3.2 `checksums.json`

```json
{
  "apiVersion": "magic.checksums/v1",
  "files": [
    {
      "path": "application/metadata.json",
      "size": 4096,
      "digest": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    }
  ]
}
```

`files` 须精确覆盖包内除 `checksums.json` 外的所有文件（包括 `package.json`），每项 `digest` 均带 `sha256:` 前缀（总长 71 字符）。

### 3.3 `application/metadata.json`

- 应用身份：`uuid`、`name`（与 `package.json` 中 `application.key` 一致）、`showName`、`pkgPrefix`（如 `chessRoomBooking`）、`catalog`、`version`、`description`、`runtimeType: "model-driven"`。
- `storage`：数据库诉求声明，例如 `{ "required": true, "engine": "postgresql", "slots": [{ "name": "primary", "required": true, "isolation": "schema", "extensions": [], "estimatedConnections": 32 }] }`。
- `actions`：应用级业务动作数组（`key`、`showName`、`description`、`tone`、`confirm`、`priority`、`scriptEffect`）。
- `authorization`：`apiVersion: "magic.application-authorization/v1"`，含 `builtinContractDigest`、`dataAccess[]`（`read`/`write`/`delete`）、`entityActions[]`、`appActions[]`、`builtinRoles[]`、`permissions[]`（如内置观察权限 `builtin-todos.read`、`builtin-operation-logs.read`、`builtin-counters.read`）、`templates[]`（推荐 `scene: "usage"`）。

### 3.4 `application/entities/*.json`

每个文件描述一个单层实体的数据模型与行为绑定：

- `name`、`showName`、`pkgPath`（与 `pkgPrefix` 匹配，如 `/<pkgPrefix>`）、`description`、`version`。
- `fields[]`：每个字段包含 `name`、`showName`、`type`（`name`、`pkgPath`、`isPtr`、`elemType`）与 `spec`（`fieldName`、`primaryKey`、`valueDeclare`、`viewDeclare`、`constraint`、`defaultValue`）。
- `uniqueConstraints[]` 与 `indexes[]`：`{ name, fields[] }`。
- `writeRules`：`apiVersion: "magic.entity-write-rules/v1"`，支持 `versionField`、`state`、`actions[]`、`immutable[]`、`assertions[]`、`checks[]`、`audit`、`computed[]`、`nonOverlapping[]` 与 `fileRefs` 等。
- `blockInfo[]`：实体级内置/脚本块绑定（如 `codeGenerator`、`operationlog`、`todo`、`totalizator`、`createEffect`）。
- `serviceExpose`：开放给 API Key 服务治理的实体能力开关（`enabled` 与 `capabilities[]`）。

### 3.5 多文件页面（`application/pages/`）

- `index.json` 必须声明 `schemaVersion: "magic.application-ui/v1"`，并与 `applicationKey`、`applicationUuid`、`modelRevision` 精确对齐。
- `pages[]`、`dataSources[]`、`entityViews[]` 中每一项的 `path` 均为相对于 `application/pages/` 的归一化路径，且文件必须真实存在。
- 支持 `navigationMode`（如 `tree` / `top`）、`navigation[]`、`defaultPage`、`defaultMobilePage`、`defaultPageRules[]`、`timezone`、`statistics`、`actions`、`appActions`、`screen`、`refresh`、`limits`、`filterScopes`。
- 可选 H5 / 独立入口与受控公开页增强字段（均向后兼容）：
  - `index.json`：`defaultMobilePage`（移动端独立入口默认页面 key，必须存在于 `pages[]`）。
  - `pages/*.json`：`platforms`（`"desktop"` / `"mobile"` 非空子集）、`publicAccess`（`mode: "none" | "read" | "submit"`、`allowedFields`、`rateLimit{ rps, burst }`、`requireChallenge`）。`read`/`submit` 禁止声明 `toolbarActions`；`submit` 仅支持单个 `create` 表单且 `allowedFields` 排除主键、版本、状态、审计、`namespace`、`fileRefs`、只读/私密与计算字段。
  - `entity-table.properties.mobileCard`：`{ titleField, subtitleField?, badgeField?, metaFields? }`（最多 6 个摘要字段，须位于表格/数据源字段投影内）。
  - 运行时接入 `/apps/<instanceKey>/`（独立无壳路由）、`/api/v1/web/embedded-apps/<instanceKey>/*`（CHIPS 单实例嵌入式会话）与隔离匿名 API `/api/v1/public/apps/<instanceKey>/pages/<pageKey>[/sources/<sourceKey>/query|/submit]`。

### 3.6 功能块（`application/blocks/`）

- `index.json` 声明 `schemaVersion: "magic.application-function-blocks/v1"` 与 `definitions[]`（每项独占一个一级子目录，如 `intake-occupancy/definition.json`）。
- 每个 `<blockDir>/definition.json` 必须显式列出 `sourceFiles[]`、`entrypoint{ file, function }`、`language`（当前为 `"go"`）、`inputs[]` 与 `outputs[]`。
- 单个包最多 `200` 个功能块、`2001` 个文件、总量不超过 `64 MiB`。

### 3.7 可选静态资源（`assets/`）

- `assets/index.json` 声明 `schemaVersion: "magic.application-assets/v1"` 与 `files[]`（每项含 `key`、`path`、`purpose`、`mime`、`size`、`digest`）。
- 页面外观引用图片必须同时存在于 `assets/index.json` 中并匹配 SHA-256 摘要。

## 4. 关键准入红线与常见陷阱

1. **普通表单（v1 受控写入）与脚本派生来源（v2 可靠来源持久执行）分离**：声明了 `scriptCreateEffect` 的实体须按对应来源写入合同配置表单与字段，不得把可选多引用集合字段误暴露为普通直接写入字段；`package-check validate` 会离线执行表单与动作运行材料校验。
2. **托管文件引用（`FileRefs`）写保护**：声明 `FileRefs` 的实体阻断旧版直写路径，必须通过托管文件绑定接口上传/更新并由所属命名空间隔离管理。
3. **内置观察能力与授权场景**：观察只读角色（待办/操作日志/计数）统一归属 `scene: "usage"`；`application-manager` 自动聚合本应用已声明的观察只读权，而 `application-viewer` / `application-editor` 严格保持最小权限不自动聚合。
4. **动作权限显式授权**：`serviceExpose` 中的业务动作能力 `action:<key>` 仅允许人类 OAuth 调用（经授权核验），不隐式授予数据级别角色或机器订阅凭据。
5. **冻结校验不可变**：发布期派生内置权限与角色；导入、安装与升级阶段仅做纯只读核验，绝不原地修改冻结包字节，确保 `artifactDigest` 确定不变。
