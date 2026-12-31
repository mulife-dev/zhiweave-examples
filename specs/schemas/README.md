# 应用包 JSON Schema 索引（Draft 2020-12）

本目录提供模型应用包（`magic.model-package/v1`）与原生应用包（`magic.deployment-package/v1`）的严格 JSON Schema（Draft 2020-12），严格清单默认启用 `additionalProperties: false`，与平台后端严格 JSON 解码器保持一致。

## 模型应用包 Schema（`model-package/v1/`）

- [package.schema.json](model-package/v1/package.schema.json) — `package.json`（`magic.model-package/v1`）
- [checksums.schema.json](model-package/v1/checksums.schema.json) — `checksums.json`
- [application-metadata.schema.json](model-package/v1/application-metadata.schema.json) — `application/metadata.json`
- [entity.schema.json](model-package/v1/entity.schema.json) — `application/entities/*.json`
- [pages-index.schema.json](model-package/v1/pages-index.schema.json) — `application/pages/index.json`
- [blocks-index.schema.json](model-package/v1/blocks-index.schema.json) — `application/blocks/index.json`
- [block-definition.schema.json](model-package/v1/block-definition.schema.json) — `application/blocks/<dir>/definition.json`
- [assets-index.schema.json](model-package/v1/assets-index.schema.json) — `assets/index.json`

## 原生应用包 Schema（`deployment-package/v1/`）

- [package.schema.json](deployment-package/v1/package.schema.json) — `package.json`（`magic.deployment-package/v1`）
- [checksums.schema.json](deployment-package/v1/checksums.schema.json) — `checksums.json`（`magic.checksums/v1`）
- [release.schema.json](deployment-package/v1/release.schema.json) — `release/release.json`（`magic.release/v1`）
- [image.schema.json](deployment-package/v1/image.schema.json) — `release/image.json`（`magic.image/v1`）
- [authorization-catalog.schema.json](deployment-package/v1/authorization-catalog.schema.json) — `release/authorization-catalog.json`（`magic.authorization-catalog/v1`）
- [app.schema.json](deployment-package/v1/app.schema.json) — `deployment/app.json`（`magic.application/v1`）
- [native-runtime.schema.json](deployment-package/v1/native-runtime.schema.json) — `deployment/native-runtime.json`（`magic.native-runtime/v1`）
- [orchestration.schema.json](deployment-package/v1/orchestration.schema.json) — `orchestration.json`（`magic.deployment-orchestration/v1`）

## 校验说明

1. 使用 Python `jsonschema`（Draft 2020-12）快速校验单个 JSON 文件结构与字段约束：

```python
import json
from jsonschema import Draft202012Validator

schema = json.load(open("schemas/deployment-package/v1/native-runtime.schema.json", encoding="utf-8"))
doc = json.load(open("deployment/native-runtime.json", encoding="utf-8"))
Draft202012Validator(schema).validate(doc)
```

2. 跨文件语义、ZIP 安全边界、全文件摘要与平台准入校验请使用统一离线工具 `package-check validate`（见 [应用包规范总览](../spec-application-packages-overview.md)）。
