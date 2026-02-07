// Package s3client 提供兼容S3协议的对象存储操作封装
// 支持 AWS S3, MinIO, 阿里云OSS, 腾讯云COS, 华为云OBS, 七牛云等
package s3client

import (
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// Config 客户端配置
type Config struct {
	AccessKeyID     string // Access Key ID
	SecretAccessKey string // Secret Access Key
	Endpoint        string // 服务端点 (如: https://s3.amazonaws.com, https://oss-cn-hangzhou.aliyuncs.com)
	Region          string // 区域 (如: us-east-1, cn-hangzhou)
	BucketName      string // 默认Bucket名称
	UsePathStyle    bool   // 是否使用路径风格 (MinIO等需要设为true)
	DisableSSL      bool   // 是否禁用SSL
}

// BucketInfo Bucket信息
type BucketInfo struct {
	Name         string    // Bucket名称
	CreationDate time.Time // 创建时间
}

// ObjectInfo 对象信息
type ObjectInfo struct {
	Key          string    // 对象Key
	Size         int64     // 大小(字节)
	ETag         string    // ETag
	LastModified time.Time // 最后修改时间
	StorageClass string    // 存储类型
	ContentType  string    // 内容类型
}

// ObjectVersionInfo 对象版本信息
type ObjectVersionInfo struct {
	Key          string    // 对象Key
	VersionID    string    // 版本ID
	IsLatest     bool      // 是否最新版本
	Size         int64     // 大小(字节)
	ETag         string    // ETag
	LastModified time.Time // 最后修改时间
	StorageClass string    // 存储类型
}

// UploadOptions 上传选项
type UploadOptions struct {
	ContentType        string            // 内容类型
	ContentDisposition string            // 内容处置
	ContentEncoding    string            // 内容编码
	CacheControl       string            // 缓存控制
	Metadata           map[string]string // 自定义元数据
	StorageClass       types.StorageClass // 存储类型
	ACL                types.ObjectCannedACL // 访问控制
	Expires            *time.Time        // 过期时间
	Tagging            string            // 标签 (格式: key1=value1&key2=value2)
}

// DownloadOptions 下载选项
type DownloadOptions struct {
	Range          string // 范围下载 (格式: bytes=0-1023)
	VersionID      string // 版本ID
	IfModifiedSince *time.Time // 条件下载
	IfMatch         string     // ETag匹配
}

// ListOptions 列表选项
type ListOptions struct {
	Prefix       string // 前缀过滤
	Delimiter    string // 分隔符 (用于模拟目录结构, 通常为"/")
	MaxKeys      int32  // 每次返回最大数量
	StartAfter   string // 从指定Key之后开始
	FetchOwner   bool   // 是否获取Owner信息
}

// CopyOptions 复制选项
type CopyOptions struct {
	ContentType        string                // 内容类型
	ContentDisposition string                // 内容处置
	Metadata           map[string]string     // 自定义元数据
	MetadataDirective  types.MetadataDirective // 元数据指令 (COPY或REPLACE)
	StorageClass       types.StorageClass    // 存储类型
	ACL                types.ObjectCannedACL // 访问控制
}

// MultipartUploadInfo 分片上传信息
type MultipartUploadInfo struct {
	UploadID     string    // 上传ID
	Key          string    // 对象Key
	Bucket       string    // Bucket名称
	Initiated    time.Time // 初始化时间
}

// PartInfo 分片信息
type PartInfo struct {
	PartNumber   int32     // 分片编号
	Size         int64     // 大小(字节)
	ETag         string    // ETag
	LastModified time.Time // 最后修改时间
}

// CompletedPart 已完成的分片
type CompletedPart struct {
	PartNumber int32  // 分片编号
	ETag       string // ETag
}

// PresignedRequest 预签名请求
type PresignedRequest struct {
	URL     string            // 预签名URL
	Method  string            // HTTP方法
	Headers map[string]string // 需要携带的Headers
}

// ListResult 列表结果
type ListResult struct {
	Objects        []ObjectInfo // 对象列表
	CommonPrefixes []string     // 公共前缀 (目录)
	IsTruncated    bool         // 是否截断
	NextMarker     string       // 下一页标记
}

// DeleteResult 删除结果
type DeleteResult struct {
	Deleted []DeletedObject // 删除成功的对象
	Errors  []DeleteError   // 删除失败的对象
}

// DeletedObject 删除成功的对象
type DeletedObject struct {
	Key       string // 对象Key
	VersionID string // 版本ID
}

// DeleteError 删除失败的对象
type DeleteError struct {
	Key       string // 对象Key
	VersionID string // 版本ID
	Code      string // 错误码
	Message   string // 错误信息
}
