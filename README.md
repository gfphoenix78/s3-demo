# S3 兼容对象存储 Go SDK

一个功能完整的 S3 兼容对象存储操作库，支持 AWS S3、MinIO、阿里云 OSS、腾讯云 COS、华为云 OBS、七牛云 Kodo 等。

## 特性

- 完整的 Bucket 操作（创建、删除、列表、ACL、CORS、生命周期等）
- 完整的 Object 操作（上传、下载、复制、删除、列表等）
- 分片上传支持（适用于大文件）
- 预签名 URL 生成
- 丰富的工具函数
- 错误处理和类型检查

## 安装

```bash
go get s3-demo/s3client
```

## 快速开始

### 创建客户端

```go
package main

import (
    "context"
    "s3-demo/s3client"
)

func main() {
    // AWS S3
    cfg := &s3client.Config{
        AccessKeyID:     "YOUR_ACCESS_KEY",
        SecretAccessKey: "YOUR_SECRET_KEY",
        Region:          "us-east-1",
    }

    client, err := s3client.New(cfg)
    if err != nil {
        panic(err)
    }

    ctx := context.Background()

    // 上传文件
    err = client.PutObjectFromString(ctx, "my-bucket", "hello.txt", "Hello World!", nil)

    // 下载文件
    content, _, err := client.GetObjectToString(ctx, "my-bucket", "hello.txt", nil)
}
```

## 各云服务商配置

### AWS S3

```go
cfg := &s3client.Config{
    AccessKeyID:     "YOUR_AWS_ACCESS_KEY",
    SecretAccessKey: "YOUR_AWS_SECRET_KEY",
    Region:          "us-east-1",
}
```

### MinIO

```go
cfg := &s3client.Config{
    AccessKeyID:     "YOUR_MINIO_ACCESS_KEY",
    SecretAccessKey: "YOUR_MINIO_SECRET_KEY",
    Endpoint:        "http://localhost:9000",
    Region:          "us-east-1",
    UsePathStyle:    true,  // MinIO 必须设为 true
}
```

### 阿里云 OSS

```go
cfg := &s3client.Config{
    AccessKeyID:     "YOUR_ALIYUN_ACCESS_KEY",
    SecretAccessKey: "YOUR_ALIYUN_SECRET_KEY",
    Endpoint:        "https://oss-cn-hangzhou.aliyuncs.com",
    Region:          "cn-hangzhou",
}
```

### 腾讯云 COS

```go
cfg := &s3client.Config{
    AccessKeyID:     "YOUR_TENCENT_SECRET_ID",
    SecretAccessKey: "YOUR_TENCENT_SECRET_KEY",
    Endpoint:        "https://cos.ap-guangzhou.myqcloud.com",
    Region:          "ap-guangzhou",
}
```

### 华为云 OBS

```go
cfg := &s3client.Config{
    AccessKeyID:     "YOUR_HUAWEI_ACCESS_KEY",
    SecretAccessKey: "YOUR_HUAWEI_SECRET_KEY",
    Endpoint:        "https://obs.cn-north-4.myhuaweicloud.com",
    Region:          "cn-north-4",
}
```

### 七牛云 Kodo

```go
cfg := &s3client.Config{
    AccessKeyID:     "YOUR_QINIU_ACCESS_KEY",
    SecretAccessKey: "YOUR_QINIU_SECRET_KEY",
    Endpoint:        "https://s3-cn-east-1.qiniucs.com",
    Region:          "cn-east-1",
}
```

## API 参考

### Bucket 操作

| 方法 | 说明 |
|------|------|
| `CreateBucket(ctx, bucket)` | 创建 Bucket |
| `DeleteBucket(ctx, bucket)` | 删除 Bucket |
| `BucketExists(ctx, bucket)` | 检查 Bucket 是否存在 |
| `ListBuckets(ctx)` | 列出所有 Bucket |
| `GetBucketLocation(ctx, bucket)` | 获取 Bucket 区域 |
| `EnableVersioning(ctx, bucket)` | 启用版本控制 |
| `SetBucketACL(ctx, bucket, acl)` | 设置 Bucket ACL |
| `SetBucketCORS(ctx, bucket, rules)` | 设置 CORS 规则 |
| `SetBucketLifecycle(ctx, bucket, rules)` | 设置生命周期规则 |
| `SetBucketPolicy(ctx, bucket, policy)` | 设置 Bucket 策略 |
| `SetBucketTags(ctx, bucket, tags)` | 设置 Bucket 标签 |

### Object 上传

| 方法 | 说明 |
|------|------|
| `PutObject(ctx, bucket, key, reader, opts)` | 从 Reader 上传 |
| `PutObjectFromBytes(ctx, bucket, key, data, opts)` | 从字节数组上传 |
| `PutObjectFromString(ctx, bucket, key, content, opts)` | 从字符串上传 |
| `PutObjectFromFile(ctx, bucket, key, filePath, opts)` | 从文件上传 |
| `UploadLargeObject(ctx, bucket, key, reader, opts)` | 大文件上传（自动分片） |
| `UploadLargeFile(ctx, bucket, key, filePath, opts)` | 大文件上传（从文件） |

### Object 下载

| 方法 | 说明 |
|------|------|
| `GetObject(ctx, bucket, key, opts)` | 下载（返回 ReadCloser） |
| `GetObjectToBytes(ctx, bucket, key, opts)` | 下载到字节数组 |
| `GetObjectToString(ctx, bucket, key, opts)` | 下载到字符串 |
| `GetObjectToFile(ctx, bucket, key, filePath, opts)` | 下载到文件 |
| `DownloadLargeObject(ctx, bucket, key)` | 大文件下载（返回字节数组） |
| `DownloadLargeFile(ctx, bucket, key, filePath)` | 大文件下载到文件 |

### Object 其他操作

| 方法 | 说明 |
|------|------|
| `HeadObject(ctx, bucket, key)` | 获取元数据 |
| `ObjectExists(ctx, bucket, key)` | 检查对象是否存在 |
| `CopyObject(ctx, srcBucket, srcKey, dstBucket, dstKey, opts)` | 复制对象 |
| `MoveObject(ctx, srcBucket, srcKey, dstBucket, dstKey, opts)` | 移动对象 |
| `DeleteObject(ctx, bucket, key)` | 删除对象 |
| `DeleteObjects(ctx, bucket, keys)` | 批量删除 |
| `ListObjects(ctx, bucket, opts)` | 列出对象 |
| `ListAllObjects(ctx, bucket, opts)` | 列出所有对象（自动分页） |
| `SetObjectTags(ctx, bucket, key, tags)` | 设置标签 |
| `SetObjectACL(ctx, bucket, key, acl)` | 设置 ACL |

### 分片上传

```go
// 方法1: 使用 MultipartUploader（推荐）
uploader, _ := client.NewMultipartUploader(ctx, bucket, key, opts)
uploader.UploadPart(ctx, data1)
uploader.UploadPart(ctx, data2)
uploader.Complete(ctx)

// 方法2: 手动控制
uploadID, _ := client.CreateMultipartUpload(ctx, bucket, key, opts)
part1, _ := client.UploadPart(ctx, bucket, key, uploadID, 1, reader1)
part2, _ := client.UploadPart(ctx, bucket, key, uploadID, 2, reader2)
client.CompleteMultipartUpload(ctx, bucket, key, uploadID, []CompletedPart{*part1, *part2})
```

### 预签名 URL

```go
// 生成下载 URL（1小时有效）
req, _ := client.PresignGetObject(ctx, bucket, key, time.Hour)
fmt.Println(req.URL)

// 生成上传 URL
req, _ := client.PresignPutObject(ctx, bucket, key, 15*time.Minute)

// 简化方法
downloadURL, _ := client.GetDownloadURL(ctx, bucket, key)
uploadURL, _ := client.GetUploadURL(ctx, bucket, key)
```

## 上传选项

```go
opts := &s3client.UploadOptions{
    ContentType:        "text/plain",
    ContentDisposition: "attachment; filename=\"file.txt\"",
    CacheControl:       "max-age=3600",
    Metadata:           map[string]string{"Author": "test"},
    StorageClass:       types.StorageClassStandard,
    ACL:                types.ObjectCannedACLPrivate,
    Tagging:            "key1=value1&key2=value2",
}
```

## 错误处理

```go
err := client.DeleteBucket(ctx, bucket)
if s3client.IsNotFoundError(err) {
    // Bucket 不存在
} else if s3client.IsBucketNotEmptyError(err) {
    // Bucket 不为空
} else if s3client.IsAccessDeniedError(err) {
    // 访问被拒绝
}

// 获取错误详情
code := s3client.GetErrorCode(err)
message := s3client.GetErrorMessage(err)
```

## 工具函数

```go
// Content-Type 推断
contentType := s3client.GuessContentType("file.json") // "application/json"

// Key 处理
key := s3client.JoinKey("path", "to", "file.txt") // "path/to/file.txt"
prefix := s3client.GetKeyPrefix("path/to/file.txt") // "path/to/"
name := s3client.GetKeyName("path/to/file.txt") // "file.txt"

// 大小格式化
size := s3client.FormatSize(1536000) // "1.46 MB"

// 分片计算
partCount := s3client.CalculatePartCount(100*1024*1024, 10*1024*1024) // 10

// 验证
err := s3client.ValidateBucketName("my-bucket")
```

## 项目结构

```
s3-demo/
├── go.mod
├── README.md
├── s3client/
│   ├── types.go      # 类型定义
│   ├── client.go     # 客户端初始化
│   ├── bucket.go     # Bucket 操作
│   ├── object.go     # Object 操作
│   ├── multipart.go  # 分片上传
│   ├── presign.go    # 预签名 URL
│   ├── errors.go     # 错误处理
│   └── utils.go      # 工具函数
└── examples/
    └── main.go       # 使用示例
```

## 依赖

- `github.com/aws/aws-sdk-go-v2` - AWS SDK for Go v2

## License

MIT
