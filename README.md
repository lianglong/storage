# Storage - 统一对象存储接口

[![Go Report Card](https://goreportcard.com/badge/github.com/lianglong/storage)](https://goreportcard.com/report/github.com/lianglong/storage)
[![GoDoc](https://godoc.org/github.com/lianglong/storage?status.svg)](https://godoc.org/github.com/lianglong/storage)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

一个统一的 Go 语言对象存储接口，支持多种云存储服务商的驱动。设计简洁、易于扩展、开箱即用。

## 特性

- 🚀 **简洁的 API 设计** - 统一的接口，支持多种对象存储服务
- 🔌 **插件化架构** - 驱动独立，按需引入
- ⚡ **功能完整** - 支持上传、下载、删除、列表、复制、签名URL等
- 🛡️ **类型安全** - 完整的类型定义和错误处理
- 📦 **零依赖** - 核心包不依赖任何第三方库
- 🔧 **易于扩展** - 简单的驱动开发接口

## 支持的服务商

| 服务商 | 驱动包 | 状态 |
|--------|--------|------|
| 阿里云OSS | [github.com/lianglong/storage-aliyun](https://github.com/lianglong/storage-aliyun) | ✅ 已支持 |
| 腾讯云COS | [github.com/lianglong/storage-tencent](https://github.com/lianglong/storage-tencent) | ✅ 已支持 |
| AWS S3 | [github.com/lianglong/storage-aws](https://github.com/lianglong/storage-aws) | 🚧 开发中 |
| MinIO | [github.com/lianglong/storage-minio](https://github.com/lianglong/storage-minio) | 🚧 开发中 |

## 安装

```bash
# 安装核心包
go get github.com/lianglong/storage

# 安装驱动（选择你需要的）
go get github.com/lianglong/storage-aliyun   # 阿里云OSS
go get github.com/lianglong/storage-tencent  # 腾讯云COS
```

## 快速开始

### 1. 使用阿里云OSS

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/lianglong/storage"
    _ "github.com/lianglong/storage-aliyun"
)

func main() {
    // 创建配置
    config := storage.Config{
        Driver:          "aliyun",
        AccessKeyID:     "your-access-key-id",
        AccessKeySecret: "your-access-key-secret",
        Region:          "cn-hangzhou",
        Bucket:          "my-bucket",
        UseSSL:          true,
    }

    // 创建客户端
    client, err := storage.New(config)
    if err != nil {
        panic(err)
    }

    ctx := context.Background()

    // 上传文件
    file, _ := os.Open("photo.jpg")
    defer file.Close()

    err = client.PutObject(ctx, "photos/2025/photo.jpg", file, -1, "image/jpeg")
    if err != nil {
        fmt.Printf("上传失败: %v\n", err)
        return
    }

    fmt.Println("上传成功")
}
```

### 2. 使用腾讯云COS

```go
package main

import (
    "context"
    "fmt"

    "github.com/lianglong/storage"
    _ "github.com/lianglong/storage-tencent"
)

func main() {
    config := storage.Config{
        Driver:          "tencent",
        AccessKeyID:     "your-secret-id",
        AccessKeySecret: "your-secret-key",
        Region:          "ap-guangzhou",
        Bucket:          "my-bucket",
        UseSSL:          true,
    }

    client, _ := storage.New(config)
    ctx := context.Background()

    // 下载文件
    reader, err := client.GetObject(ctx, "photos/2025/photo.jpg")
    if err != nil {
        fmt.Printf("下载失败: %v\n", err)
        return
    }
    defer reader.Close()

    // 保存到本地
    outFile, _ := os.Create("downloaded.jpg")
    defer outFile.Close()
    io.Copy(outFile, reader)

    fmt.Println("下载成功")
}
```

## 核心接口

### Storage 接口

```go
type Storage interface {
    // PutObject 上传对象
    PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error

    // GetObject 获取对象
    GetObject(ctx context.Context, key string) (io.ReadCloser, error)

    // DeleteObject 删除对象
    DeleteObject(ctx context.Context, key string) error

    // DeleteObjects 批量删除对象
    DeleteObjects(ctx context.Context, keys []string) error

    // ObjectExists 检查对象是否存在
    ObjectExists(ctx context.Context, key string) (bool, error)

    // GetObjectInfo 获取对象信息
    GetObjectInfo(ctx context.Context, key string) (*ObjectInfo, error)

    // ListObjects 列出对象
    ListObjects(ctx context.Context, prefix, marker string, maxKeys int) (*ObjectList, error)

    // CopyObject 复制对象
    CopyObject(ctx context.Context, srcKey, dstKey string) error

    // GetSignedURL 获取签名URL
    GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error)

    // GetPublicURL 获取公共访问URL
    GetPublicURL(key string) string
}
```

### 配置选项

```go
type Config struct {
    Driver          string                 // 驱动类型
    Endpoint        string                 // 服务端点（可选）
    AccessKeyID     string                 // 访问密钥ID
    AccessKeySecret string                 // 访问密钥Secret
    Region          string                 // 区域
    Bucket          string                 // 存储桶名称
    UseSSL          bool                   // 是否使用SSL
    PathStyle       bool                   // 是否使用路径风格
    Timeout         time.Duration          // 超时时间
    Extra           map[string]interface{} // 额外配置
}
```

## 使用示例

### 上传文件

```go
// 从文件上传
file, _ := os.Open("document.pdf")
defer file.Close()

err := client.PutObject(ctx, "docs/document.pdf", file, -1, "application/pdf")

// 从字节流上传
data := []byte("Hello, World!")
err = client.PutObject(ctx, "text/hello.txt", bytes.NewReader(data), int64(len(data)), "text/plain")

// 从字符串上传
content := "Hello, Storage!"
err = client.PutObject(ctx, "text/greeting.txt", strings.NewReader(content), int64(len(content)), "text/plain")
```

### 下载文件

```go
// 下载到文件
reader, err := client.GetObject(ctx, "docs/document.pdf")
if err != nil {
    log.Fatal(err)
}
defer reader.Close()

outFile, _ := os.Create("downloaded.pdf")
defer outFile.Close()
io.Copy(outFile, reader)

// 下载到内存
reader, _ := client.GetObject(ctx, "text/hello.txt")
defer reader.Close()
data, _ := io.ReadAll(reader)
fmt.Println(string(data))
```

### 删除对象

```go
// 删除单个对象
err := client.DeleteObject(ctx, "docs/old-document.pdf")

// 批量删除
keys := []string{
    "temp/file1.txt",
    "temp/file2.txt",
    "temp/file3.txt",
}
err = client.DeleteObjects(ctx, keys)
```

### 检查对象是否存在

```go
exists, err := client.ObjectExists(ctx, "photos/2025/photo.jpg")
if err != nil {
    log.Fatal(err)
}

if exists {
    fmt.Println("对象存在")
} else {
    fmt.Println("对象不存在")
}
```

### 获取对象信息

```go
info, err := client.GetObjectInfo(ctx, "photos/2025/photo.jpg")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("大小: %d 字节\n", info.Size)
fmt.Printf("类型: %s\n", info.ContentType)
fmt.Printf("修改时间: %s\n", info.LastModified)
fmt.Printf("ETag: %s\n", info.ETag)
```

### 列出对象

```go
// 列出所有对象
list, err := client.ListObjects(ctx, "", "", 0)
if err != nil {
    log.Fatal(err)
}

for _, obj := range list.Objects {
    fmt.Printf("%s - %d bytes\n", obj.Key, obj.Size)
}

// 按前缀过滤
list, err = client.ListObjects(ctx, "photos/2025/", "", 100)

// 分页列出
marker := ""
for {
    list, err := client.ListObjects(ctx, "docs/", marker, 1000)
    if err != nil {
        log.Fatal(err)
    }

    for _, obj := range list.Objects {
        fmt.Println(obj.Key)
    }

    if !list.IsTruncated {
        break
    }
    marker = list.NextMarker
}
```

### 复制对象

```go
// 复制对象到新位置
err := client.CopyObject(ctx, "photos/2025/photo.jpg", "photos/backup/photo.jpg")
if err != nil {
    log.Fatal(err)
}

fmt.Println("复制成功")
```

### 生成签名URL

```go
// 生成1小时有效的签名URL
signedURL, err := client.GetSignedURL(ctx, "private/document.pdf", time.Hour)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("临时访问URL: %s\n", signedURL)

// 可以将此URL分享给他人临时下载
```

### 获取公共URL

```go
// 获取公共访问URL（需要bucket设置为公共读）
publicURL := client.GetPublicURL("images/logo.png")
fmt.Printf("公共URL: %s\n", publicURL)
```

## 高级用法

### Context 超时控制

```go
// 设置30秒超时
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

err := client.PutObject(ctx, "large-file.zip", file, -1, "application/zip")
if err == context.DeadlineExceeded {
    fmt.Println("上传超时")
}
```

### 并发上传多个文件

```go
files := []string{"file1.txt", "file2.txt", "file3.txt"}
var wg sync.WaitGroup

for _, filename := range files {
    wg.Add(1)
    go func(name string) {
        defer wg.Done()

        file, err := os.Open(name)
        if err != nil {
            log.Printf("打开文件失败: %v", err)
            return
        }
        defer file.Close()

        err = client.PutObject(ctx, "uploads/"+name, file, -1, "")
        if err != nil {
            log.Printf("上传失败: %v", err)
            return
        }

        log.Printf("%s 上传成功", name)
    }(filename)
}

wg.Wait()
```

### 错误处理

```go
_, err := client.GetObject(ctx, "non-existent.txt")
if err != nil {
    switch {
    case errors.Is(err, storage.ErrObjectNotFound):
        fmt.Println("对象不存在")
    case errors.Is(err, storage.ErrPermissionDenied):
        fmt.Println("权限不足")
    case errors.Is(err, context.DeadlineExceeded):
        fmt.Println("操作超时")
    default:
        fmt.Printf("未知错误: %v\n", err)
    }
}
```

## 开发驱动

想要为其他对象存储服务开发驱动？请参阅 [驱动开发指南](DRIVER_DEVELOPMENT.md)。

## 设计理念

本项目的设计灵感来自于以下原则：

1. **接口隔离** - 核心包只定义接口，驱动独立实现
2. **依赖反转** - 业务代码依赖接口，不依赖具体实现
3. **开闭原则** - 对扩展开放，对修改关闭
4. **单一职责** - 每个驱动只负责对接一个服务商

类似的设计可以参考：
- [github.com/lianglong/logger](https://github.com/lianglong/logger) - 统一日志接口
- [github.com/lianglong/cache](https://github.com/lianglong/cache) - 统一缓存接口
- [github.com/lianglong/sms](https://github.com/lianglong/sms) - 统一短信接口

## 常见问题

### Q: 为什么要将驱动独立出来？

A: 这样可以让用户按需引入，减小依赖体积。核心包保持零依赖，只有在使用特定服务商时才需要引入对应的驱动包。

### Q: 如何切换不同的存储服务？

A: 只需要修改配置中的 `Driver` 字段，并确保已导入对应的驱动包即可。

### Q: 支持同时使用多个存储服务吗？

A: 支持。你可以创建多个 `Storage` 客户端实例，每个使用不同的配置。

```go
ossClient, _ := storage.New(ossConfig)
cosClient, _ := storage.New(cosConfig)
```

### Q: 上传时size参数可以传-1吗？

A: 可以。传入-1表示未知大小，驱动会自动处理。但如果知道大小，建议传入准确值以提高性能。

### Q: 如何处理大文件上传？

A: 建议：
1. 使用分片上传（部分驱动支持）
2. 设置合理的超时时间
3. 实现断点续传
4. 显示上传进度

### Q: GetObject 返回的 ReadCloser 需要关闭吗？

A: 是的！必须调用 Close() 关闭，否则会造成资源泄漏。

```go
reader, _ := client.GetObject(ctx, key)
defer reader.Close() // 重要！
```

## 性能建议

1. **复用客户端** - Storage 客户端是线程安全的，应该复用而不是每次创建新的
2. **并发控制** - 上传/下载时控制并发数，避免资源耗尽
3. **使用Context** - 为每个操作设置合理的超时时间
4. **批量操作** - 优先使用批量接口（如 DeleteObjects）
5. **CDN加速** - 对于高频访问的对象，考虑使用CDN

## 贡献

欢迎提交 Issue 和 Pull Request！

在提交 PR 前，请确保：
- 代码通过 `go fmt` 格式化
- 通过 `go vet` 检查
- 添加了必要的测试
- 更新了相关文档

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 相关项目

- [github.com/lianglong/storage-aliyun](https://github.com/lianglong/storage-aliyun) - 阿里云OSS驱动
- [github.com/lianglong/storage-tencent](https://github.com/lianglong/storage-tencent) - 腾讯云COS驱动
- [github.com/lianglong/logger](https://github.com/lianglong/logger) - 统一日志接口
- [github.com/lianglong/cache](https://github.com/lianglong/cache) - 统一缓存接口
- [github.com/lianglong/sms](https://github.com/lianglong/sms) - 统一短信接口
