# 纯 Go 统一多存储驱动 (`godeniter/storage`)

`github.com/xbt/godeniter/storage` 定义了零外部 SDK 依赖的统一文件存储接口 `Driver`（`Put`、`Get`、`Delete`、`Exists`、`URL`），开箱支持本地磁盘、WebDAV 与手写 AWS SigV4 签名的 S3 兼容对象存储。

## 内置驱动

| 驱动 | 构造器 | 适用场景 |
| :--- | :--- | :--- |
| **Local** | `storage.NewLocal(rootDir, baseURL)` | 单机磁盘、本地上传目录 |
| **WebDAV** | `storage.NewWebDAV(cfg)` | 群晖 NAS、Nextcloud、坚果云 |
| **S3** | `storage.NewS3(cfg)` | AWS S3、Cloudflare R2、MinIO、阿里云 OSS |

## 快速使用

```go
driver := storage.NewLocal("./uploads", "/uploads")
if err := driver.Put("images/demo.png", fileReader, size); err != nil {
    return err
}
publicURL := driver.URL("images/demo.png")
```
