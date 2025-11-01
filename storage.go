package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

// Storage 对象存储接口
type Storage interface {
	// PutObject 上传对象
	// key: 对象键（路径）
	// reader: 数据流
	// size: 数据大小（字节），-1表示未知
	// contentType: 内容类型，如 "image/jpeg"，空字符串表示自动检测
	PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error

	// GetObject 获取对象
	// 返回的 io.ReadCloser 使用完后需要调用 Close()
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
	// prefix: 前缀过滤
	// marker: 分页标记（从上次返回的 NextMarker 继续）
	// maxKeys: 最多返回多少个对象，0表示使用默认值（通常1000）
	ListObjects(ctx context.Context, prefix, marker string, maxKeys int) (*ObjectList, error)

	// CopyObject 复制对象
	// srcKey: 源对象键
	// dstKey: 目标对象键
	CopyObject(ctx context.Context, srcKey, dstKey string) error

	// GetSignedURL 获取签名URL（用于临时访问）
	// key: 对象键
	// expires: 过期时间
	GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error)

	// GetPublicURL 获取公共访问URL（需要bucket设置为公共读）
	GetPublicURL(key string) string
}

// ObjectInfo 对象信息
type ObjectInfo struct {
	// Key 对象键
	Key string

	// Size 大小（字节）
	Size int64

	// ContentType 内容类型
	ContentType string

	// LastModified 最后修改时间
	LastModified time.Time

	// ETag 实体标签
	ETag string

	// StorageClass 存储类型
	StorageClass string

	// Metadata 自定义元数据
	Metadata map[string]string
}

// ObjectList 对象列表
type ObjectList struct {
	// Objects 对象列表
	Objects []*ObjectInfo

	// Prefixes 公共前缀列表（当使用分隔符时）
	Prefixes []string

	// IsTruncated 是否被截断（还有更多数据）
	IsTruncated bool

	// NextMarker 下次请求使用的marker
	NextMarker string
}

// Config 存储配置
type Config struct {
	// Driver 驱动类型：aliyun, tencent, aws, minio
	Driver string

	// Endpoint 服务端点（可选，通常可以自动生成）
	Endpoint string

	// AccessKeyID 访问密钥ID
	AccessKeyID string

	// AccessKeySecret 访问密钥Secret
	AccessKeySecret string

	// Region 区域
	Region string

	// Bucket 存储桶名称
	Bucket string

	// UseSSL 是否使用SSL（HTTPS）
	UseSSL bool

	// PathStyle 是否使用路径风格访问（默认false，使用虚拟主机风格）
	PathStyle bool

	// Timeout 超时时间
	Timeout time.Duration

	// Extra 额外配置（驱动特定的配置）
	Extra map[string]interface{}
}

// 错误定义
var (
	ErrObjectNotFound    = errors.New("object not found")
	ErrObjectExists      = errors.New("object already exists")
	ErrInvalidKey        = errors.New("invalid object key")
	ErrInvalidBucket     = errors.New("invalid bucket name")
	ErrDriverNotFound    = errors.New("storage driver not found")
	ErrPermissionDenied  = errors.New("permission denied")
	ErrInsufficientSpace = errors.New("insufficient storage space")
)

// DriverFactory 驱动工厂函数
type DriverFactory func(config Config) (Storage, error)

var drivers = make(map[string]DriverFactory)

// Register 注册存储驱动
func Register(name string, factory DriverFactory) {
	drivers[name] = factory
}

// New 创建存储客户端
func New(config Config) (Storage, error) {
	factory, ok := drivers[config.Driver]
	if !ok {
		return nil, ErrDriverNotFound
	}

	return factory(config)
}

// Drivers 返回已注册的驱动列表
func Drivers() []string {
	names := make([]string, 0, len(drivers))
	for name := range drivers {
		names = append(names, name)
	}
	return names
}
