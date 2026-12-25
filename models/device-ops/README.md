# 设备资产管理（轻量展示）（`device-ops`）

验证树形导航冻结页面工作台（`navigationMode: "tree"`）的轻量设备台账与保养工单应用。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`9.4 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `deviceOps` |
| 稳定 UUID（`application.uuid`） | `3a4ac6c7d6394b54842c038cd46d7c5b` |
| 包前缀（`pkgPrefix`） | `deviceOps` |
| 业务版本 / 模型修订 | `1.0.0` / `modelRevision: 1` |
| 应用分类（`catalog`） | `operations` |
| 实体数 / 字段总数 | 2 / 15（`DeviceAsset`、`MaintenanceTicket`） |
| 页面数 / 导航模式 / 数据源 | 3 / `tree` / 4 |
| 实体具名动作 / 应用级动作 | 0 / 0 |
| 自定义 Go 脚本块 | 0 |
| 开放服务能力（`serviceExpose`） | 10 项 |
| 授权角色模板 | 使用默认应用级访问授权 |
| 外观图片资源（`assets/`） | 0 项 |
| `package.zip` SHA-256 | `eef2f5d2848d683b7138ff1b1cde22bb47b05f82e40409845fdf2ff153755a06` |

## 能力亮点

- 2 实体 / 15 字段（`DeviceAsset`、`MaintenanceTicket`），适合作为最小冻结页面应用入门样板
- 3 页 / 4 数据源多文件树形工作台（总览指标卡、分布图与列表联动）
- 10 项标准 CRUD 开放服务能力，无复杂脚本依赖，开箱即装

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
