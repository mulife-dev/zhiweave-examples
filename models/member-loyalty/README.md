# 渠道会员积分中心（`member-loyalty`）

聚焦渠道推荐树、会员脱敏与自动编号、松耦合订单回传积分奖励派生及月度积分结算。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`69.8 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/`、`schema-preflight.json`、`source-checks.json` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `member-loyalty` |
| 稳定 UUID（`application.uuid`） | `b411754ba4b45c26bf09d85f4351e43f` |
| 包前缀（`pkgPrefix`） | `memberLoyalty` |
| 业务版本 / 模型修订 | `0.1.0-dev.1` / `modelRevision: 4` |
| 应用分类（`catalog`） | `模拟应用` |
| 实体数 / 字段总数 | 7 / 115（`creditLedger`、`creditReport`、`creditReward`、`loyaltyOrderSync`、`member`、`partner`、`rewardPolicy`） |
| 页面数 / 导航模式 / 数据源 | 15 / `tree` / 21 |
| 实体具名动作 / 应用级动作 | 15 / `summarize-pending-rewards` |
| 自定义 Go 脚本块 | 6（`loyalty.calculateReward`、`loyalty.applyRewardAction`、`member.recalcTierPreview`、`loyalty.summarizePendingRewards`、`member.adjustPoints`、`creditReport.recompute`） |
| 开放服务能力（`serviceExpose`） | 24 项 |
| 授权角色模板 | `loyalty-viewer`（积分审计只读）、`loyalty-clerk`（会员运营专员）、`loyalty-manager`（会员运营总监）、`loyalty-ingestor`（订单回传与网关采集）、`observation-ops`（运行观察员） |
| 外观图片资源（`assets/`） | 4 项 |
| `package.zip` SHA-256 | `af660037b60d2a4e3bb5e115fc5977ed601a870aefdec8bb44a4a2f2ae42c8e2` |

## 能力亮点

- 7 实体 / 115 字段，覆盖推荐树防环、会员编码生成与敏感字段脱敏
- 15 项具名实体动作（含会员冻结/解冻/注销/调分、月结单重算与等级试算）+ 应用级动作 `summarize-pending-rewards`
- 6 个 Go 脚本块（奖励派生、发放/作废与调分流水联动、等级预估、月结重算与待结算汇总）
- 15 页 / 21 数据源多文件树形工作台、24 项开放服务能力与 5 套角色模板

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
