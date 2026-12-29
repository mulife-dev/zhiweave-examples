# 供应商库存与补货管理模型包（`vendor-managed-inventory`）

本目录归档由织新平台官方打包器生成的不可变模型应用包（多文件页面结构 `application/pages/index.json`）及其校验清单。

## 文件清单

- [package.zip](package.zip)：官方可导入模型包（`97.2 KiB`，SHA-256：`e085496bd3ad2b1598a3b1d14ea98f17408a40f6ea30fb18cf02613bb847570e`）
- [SHA256SUMS](SHA256SUMS)：`package.zip` SHA-256 校验值
- [unpacked/](unpacked/)：完整解包结构（含 `package.json`、`application/pages/index.json` 及 `pages/`、`data-sources/`、`entity-views/`、`assets/`、`checksums.json`）
- [source-checks.json](source-checks.json)：打包源码与摘要自检结果
- [schema-preflight.json](schema-preflight.json)：公开 ORM Schema 预检结果（未执行 SQL）

## 本地校验

```bash
sha256sum -c SHA256SUMS
```
