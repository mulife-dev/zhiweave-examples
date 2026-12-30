# 棋牌室预订管理（`chess-room-booking`）

面向运营总览、预订排程、门店包间治理、顾客脱敏档案与投诉闭环的多商户场地预订应用。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`133.0 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/`、`schema-preflight.json`、`source-checks.json` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `chess-room-booking` |
| 稳定 UUID（`application.uuid`） | `8e602de43d0f4a6294b531643b304a89` |
| 包前缀（`pkgPrefix`） | `chessRoomBooking` |
| 业务版本 / 模型修订 | `0.1.0-dev.5` / `modelRevision: 11` |
| 应用分类（`catalog`） | `模拟应用` |
| 实体数 / 字段总数 | 13 / 254（`bookingIntake`、`bookingOrder`、`bookingRule`、`complaint`、`complaintEntry`、`customerProfile`、`merchant`、`openingException`、`orderEvent`、`room`、`roomOccupancy`、`staffAssignment`、`store`） |
| 页面数 / 导航模式 / 数据源 | 26 / `tree` / 57 |
| 实体具名动作 / 应用级动作 | 25 / `audit-pending-orders` |
| 自定义 Go 脚本块 | 5（`bookingIntake.occupancy`、`bookingIntake.event`、`bookingOrder.recordEvent`、`room.checkAvailability`、`bookingOrder.auditPending`） |
| 开放服务能力（`serviceExpose`） | 46 项 |
| 授权角色模板 | `analyst`（运营观察员）、`frontdesk`（门店前台）、`store-manager`（门店经理）、`platform-ops`（平台运营治理）、`channel-ingestor`（渠道与模拟采集）、`observation-ops`（运行观察员） |
| 外观图片资源（`assets/`） | 4 项 |
| `package.zip` SHA-256 | `ddebb551583373fef923f19e427d62a32c4a547d22dc52050d2242bad19df527` |

## 能力亮点

- 13 实体 / 254 字段完整建模，涵盖 `audit`、`computed`、`refCopy` 与 `nonOverlapping` 防重叠约束
- 25 项具名实体动作（含直接脚本动作 `room.checkAvailability`）+ 应用级动作 `audit-pending-orders`
- `codeGenerator`、`totalizator`、`masking`、`operationlog` 内建功能块与 5 个 Go 脚本块
- 26 页 / 57 数据源多文件树形工作台（含排班看板、投诉详情与预填新增表单、只读入单视图）、46 项开放服务能力与 6 套角色模板

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
