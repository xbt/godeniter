# 纯 Go 计划任务调度引擎 (`godeniter/cron`)

`github.com/xbt/godeniter/cron` 基于 100% 纯 Go 标准库实现，已内置在 `godeniter.Engine.Cron` 中，支持 6 段秒级、5 段经典分钟级与语义宏表达式，内置 Panic 隔离与优雅排空。

## 支持语法

- 6 段秒级：`*/15 * * * * *`（每 15 秒执行）
- 5 段经典：`0 3 * * *`（每天 03:00 执行，自动补齐秒位为 0）
- 语义宏：`@hourly`、`@daily`、`@weekly`、`@every 30s`

## 快速使用

```go
app := godeniter.Classic()

// 1. Crontab 表达式调度
_, _ = app.Schedule("heartbeat", "系统心跳巡检", "*/15 * * * * *", func() error {
    return nil
})

// 2. 固定间隔调度
_, _ = app.Every("auto_scan", "后台增量扫描", 10*time.Minute, func() error {
    return nil
})

// 3. 查询快照与手动触发
jobs := app.Cron.Jobs()
_ = app.Cron.Trigger("heartbeat")
```
