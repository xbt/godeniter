# Godeniter

<p align="center">
  <b>极简 · 零外部依赖 · 依赖注入 · 经典 MVC · 单文件极速分发</b>
</p>

**Godeniter** 是一套专为快速开发与单文件交付设计的 Go 语言 Web 框架。灵感融合自 **CodeIgniter / Laravel** 的直观开发体验与 **Martini** 的轻量依赖注入哲学，核心全部基于 **Go 1.20+ 原生标准库**实现，**0 外部第三方依赖**。

## 核心特性

* **100% 纯 Go 标准库（0 依赖）**：无第三方供应链风险，天然适配离线内网开发与 `CGO_ENABLED=0` 跨平台交叉编译。
* **Martini 风格依赖注入 (`inject/`)**：Handler 签名自由声明所需服务，运行时自动解析注入。
* **高性能 Trie 树路由 (`router/`)**：支持 `:param` 动态参数、`*filepath` 通配符、多级分组与洋葱圈中间件。
* **轻量 ActiveRecord (`db/`)**：基于 `database/sql` 的链式查询、自动扫描、分页与事务，支持 SQLite 与 MySQL。
* **开箱即用全栈底座**：内置 Session、参数校验、无侵入 HTML 模板、S3/WebDAV/本地多存储、秒级 Cron 调度、守护进程与跨平台系统托盘。

## 快速开始

### 安装

```bash
go mod init my-app
go get github.com/xbt/godeniter
```

### 最小示例

```go
package main

import (
    "net/http"

    "github.com/xbt/godeniter"
)

func main() {
    app := godeniter.Classic()

    app.Get("/ping", func(c *godeniter.Context) {
        c.JSON(http.StatusOK, godeniter.H{"message": "pong"})
    })

    app.Get("/users/:id", func(c *godeniter.Context) {
        c.JSON(http.StatusOK, godeniter.H{
            "id":   c.Param("id"),
            "page": c.QueryInt("page", 1),
        })
    })

    // 内置启动 Banner 与优雅停机
    app.Run(":8080")
}
```

### 运行内置示例

```bash
# 模式一：前后端分离（RESTful API + SPA 单页 + 文件上传）
go run ./examples/01_api_spa/main.go

# 模式二：经典服务端渲染（MVC + HTML Template + Session 登录，默认 admin / 123456）
go run ./examples/02_mvc_template/main.go
```

## 模块全景与完整文档

README 仅保留核心轮廓，各模块的详细用法、代码示例与设计原理请查阅 [**完整文档目录 (`docs/`)**](./docs/README.md)：

| 分类 | 模块 | 一句话说明 | 完整手册 |
| :--- | :--- | :--- | :--- |
| **核心引擎** | `godeniter.go` / `context.go` | 引擎入口、洋葱圈上下文、优雅停机 | [架构设计](./docs/architecture.md) |
| **路由系统** | `router/` | Trie 前缀树、动态参数、分组与中间件 | [路由手册](./docs/routing.md) |
| **依赖注入** | `inject/` | 运行时反射 DI 容器，支持接口绑定与父子继承 | [依赖注入](./docs/dependency_injection.md) |
| **视图模板** | `LoadHTMLFS` / `LoadHTMLGlob` | 原生 `html/template` + 无侵入注释语法 `<!--{{ ... }}-->` | [模板渲染](./docs/templates.md) |
| **数据校验** | `binding/` | 纯标准库 Struct Tag 绑定与校验 | [参数校验](./docs/binding_validation.md) |
| **会话管理** | `session/` | HMAC-SHA256 防篡改 CookieStore 与 Flash 消息 | [会话管理](./docs/session.md) |
| **数据库** | `db/` | 链式 QueryBuilder、结构体扫描、分页与事务 | [数据库手册](./docs/database.md) |
| **多存储** | `storage/` | 0 SDK 统一文件接口（本地 / WebDAV / S3 / R2 / OSS） | [多存储驱动](./docs/storage.md) |
| **工具库** | `utils/upload`, `utils/str` | 安全文件上传、随机串、脱敏与 XSS 过滤 | [上传](./docs/upload.md) · [字符串](./docs/string_utils.md) |
| **计划任务** | `cron/` | 6 段秒级 / 5 段分级 Crontab，支持回调与热更新 | [计划任务](./docs/cron.md) |
| **统一引导** | `boot/` | 一键整合托盘、守护进程、端口预检与 Cron 启停 | [统一引导器](./docs/boot.md) |
| **守护进程** | `daemon/` | 类 Nginx 启停指令（`start` / `stop` / `restart` / `status`） | [守护进程](./docs/daemon.md) |
| **桌面托盘** | `tray/` | 0-CGO Windows / macOS 原生系统托盘客户端 | [桌面托盘](./docs/tray.md) |
| **配置与交付** | `cmd/` | CLI 脚手架、JSON 分层配置、离线开发、单文件打包与代码签名 | [配置](./docs/config.md) · [离线](./docs/offline.md) · [打包交付](./docs/build_and_deploy.md) · [代码签名](./docs/code_signing.md) |

## 官方脚手架与实战生态

* [**`godeniter-starter`**](https://github.com/xbt/godeniter-starter)：标准分层 SSR 脚手架与官方最佳实践模板（已开源，MIT）。
* **`godetype`**：兼容 Typecho 数据结构的极客博客系统与 CMS（迭代开发中，暂未开放）。
* **`godepic`**：基于 Godeniter + 内嵌前端的单文件本地/NAS 照片管理器（迭代开发中，暂未开放）。

## 开源许可证

Godeniter 基于 **[GNU General Public License v3.0 (GPL-3.0)](./LICENSE)** 协议开源。

Copyright (c) 2026 xbt. All rights reserved.

