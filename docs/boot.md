# 统一应用引导器 (`godeniter/boot`)

`github.com/xbt/godeniter/boot` 将桌面系统托盘（`tray`）、后台守护进程（`daemon`）、端口原子预检、macOS `.app` 工作目录修正、内置 Cron 启停与优雅停机整合为单一入口，避免业务项目重复编写启动胶水代码。

## 快速使用

```go
func main() {
    boot.Prepare() // 锁定主线程、修正 macOS .app 工作目录、附着 Windows 终端

    app := godeniter.Classic()
    // ... 注册路由、中间件与 Cron 任务 ...

    _ = boot.Run(app, boot.Options{
        Addr:            ":8080",
        Title:           "MyApp",
        Version:         "v1.0.0",
        IconBytes:       appIcoBytes,
        AutoOpenBrowser: true,
        Daemon: daemon.Config{
            PIDFile: "./app.pid",
            LogFile: "./app.log",
        },
        OnShutdown: func(ctx context.Context) {
            // 关闭数据库连接等资源
        },
    })
}
```

## 运行模式判定规则 (`ResolveMode`)

- `tray`：强制进入系统托盘 / macOS 状态栏模式。
- `console` / `run`：前台控制台调试模式。
- `start` / `stop` / `restart` / `status`：交由 `daemon.Run` 管理后台守护进程。
- 无参数直接运行：在 Windows / macOS（或文件名含 `tray`）默认进入托盘模式；在 Linux 默认进入控制台/守护模式。
