# 设备管理模型包（`device-management`）

本目录归档由织新平台官方打包器生成的不可变模型应用包（多文件页面结构 `application/pages/index.json`）及其校验清单。

## 文件清单

- [package.zip](package.zip)：官方可导入模型包（`70.0 KiB`，SHA-256：`261a24d35fe2d9e272cbf442733507b5eec25b46fe2426be4f47ccd20a705634`）
- [SHA256SUMS](SHA256SUMS)：`package.zip` SHA-256 校验值
- [unpacked/](unpacked/)：完整解包结构（含 `package.json`、`application/pages/index.json` 及 `pages/`、`data-sources/`、`entity-views/`、`assets/`、`checksums.json`）
- [source-checks.json](source-checks.json)：打包源码与摘要自检结果
- [schema-preflight.json](schema-preflight.json)：公开 ORM Schema 预检结果（未执行 SQL）

## 本地校验

```bash
sha256sum -c SHA256SUMS
```
