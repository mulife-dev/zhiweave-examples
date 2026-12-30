# 客户服务工单（轻量展示）（`support-desk`）

验证无冻结页面时自动实体运行壳（`ApplicationRuntimeShell`）效果的轻量工单与知识库应用。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`5.7 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `supportDesk` |
| 稳定 UUID（`application.uuid`） | `306f98b0b470444a8cba397bd227b1be` |
| 包前缀（`pkgPrefix`） | `supportDesk` |
| 业务版本 / 模型修订 | `1.0.0` / `modelRevision: 1` |
| 应用分类（`catalog`） | `business` |
| 实体数 / 字段总数 | 3 / 20（`CustomerAccount`、`KnowledgeArticle`、`ServiceTicket`） |
| 页面数 / 导航模式 / 数据源 | 0 / `auto-shell` / 0 |
| 实体具名动作 / 应用级动作 | 0 / 0 |
| 自定义 Go 脚本块 | 0 |
| 开放服务能力（`serviceExpose`） | 15 项 |
| 授权角色模板 | `viewer`（只读观察员）、`agent`（客服坐席） |
| 外观图片资源（`assets/`） | 0 项 |
| `package.zip` SHA-256 | `1997d69a5785c097b366acdea52ee86d2388aa829179ab225c0d7450dad68706` |

## 能力亮点

- 3 实体 / 20 字段（`CustomerAccount`、`ServiceTicket`、`KnowledgeArticle`），`ServiceTicket.customer` 已升级为 `CustomerAccount` 引用
- 空多文件页面索引（零冻结页面），运行时依据实体元数据自动生成导航、列表、详情与表单
- 15 项标准 CRUD 开放服务能力与 2 套 CAS 使用角色模板（`viewer`、`agent`）

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
