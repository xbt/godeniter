# 服务端 HTML 模板渲染与无侵入注释语法

Godeniter 支持 Go 原生 `html/template`，提供 `app.LoadHTMLFS(...)`、`app.LoadHTMLGlob(...)` 等开箱即用的加载辅助函数，并独创支持**无侵入 HTML 注释模板语法**（`<!--{{ ... }}-->`）。

## 为什么使用无侵入注释语法

* **静态原型双击可预览**：传统的 `{{ if .User }}...{{ end }}` 在浏览器直接打开 `.html` 原型时会被当成纯文本渲染，破坏样式与排版。
* **浏览器天然隐藏**：写成 `<!--{{ if .User }}-->...<!--{{ end }}-->` 时，静态预览会被浏览器识别为标准 HTML 注释，界面所见即所得。
* **100% 混用兼容**：标准 `{{ ... }}` 与 `<!--{{ ... }}-->` 可在同一模板文件中任意混用。框架在加载模板时做一次预处理转译，运行时仍走 Go 原生 AST，无额外性能损耗。
* **普通注释零误伤**：常规 HTML 注释（如 `<!-- 导航栏区域 -->`）原样保留。

## 代码示例

```go
package main

import (
    "embed"
    "io/fs"

    "github.com/xbt/godeniter"
)

//go:embed views/*
var viewsFS embed.FS

func main() {
    app := godeniter.Classic()

    // 加载嵌入式视图模板（自动兼容 <!--{{ ... }}--> 与 {{ ... }}）
    subViews, _ := fs.Sub(viewsFS, "views")
    app.LoadHTMLFS(subViews, "*.html")

    app.Get("/", func(c *godeniter.Context) {
        c.HTML(200, "index.html", godeniter.H{
            "Title": "欢迎使用 Godeniter",
            "User":  "Admin",
        })
    })

    app.Run(":8080")
}
```

## 模板文件示例 (`views/detail.html`)

```html
<div class="user-card">
    <!-- 普通 HTML 注释会原样保留 -->
    <!--{{ if .CurrentUser }}-->
        <a href="/admin/articles/edit/<!--{{ .Article.ID }}-->" class="edit-btn">编辑文章</a>
    <!--{{ end }}-->
</div>
```
