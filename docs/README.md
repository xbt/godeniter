# Godeniter 完整文档目录

按模块与使用阶段整理的完整技术手册：

## 核心架构与 Web 开发

* [架构设计与底层机制](./architecture.md)
* [Trie 路由引擎与分组中间件](./routing.md)
* [依赖注入容器 (`inject/`)](./dependency_injection.md)
* [服务端 HTML 模板与无侵入注释语法](./templates.md)
* [参数绑定与结构体校验 (`binding/`)](./binding_validation.md)
* [服务端会话与 Flash 消息 (`session/`)](./session.md)

## 数据、存储与工具库

* [数据库与 ActiveRecord 查询构造器 (`db/`)](./database.md)
* [多存储驱动抽象（Local / WebDAV / S3）(`storage/`)](./storage.md)
* [文件上传与安全校验 (`utils/upload`)](./upload.md)
* [字符串与安全辅助工具 (`utils/str`)](./string_utils.md)

## 运维、调度与桌面交付

* [统一引导器 (`boot/`)](./boot.md)
* [计划任务调度引擎 (`cron/`)](./cron.md)
* [守护进程与生命周期管理 (`daemon/`)](./daemon.md)
* [跨平台系统托盘与状态栏 (`tray/`)](./tray.md)
* [动态配置与数据库连接 (`config.json`)](./config.md)
* [离线与受限网络开发指南](./offline.md)
* [跨平台单文件打包与客户机交付](./build_and_deploy.md)
* [纯 Go 代码签名与防拦截指南](./code_signing.md)

## 演进记录

* [开发进度与演进记录](./progress.md)
