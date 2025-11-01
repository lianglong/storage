# Storage 驱动开发指南

本文档介绍如何为 [github.com/lianglong/storage](https://github.com/lianglong/storage) 开发新的对象存储驱动。

## 目录

- [快速开始](#快速开始)
- [驱动接口](#驱动接口)
- [实现步骤](#实现步骤)
- [最佳实践](#最佳实践)
- [测试指南](#测试指南)
- [发布清单](#发布清单)

## 快速开始

### 1. 创建项目

```bash
# 创建驱动项目（以 example 服务商为例）
mkdir storage-example
cd storage-example
go mod init github.com/yourusername/storage-example

# 安装核心包
go get github.com/lianglong/storage
```

### 2. 项目结构

```
storage-example/
├── go.mod
├── go.sum
├── README.md
├── LICENSE
├── example.go          # 驱动实现
└── example_test.go     # 测试文件
```

## 驱动接口

驱动需要实现 `storage.Storage` 接口：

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

### 配置结构

驱动会接收到 `storage.Config` 配置：

```go
type Config struct {
    Driver          string                 // 驱动类型
    Endpoint        string                 // 服务端点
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

## 实现步骤

### 步骤 1: 定义驱动结构

```go
package storageexample

import (
    "context"
    "fmt"
    "io"
    "time"

    "github.com/lianglong/storage"
    // 导入服务商SDK
    "github.com/example/storage-sdk"
)

const (
    DriverName = "example"
)

// exampleStorage 实现 storage.Storage 接口
type exampleStorage struct {
    client *sdk.Client
    config storage.Config
}
```

### 步骤 2: 注册驱动

```go
func init() {
    storage.Register(DriverName, NewExampleStorage)
}

// NewExampleStorage 创建驱动实例
func NewExampleStorage(config storage.Config) (storage.Storage, error) {
    // 验证必需参数
    if config.AccessKeyID == "" {
        return nil, fmt.Errorf("example storage: access_key_id is required")
    }
    if config.AccessKeySecret == "" {
        return nil, fmt.Errorf("example storage: access_key_secret is required")
    }
    if config.Bucket == "" {
        return nil, fmt.Errorf("example storage: bucket is required")
    }

    // 创建 SDK 客户端
    client, err := sdk.NewClient(&sdk.Config{
        AccessKeyID:     config.AccessKeyID,
        AccessKeySecret: config.AccessKeySecret,
        Region:          config.Region,
        Bucket:          config.Bucket,
        UseSSL:          config.UseSSL,
    })
    if err != nil {
        return nil, fmt.Errorf("example storage: failed to create client: %w", err)
    }

    return &exampleStorage{
        client: client,
        config: config,
    }, nil
}
```

### 步骤 3: 实现基础操作

#### PutObject - 上传对象

```go
func (s *exampleStorage) PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
    if key == "" {
        return storage.ErrInvalidKey
    }

    // 构建选项
    opt := &sdk.PutOptions{}
    if contentType != "" {
        opt.ContentType = contentType
    }
    if size >= 0 {
        opt.ContentLength = size
    }

    // 上传对象
    err := s.client.PutObject(ctx, key, reader, opt)
    if err != nil {
        return fmt.Errorf("example storage: put object failed: %w", err)
    }

    return nil
}
```

#### GetObject - 获取对象

```go
func (s *exampleStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
    if key == "" {
        return nil, storage.ErrInvalidKey
    }

    reader, err := s.client.GetObject(ctx, key)
    if err != nil {
        // 检查是否为对象不存在错误
        if isNotFoundError(err) {
            return nil, storage.ErrObjectNotFound
        }
        return nil, fmt.Errorf("example storage: get object failed: %w", err)
    }

    return reader, nil
}

// isNotFoundError 判断是否为对象不存在错误
func isNotFoundError(err error) bool {
    if err == nil {
        return false
    }
    errMsg := err.Error()
    return strings.Contains(errMsg, "NoSuchKey") ||
        strings.Contains(errMsg, "404") ||
        strings.Contains(errMsg, "Not Found")
}
```

#### DeleteObject - 删除对象

```go
func (s *exampleStorage) DeleteObject(ctx context.Context, key string) error {
    if key == "" {
        return storage.ErrInvalidKey
    }

    err := s.client.DeleteObject(ctx, key)
    if err != nil {
        return fmt.Errorf("example storage: delete object failed: %w", err)
    }

    return nil
}
```

#### DeleteObjects - 批量删除

```go
func (s *exampleStorage) DeleteObjects(ctx context.Context, keys []string) error {
    if len(keys) == 0 {
        return nil
    }

    // 如果SDK支持批量删除
    err := s.client.DeleteMultipleObjects(ctx, keys)
    if err != nil {
        return fmt.Errorf("example storage: delete objects failed: %w", err)
    }

    return nil

    // 如果SDK不支持批量删除，需要循环删除
    /*
    for _, key := range keys {
        if err := s.DeleteObject(ctx, key); err != nil {
            return err
        }
    }
    return nil
    */
}
```

### 步骤 4: 实现高级功能

#### ObjectExists - 检查对象是否存在

```go
func (s *exampleStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
    if key == "" {
        return false, storage.ErrInvalidKey
    }

    // 使用HEAD请求检查对象是否存在
    exists, err := s.client.HeadObject(ctx, key)
    if err != nil {
        if isNotFoundError(err) {
            return false, nil
        }
        return false, fmt.Errorf("example storage: check object exists failed: %w", err)
    }

    return exists, nil
}
```

#### GetObjectInfo - 获取对象信息

```go
func (s *exampleStorage) GetObjectInfo(ctx context.Context, key string) (*storage.ObjectInfo, error) {
    if key == "" {
        return nil, storage.ErrInvalidKey
    }

    meta, err := s.client.GetObjectMeta(ctx, key)
    if err != nil {
        if isNotFoundError(err) {
            return nil, storage.ErrObjectNotFound
        }
        return nil, fmt.Errorf("example storage: get object info failed: %w", err)
    }

    info := &storage.ObjectInfo{
        Key:          key,
        Size:         meta.ContentLength,
        ContentType:  meta.ContentType,
        LastModified: meta.LastModified,
        ETag:         strings.Trim(meta.ETag, "\""),
        StorageClass: meta.StorageClass,
        Metadata:     meta.UserMetadata,
    }

    return info, nil
}
```

#### ListObjects - 列出对象

```go
func (s *exampleStorage) ListObjects(ctx context.Context, prefix, marker string, maxKeys int) (*storage.ObjectList, error) {
    opt := &sdk.ListOptions{
        Prefix: prefix,
        Marker: marker,
    }
    if maxKeys > 0 {
        opt.MaxKeys = maxKeys
    }

    result, err := s.client.ListObjects(ctx, opt)
    if err != nil {
        return nil, fmt.Errorf("example storage: list objects failed: %w", err)
    }

    list := &storage.ObjectList{
        Objects:     make([]*storage.ObjectInfo, 0, len(result.Objects)),
        Prefixes:    result.CommonPrefixes,
        IsTruncated: result.IsTruncated,
        NextMarker:  result.NextMarker,
    }

    for _, obj := range result.Objects {
        info := &storage.ObjectInfo{
            Key:          obj.Key,
            Size:         obj.Size,
            LastModified: obj.LastModified,
            ETag:         strings.Trim(obj.ETag, "\""),
            StorageClass: obj.StorageClass,
        }
        list.Objects = append(list.Objects, info)
    }

    return list, nil
}
```

#### CopyObject - 复制对象

```go
func (s *exampleStorage) CopyObject(ctx context.Context, srcKey, dstKey string) error {
    if srcKey == "" || dstKey == "" {
        return storage.ErrInvalidKey
    }

    err := s.client.CopyObject(ctx, srcKey, dstKey)
    if err != nil {
        if isNotFoundError(err) {
            return storage.ErrObjectNotFound
        }
        return fmt.Errorf("example storage: copy object failed: %w", err)
    }

    return nil
}
```

#### GetSignedURL - 获取签名URL

```go
func (s *exampleStorage) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
    if key == "" {
        return "", storage.ErrInvalidKey
    }

    signedURL, err := s.client.GeneratePresignedURL(ctx, key, expires)
    if err != nil {
        return "", fmt.Errorf("example storage: generate signed url failed: %w", err)
    }

    return signedURL, nil
}
```

#### GetPublicURL - 获取公共URL

```go
func (s *exampleStorage) GetPublicURL(key string) string {
    protocol := "http"
    if s.config.UseSSL {
        protocol = "https"
    }

    endpoint := s.config.Endpoint
    if endpoint == "" {
        endpoint = fmt.Sprintf("storage.%s.example.com", s.config.Region)
    }

    // 虚拟主机风格
    if !s.config.PathStyle {
        return fmt.Sprintf("%s://%s.%s/%s", protocol, s.config.Bucket, endpoint, key)
    }

    // 路径风格
    return fmt.Sprintf("%s://%s/%s/%s", protocol, endpoint, s.config.Bucket, key)
}
```

## 最佳实践

### 1. 错误处理

统一错误类型，提供详细的错误信息：

```go
// 返回标准错误
if key == "" {
    return storage.ErrInvalidKey
}

// 检测特定错误
if isNotFoundError(err) {
    return storage.ErrObjectNotFound
}

// 包装底层错误
if err != nil {
    return fmt.Errorf("example storage: operation failed: %w", err)
}
```

### 2. Context 支持

所有方法都应该支持 context：

```go
func (s *exampleStorage) PutObject(ctx context.Context, ...) error {
    // 检查 context 是否已取消
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }

    // 使用 context 调用 SDK
    err := s.client.PutObjectWithContext(ctx, ...)
    return err
}
```

### 3. 资源管理

返回的 `io.ReadCloser` 必须在不使用时关闭：

```go
func (s *exampleStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
    reader, err := s.client.GetObject(ctx, key)
    if err != nil {
        return nil, err
    }

    // 返回reader，调用者负责关闭
    return reader, nil
}
```

### 4. 参数验证

在调用SDK前验证参数：

```go
func (s *exampleStorage) PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
    // 验证key
    if key == "" {
        return storage.ErrInvalidKey
    }

    // 验证reader
    if reader == nil {
        return fmt.Errorf("example storage: reader is nil")
    }

    // 调用SDK
    ...
}
```

### 5. 配置处理

- 验证必需参数
- 设置合理的默认值
- 支持通过 `Extra` 传递驱动特定配置

```go
// 验证必需参数
if config.Bucket == "" {
    return nil, fmt.Errorf("example storage: bucket is required")
}

// 设置默认值
endpoint := config.Endpoint
if endpoint == "" {
    endpoint = fmt.Sprintf("storage.%s.example.com", config.Region)
}

// 读取 Extra 配置
var enableCRC bool
if config.Extra != nil {
    if val, ok := config.Extra["enable_crc"].(bool); ok {
        enableCRC = val
    }
}
```

## 测试指南

### 单元测试

```go
package storageexample

import (
    "bytes"
    "context"
    "strings"
    "testing"

    "github.com/lianglong/storage"
)

func TestNewExampleStorage(t *testing.T) {
    tests := []struct {
        name    string
        config  storage.Config
        wantErr bool
    }{
        {
            name: "valid config",
            config: storage.Config{
                Driver:          "example",
                AccessKeyID:     "test-key",
                AccessKeySecret: "test-secret",
                Bucket:          "test-bucket",
                Region:          "us-west-1",
            },
            wantErr: false,
        },
        {
            name: "missing bucket",
            config: storage.Config{
                Driver:          "example",
                AccessKeyID:     "test-key",
                AccessKeySecret: "test-secret",
            },
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := NewExampleStorage(tt.config)
            if (err != nil) != tt.wantErr {
                t.Errorf("NewExampleStorage() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}

func TestPutObject(t *testing.T) {
    config := storage.Config{
        Driver:          "example",
        AccessKeyID:     "test-key",
        AccessKeySecret: "test-secret",
        Bucket:          "test-bucket",
        Region:          "us-west-1",
    }

    client, err := NewExampleStorage(config)
    if err != nil {
        t.Fatalf("NewExampleStorage() failed: %v", err)
    }

    ctx := context.Background()
    content := []byte("test content")
    reader := bytes.NewReader(content)

    err = client.PutObject(ctx, "test.txt", reader, int64(len(content)), "text/plain")
    if err != nil {
        t.Errorf("PutObject() failed: %v", err)
    }
}
```

### 集成测试

```go
func TestIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    accessKeyID := os.Getenv("EXAMPLE_ACCESS_KEY_ID")
    accessKeySecret := os.Getenv("EXAMPLE_ACCESS_KEY_SECRET")
    bucket := os.Getenv("EXAMPLE_BUCKET")

    if accessKeyID == "" || accessKeySecret == "" || bucket == "" {
        t.Skip("skipping integration test: credentials not set")
    }

    config := storage.Config{
        Driver:          "example",
        AccessKeyID:     accessKeyID,
        AccessKeySecret: accessKeySecret,
        Bucket:          bucket,
        Region:          "us-west-1",
        UseSSL:          true,
    }

    client, err := NewExampleStorage(config)
    if err != nil {
        t.Fatalf("NewExampleStorage() failed: %v", err)
    }

    ctx := context.Background()
    testKey := "test/integration-test.txt"
    testContent := []byte("integration test content")

    // 测试上传
    err = client.PutObject(ctx, testKey, bytes.NewReader(testContent), int64(len(testContent)), "text/plain")
    if err != nil {
        t.Fatalf("PutObject() failed: %v", err)
    }

    // 测试下载
    reader, err := client.GetObject(ctx, testKey)
    if err != nil {
        t.Fatalf("GetObject() failed: %v", err)
    }
    defer reader.Close()

    // 测试删除
    err = client.DeleteObject(ctx, testKey)
    if err != nil {
        t.Fatalf("DeleteObject() failed: %v", err)
    }
}
```

## 发布清单

### 1. 完善的 README.md

包含安装、配置、使用示例、常见问题等。

### 2. LICENSE 文件

推荐使用 MIT License。

### 3. 示例代码

提供完整的使用示例。

### 4. 版本标签

使用语义化版本：

```bash
git tag v1.0.0
git push origin v1.0.0
```

### 5. 正确的 go.mod

```go
module github.com/yourusername/storage-example

go 1.21

require github.com/lianglong/storage v1.0.0
```

## 参考实现

- [storage-aliyun](https://github.com/lianglong/storage-aliyun) - 阿里云OSS驱动
- [storage-tencent](https://github.com/lianglong/storage-tencent) - 腾讯云COS驱动

## 常见问题

### Q: GetObject 返回的 ReadCloser 谁负责关闭？

A: 调用者负责关闭。驱动只负责创建并返回 ReadCloser。

### Q: size 参数为 -1 时如何处理？

A: 表示未知大小，某些SDK需要特殊处理（如分块上传）。

### Q: 如何处理服务商特定的配置？

A: 通过 `config.Extra` 传递：

```go
if config.Extra != nil {
    if val, ok := config.Extra["custom_field"].(string); ok {
        // 使用自定义配置
    }
}
```

### Q: 是否需要实现所有接口方法？

A: 是的。所有 10 个方法都必须实现。

## 获取帮助

- 提交 Issue: https://github.com/lianglong/storage/issues
- 参考文档: https://pkg.go.dev/github.com/lianglong/storage

## 贡献

欢迎贡献您的驱动！完成后可以提交 PR 将驱动添加到主项目的驱动列表中。
