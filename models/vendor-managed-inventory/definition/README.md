# 供应商库存与补货管理权威定义源文件（`vendor-managed-inventory`）

本目录保留模型驱动应用的作者定义源文件，便于开发者对照阅读与二次学习：

- `application/metadata.json`：应用元数据、存储槽声明、应用级动作与授权声明（`magic.application-authorization/v1`）
- `application/entities/`：各业务实体定义 JSON（字段类型、三档取值规则、关联引用、写入规则与服务开放开关）
- `application/pages/index.json` 与 `pages/`、`data-sources/`、`entity-views/`：多文件冻结页面定义（`magic.application-ui/v1`）、导航树、数据源与视图元信息
- `application/blocks/`：自定义 Go 脚本功能块索引（`magic.application-function-blocks/v1`）与源码文件
- `assets/`：受控图标与页面外观资源
- `profile.json` / `readiness.json`：应用档案与就绪说明元数据

详细字段与契约规范请查阅官方文档：[模型应用定义指南](https://www.muidea.com/docs/guides/model-app-definition/)。
