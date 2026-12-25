# 设备管理（`device-management`）

面向工业园区、车间与产线的设备台账、监测采集、阈值自动派生告警、设备全生命周期状态动作与维保工单管理。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`70.0 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/`、`schema-preflight.json`、`source-checks.json` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `device-management` |
| 稳定 UUID（`application.uuid`） | `91bc30d3ee955b09b75fdaffc0231e25` |
| 包前缀（`pkgPrefix`） | `deviceManagement` |
| 业务版本 / 模型修订 | `0.2.0-dev.1` / `modelRevision: 6` |
| 应用分类（`catalog`） | `模拟应用` |
| 实体数 / 字段总数 | 6 / 108（`alarm`、`category`、`device`、`location`、`maintenance`、`telemetry`） |
| 页面数 / 导航模式 / 数据源 | 12 / `tree` / 15 |
| 实体具名动作 / 应用级动作 | 11 / `sweep-open-alarms` |
| 自定义 Go 脚本块 | 5（`telemetry.evaluateThresholds`、`telemetry.heartbeat`、`maintenance.onClose`、`device.runDiagnostic`、`alarm.sweepOpen`） |
| 开放服务能力（`serviceExpose`） | 24 项 |
| 授权角色模板 | `observer`（只读观察员）、`operator`（设备运维）、`master-data`（设备基础资料维护）、`collector`（模拟数据采集）、`observation-ops`（运行观察员） |
| 外观图片资源（`assets/`） | 4 项 |
| `package.zip` SHA-256 | `5553c04a64247a932b8177110fe52fa820791b2ea34b52bd4fa693326786f6e5` |

## 能力亮点

- 自引用区域树（`location.parent`）与设备/分类/告警/维保完整关系链
- 阈值评估与心跳联动、直接脚本动作 `device.runDiagnostic` 与应用级巡检动作 `sweep-open-alarms`
- 5 个多文件 Go 脚本功能块（`main.go` + `validation.go`）与 4 张受控外观资源
- 12 页 / 15 数据源多文件树形工作台、24 项开放服务能力与 5 套 CAS 角色模板

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
