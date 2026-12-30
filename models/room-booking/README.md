# 会议室预订（轻量展示）（`room-booking`）

验证顶部导航冻结页面工作台（`navigationMode: "top"`）的轻量办公空间与会议室预约应用。

## 资产索引

| 资产 | 路径 | 说明 |
| --- | --- | --- |
| 权威定义源 | [definition/](definition/README.md) | `metadata.json`、实体 JSON、多文件页面 `pages/index.json` 与脚本块定义 |
| 可导入模型包 | [package/package.zip](package/package.zip) | 官方导出 `magic.model-package/v1` 归档（`13.2 KiB`） |
| 校验与解包目录 | [package/](package/README.md) | `SHA256SUMS`、`unpacked/` |

## 核心规格（依据 `package/unpacked/` 实测统计）

| 项目 | 数值 / 声明 |
| --- | --- |
| 应用标识（`application.key`） | `roomBooking` |
| 稳定 UUID（`application.uuid`） | `1834348ad36d4671855569205d21d92d` |
| 包前缀（`pkgPrefix`） | `roomBooking` |
| 业务版本 / 模型修订 | `1.0.0` / `modelRevision: 1` |
| 应用分类（`catalog`） | `tool` |
| 实体数 / 字段总数 | 2 / 16（`MeetingRoom`、`RoomReservation`） |
| 页面数 / 导航模式 / 数据源 | 5 / `top` / 7 |
| 实体具名动作 / 应用级动作 | 0 / 0 |
| 自定义 Go 脚本块 | 0 |
| 开放服务能力（`serviceExpose`） | 10 项 |
| 授权角色模板 | `viewer`（只读观察员）、`booker`（会议室预订员） |
| 外观图片资源（`assets/`） | 0 项 |
| `package.zip` SHA-256 | `92eaf5edce64acb6f008e2715e5d9c46b74f309acd3019952d713989d2dd4a11` |

## 能力亮点

- 2 实体 / 16 字段（`MeetingRoom`、`RoomReservation`），含 `MeetingRoom` 关联引用、`datetime` 时段与 `nonOverlapping` 防撞期约束
- 5 页 / 7 数据源多文件顶部导航工作台（含增改表单），内置图标资产
- 10 项标准 CRUD 开放服务能力与 2 套 CAS 使用角色模板（`viewer`、`booker`）

## 快速导入步骤

1. 登录织新平台管理台（私有化环境或官方演示环境 [panel.mulife.vip](https://panel.mulife.vip)）。
2. 进入 **功能管理 → 应用管理 → 应用部署 → 模型包**，上传本目录下的 [package/package.zip](package/package.zip)。
3. 通过统一 3 步安装向导完成预检并提交安装，在 **部署审批** 中选择数据库与运行承载实例后批准启动；随后在 **访问分配** 中授予账号对应角色。

## 相关文档

- [织新平台官网](https://www.muidea.com/)
- [模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)
- [模型规则、动作与脚本实战](https://www.muidea.com/docs/guides/model-rules-and-scripts/)
- [首个应用与服务上线](https://www.muidea.com/docs/getting-started/first-app/)
