# 供应商库存与补货管理（`vendor-managed-inventory`）

聚焦供应商目录、多仓温区货架容量利用、门店库存安全防线、调拨通知单全内建功能块协同与补货履约。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`105.2 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/`、`schema-preflight.json`、`source-checks.json` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `vendor-managed-inventory` |
| 稳定 UUID（`application.uuid`） | `7c4a91e6b2d84f039a5e1d8c6f3b2041` |
| 包前缀（`pkgPrefix`） | `inventory` |
| 业务版本 / 模型修订 | `0.1.0-dev.1` / `modelRevision: 6` |
| 应用分类（`catalog`） | `模拟应用` |
| 实体数 / 字段总数 | 12 / 222（`consignmentNote`、`inventoryAlert`、`product`、`productSpec`、`replenishmentLine`、`replenishmentOrder`、`shelf`、`stockMovement`、`store`、`storeInventory`、`supplier`、`warehouse`） |
| 页面数 / 导航模式 / 数据源 | 27 / `tree` / 43 |
| 实体具名动作 / 应用级动作 | 29 / `scan-low-stock` |
| 自定义 Go 脚本块 | 5（`stockMovement.alert`、`replenishmentLine.alert`、`replenishmentOrder.complete`、`storeInventory.checkReplenishmentNeed`、`inventory.scanLowStock`） |
| 开放服务能力（`serviceExpose`） | 44 项 |
| 授权角色模板 | `inventory-viewer`（库存审计只读）、`warehouse-operator`（仓储物流专员）、`store-clerk`（门店仓店店员）、`supply-manager`（供应链运营经理）、`inventory-ingestor`（终端与网关采集）、`observation-ops`（运行观察员） |
| 外观图片资源（`assets/`） | 4 项 |
| `package.zip` SHA-256 | `c2c17abf39230442be1308798f886689d3f1a0b5b6e9401419cdc753ac776fd7` |

## 能力亮点

- 12 实体 / 222 字段，验证多引用切片状态围栏、自引用供应商树与货架利用率统计
- 29 项具名实体动作（含调拨单 3 动作与直接脚本动作 `storeInventory.check-replenishment-need`）+ 应用级动作 `scan-low-stock`
- `consignmentNote` 4 类内建功能块协同及 5 个 Go 脚本块（含告警派生、签收账实联动与自动巡检）
- 27 页 / 43 数据源多文件树形工作台、44 项开放服务能力与 6 套角色模板

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
