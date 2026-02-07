// examples/main.go 展示s3client库的使用方法
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"s3-demo/s3client"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func main() {
	// ==================== 1. 创建客户端 ====================
	// AWS S3
	awsClient, err := createAWSClient()
	if err != nil {
		log.Printf("AWS客户端创建失败: %v", err)
	}

	// MinIO
	minioClient, err := createMinIOClient()
	if err != nil {
		log.Printf("MinIO客户端创建失败: %v", err)
	}

	// 阿里云OSS
	ossClient, err := createAliyunOSSClient()
	if err != nil {
		log.Printf("阿里云OSS客户端创建失败: %v", err)
	}

	// 使用其中一个客户端进行演示
	client := awsClient
	if client == nil {
		client = minioClient
	}
	if client == nil {
		client = ossClient
	}
	if client == nil {
		log.Fatal("没有可用的客户端")
	}

	ctx := context.Background()
	bucket := "my-test-bucket"

	// ==================== 2. Bucket操作示例 ====================
	demonstrateBucketOperations(ctx, client, bucket)

	// ==================== 3. Object操作示例 ====================
	demonstrateObjectOperations(ctx, client, bucket)

	// ==================== 4. 分片上传示例 ====================
	demonstrateMultipartUpload(ctx, client, bucket)

	// ==================== 5. 预签名URL示例 ====================
	demonstratePresignedURLs(ctx, client, bucket)
}

// ==================== 各云服务商客户端创建示例 ====================

// createAWSClient 创建AWS S3客户端
func createAWSClient() (*s3client.Client, error) {
	cfg := &s3client.Config{
		AccessKeyID:     "YOUR_AWS_ACCESS_KEY",
		SecretAccessKey: "YOUR_AWS_SECRET_KEY",
		Region:          "us-east-1",
		// Endpoint为空时使用AWS默认端点
	}
	return s3client.New(cfg)
}

// createMinIOClient 创建MinIO客户端
func createMinIOClient() (*s3client.Client, error) {
	cfg := &s3client.Config{
		AccessKeyID:     "YOUR_MINIO_ACCESS_KEY",
		SecretAccessKey: "YOUR_MINIO_SECRET_KEY",
		Endpoint:        "http://localhost:9000", // MinIO服务地址
		Region:          "us-east-1",             // MinIO一般使用us-east-1
		UsePathStyle:    true,                    // MinIO必须使用路径风格
	}
	return s3client.New(cfg)
}

// createAliyunOSSClient 创建阿里云OSS客户端 (S3兼容模式)
func createAliyunOSSClient() (*s3client.Client, error) {
	cfg := &s3client.Config{
		AccessKeyID:     "YOUR_ALIYUN_ACCESS_KEY",
		SecretAccessKey: "YOUR_ALIYUN_SECRET_KEY",
		Endpoint:        "https://oss-cn-hangzhou.aliyuncs.com", // 区域端点
		Region:          "cn-hangzhou",
	}
	return s3client.New(cfg)
}

// createTencentCOSClient 创建腾讯云COS客户端 (S3兼容模式)
func createTencentCOSClient() (*s3client.Client, error) {
	cfg := &s3client.Config{
		AccessKeyID:     "YOUR_TENCENT_SECRET_ID",
		SecretAccessKey: "YOUR_TENCENT_SECRET_KEY",
		Endpoint:        "https://cos.ap-guangzhou.myqcloud.com", // 区域端点
		Region:          "ap-guangzhou",
	}
	return s3client.New(cfg)
}

// createHuaweiOBSClient 创建华为云OBS客户端 (S3兼容模式)
func createHuaweiOBSClient() (*s3client.Client, error) {
	cfg := &s3client.Config{
		AccessKeyID:     "YOUR_HUAWEI_ACCESS_KEY",
		SecretAccessKey: "YOUR_HUAWEI_SECRET_KEY",
		Endpoint:        "https://obs.cn-north-4.myhuaweicloud.com", // 区域端点
		Region:          "cn-north-4",
	}
	return s3client.New(cfg)
}

// createQiniuKodoClient 创建七牛云Kodo客户端 (S3兼容模式)
func createQiniuKodoClient() (*s3client.Client, error) {
	cfg := &s3client.Config{
		AccessKeyID:     "YOUR_QINIU_ACCESS_KEY",
		SecretAccessKey: "YOUR_QINIU_SECRET_KEY",
		Endpoint:        "https://s3-cn-east-1.qiniucs.com", // S3兼容端点
		Region:          "cn-east-1",
	}
	return s3client.New(cfg)
}

// ==================== Bucket操作示例 ====================

func demonstrateBucketOperations(ctx context.Context, client *s3client.Client, bucket string) {
	fmt.Println("\n========== Bucket操作示例 ==========")

	// 列出所有Bucket
	buckets, err := client.ListBuckets(ctx)
	if err != nil {
		log.Printf("列出Bucket失败: %v", err)
	} else {
		fmt.Println("所有Bucket:")
		for _, b := range buckets {
			fmt.Printf("  - %s (创建于: %s)\n", b.Name, b.CreationDate.Format(time.RFC3339))
		}
	}

	// 检查Bucket是否存在
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		log.Printf("检查Bucket失败: %v", err)
	} else {
		fmt.Printf("Bucket '%s' 存在: %v\n", bucket, exists)
	}

	// 创建Bucket (如果不存在)
	if !exists {
		err = client.CreateBucket(ctx, bucket)
		if err != nil {
			log.Printf("创建Bucket失败: %v", err)
		} else {
			fmt.Printf("成功创建Bucket: %s\n", bucket)
		}
	}

	// 获取Bucket位置
	location, err := client.GetBucketLocation(ctx, bucket)
	if err != nil {
		log.Printf("获取Bucket位置失败: %v", err)
	} else {
		fmt.Printf("Bucket位置: %s\n", location)
	}

	// 设置Bucket标签
	err = client.SetBucketTags(ctx, bucket, map[string]string{
		"Environment": "Development",
		"Project":     "Demo",
	})
	if err != nil {
		log.Printf("设置Bucket标签失败: %v", err)
	}

	// 获取Bucket标签
	tags, err := client.GetBucketTags(ctx, bucket)
	if err != nil {
		log.Printf("获取Bucket标签失败: %v", err)
	} else {
		fmt.Println("Bucket标签:")
		for k, v := range tags {
			fmt.Printf("  %s: %s\n", k, v)
		}
	}
}

// ==================== Object操作示例 ====================

func demonstrateObjectOperations(ctx context.Context, client *s3client.Client, bucket string) {
	fmt.Println("\n========== Object操作示例 ==========")

	// 1. 上传字符串
	key := "test/hello.txt"
	content := "Hello, S3 Compatible Storage!"
	err := client.PutObjectFromString(ctx, bucket, key, content, &s3client.UploadOptions{
		ContentType: "text/plain; charset=utf-8",
		Metadata: map[string]string{
			"Author":  "Demo",
			"Version": "1.0",
		},
	})
	if err != nil {
		log.Printf("上传对象失败: %v", err)
	} else {
		fmt.Printf("成功上传对象: %s\n", key)
	}

	// 2. 检查对象是否存在
	exists, err := client.ObjectExists(ctx, bucket, key)
	if err != nil {
		log.Printf("检查对象失败: %v", err)
	} else {
		fmt.Printf("对象 '%s' 存在: %v\n", key, exists)
	}

	// 3. 获取对象元数据
	info, err := client.HeadObject(ctx, bucket, key)
	if err != nil {
		log.Printf("获取对象元数据失败: %v", err)
	} else {
		fmt.Printf("对象信息:\n")
		fmt.Printf("  Key: %s\n", info.Key)
		fmt.Printf("  Size: %d bytes\n", info.Size)
		fmt.Printf("  ETag: %s\n", info.ETag)
		fmt.Printf("  ContentType: %s\n", info.ContentType)
		fmt.Printf("  LastModified: %s\n", info.LastModified.Format(time.RFC3339))
	}

	// 4. 下载对象
	data, _, err := client.GetObjectToString(ctx, bucket, key, nil)
	if err != nil {
		log.Printf("下载对象失败: %v", err)
	} else {
		fmt.Printf("下载的内容: %s\n", data)
	}

	// 5. 复制对象
	newKey := "test/hello_copy.txt"
	err = client.CopyObjectInBucket(ctx, bucket, key, newKey, nil)
	if err != nil {
		log.Printf("复制对象失败: %v", err)
	} else {
		fmt.Printf("成功复制对象到: %s\n", newKey)
	}

	// 6. 设置对象标签
	err = client.SetObjectTags(ctx, bucket, key, map[string]string{
		"Category": "Text",
		"Status":   "Active",
	})
	if err != nil {
		log.Printf("设置对象标签失败: %v", err)
	}

	// 7. 获取对象标签
	objTags, err := client.GetObjectTags(ctx, bucket, key)
	if err != nil {
		log.Printf("获取对象标签失败: %v", err)
	} else {
		fmt.Println("对象标签:")
		for k, v := range objTags {
			fmt.Printf("  %s: %s\n", k, v)
		}
	}

	// 8. 列出对象
	listOpts := &s3client.ListOptions{
		Prefix:    "test/",
		Delimiter: "/",
		MaxKeys:   100,
	}
	result, err := client.ListObjects(ctx, bucket, listOpts)
	if err != nil {
		log.Printf("列出对象失败: %v", err)
	} else {
		fmt.Println("对象列表:")
		for _, obj := range result.Objects {
			fmt.Printf("  %s (%d bytes)\n", obj.Key, obj.Size)
		}
		if len(result.CommonPrefixes) > 0 {
			fmt.Println("子目录:")
			for _, prefix := range result.CommonPrefixes {
				fmt.Printf("  %s\n", prefix)
			}
		}
	}

	// 9. 上传文件 (带存储类型)
	imageKey := "images/sample.png"
	// 假设有一个本地文件
	err = client.PutObjectFromBytes(ctx, bucket, imageKey, []byte("fake image data"), &s3client.UploadOptions{
		ContentType:  "image/png",
		StorageClass: types.StorageClassStandard,
		ACL:          types.ObjectCannedACLPrivate,
	})
	if err != nil {
		log.Printf("上传图片失败: %v", err)
	}

	// 10. 批量删除对象
	deleteKeys := []string{key, newKey, imageKey}
	deleteResult, err := client.DeleteObjects(ctx, bucket, deleteKeys)
	if err != nil {
		log.Printf("批量删除失败: %v", err)
	} else {
		fmt.Printf("成功删除 %d 个对象\n", len(deleteResult.Deleted))
		if len(deleteResult.Errors) > 0 {
			fmt.Println("删除失败的对象:")
			for _, e := range deleteResult.Errors {
				fmt.Printf("  %s: %s\n", e.Key, e.Message)
			}
		}
	}
}

// ==================== 分片上传示例 ====================

func demonstrateMultipartUpload(ctx context.Context, client *s3client.Client, bucket string) {
	fmt.Println("\n========== 分片上传示例 ==========")

	key := "large-files/bigfile.dat"

	// 方法1: 使用MultipartUploader (推荐)
	uploader, err := client.NewMultipartUploader(ctx, bucket, key, &s3client.UploadOptions{
		ContentType: "application/octet-stream",
	})
	if err != nil {
		log.Printf("创建分片上传失败: %v", err)
		return
	}

	fmt.Printf("创建分片上传, UploadID: %s\n", uploader.GetUploadID())

	// 模拟上传多个分片
	partSize := 5 * 1024 * 1024 // 5MB
	for i := 0; i < 3; i++ {
		data := make([]byte, partSize)
		// 填充数据...
		err = uploader.UploadPart(ctx, data)
		if err != nil {
			log.Printf("上传分片 %d 失败: %v", i+1, err)
			// 取消上传
			_ = uploader.Abort(ctx)
			return
		}
		fmt.Printf("已上传分片 %d\n", i+1)
	}

	// 完成上传
	err = uploader.Complete(ctx)
	if err != nil {
		log.Printf("完成分片上传失败: %v", err)
		_ = uploader.Abort(ctx)
		return
	}
	fmt.Println("分片上传完成!")

	// 方法2: 手动控制分片上传
	demonstrateManualMultipartUpload(ctx, client, bucket, "large-files/manual-bigfile.dat")

	// 清理测试文件
	_ = client.DeleteObject(ctx, bucket, key)
}

func demonstrateManualMultipartUpload(ctx context.Context, client *s3client.Client, bucket, key string) {
	fmt.Println("\n--- 手动分片上传 ---")

	// 1. 创建分片上传
	uploadID, err := client.CreateMultipartUpload(ctx, bucket, key, nil)
	if err != nil {
		log.Printf("创建分片上传失败: %v", err)
		return
	}
	fmt.Printf("UploadID: %s\n", uploadID)

	// 2. 上传各个分片
	var parts []s3client.CompletedPart
	partSize := 5 * 1024 * 1024 // 5MB
	for i := int32(1); i <= 3; i++ {
		data := make([]byte, partSize)
		part, err := client.UploadPart(ctx, bucket, key, uploadID, i, newBytesReader(data))
		if err != nil {
			log.Printf("上传分片失败: %v", err)
			_ = client.AbortMultipartUpload(ctx, bucket, key, uploadID)
			return
		}
		parts = append(parts, *part)
		fmt.Printf("分片 %d 已上传, ETag: %s\n", i, part.ETag)
	}

	// 3. 列出已上传的分片
	uploadedParts, err := client.ListParts(ctx, bucket, key, uploadID)
	if err != nil {
		log.Printf("列出分片失败: %v", err)
	} else {
		fmt.Println("已上传的分片:")
		for _, p := range uploadedParts {
			fmt.Printf("  Part %d: %d bytes\n", p.PartNumber, p.Size)
		}
	}

	// 4. 完成上传
	err = client.CompleteMultipartUpload(ctx, bucket, key, uploadID, parts)
	if err != nil {
		log.Printf("完成上传失败: %v", err)
		_ = client.AbortMultipartUpload(ctx, bucket, key, uploadID)
		return
	}
	fmt.Println("手动分片上传完成!")

	// 清理
	_ = client.DeleteObject(ctx, bucket, key)
}

// ==================== 预签名URL示例 ====================

func demonstratePresignedURLs(ctx context.Context, client *s3client.Client, bucket string) {
	fmt.Println("\n========== 预签名URL示例 ==========")

	key := "uploads/user-content.txt"

	// 1. 生成上传URL
	uploadReq, err := client.PresignPutObject(ctx, bucket, key, 15*time.Minute)
	if err != nil {
		log.Printf("生成上传URL失败: %v", err)
	} else {
		fmt.Printf("上传URL (15分钟有效):\n  %s\n", uploadReq.URL)
		fmt.Printf("  Method: %s\n", uploadReq.Method)
		if len(uploadReq.Headers) > 0 {
			fmt.Println("  需要携带的Headers:")
			for k, v := range uploadReq.Headers {
				fmt.Printf("    %s: %s\n", k, v)
			}
		}
	}

	// 2. 生成带Content-Type的上传URL
	uploadReq2, err := client.PresignPutObjectWithContentType(ctx, bucket, key, "text/plain", 30*time.Minute)
	if err != nil {
		log.Printf("生成上传URL失败: %v", err)
	} else {
		fmt.Printf("\n带Content-Type的上传URL:\n  %s\n", uploadReq2.URL)
	}

	// 3. 生成下载URL
	downloadReq, err := client.PresignGetObject(ctx, bucket, key, time.Hour)
	if err != nil {
		log.Printf("生成下载URL失败: %v", err)
	} else {
		fmt.Printf("\n下载URL (1小时有效):\n  %s\n", downloadReq.URL)
	}

	// 4. 使用简化方法
	downloadURL, err := client.GetDownloadURL(ctx, bucket, key)
	if err != nil {
		log.Printf("获取下载URL失败: %v", err)
	} else {
		fmt.Printf("\n简化下载URL:\n  %s\n", downloadURL)
	}

	// 5. 生成删除URL
	deleteReq, err := client.PresignDeleteObject(ctx, bucket, key, 5*time.Minute)
	if err != nil {
		log.Printf("生成删除URL失败: %v", err)
	} else {
		fmt.Printf("\n删除URL (5分钟有效):\n  %s\n", deleteReq.URL)
	}

	// 6. 分片上传预签名URL
	uploadID, _ := client.CreateMultipartUpload(ctx, bucket, "large/file.bin", nil)
	if uploadID != "" {
		partURLs, err := client.GenerateMultipartUploadURLs(ctx, bucket, "large/file.bin", uploadID, 5, 30*time.Minute)
		if err != nil {
			log.Printf("生成分片上传URL失败: %v", err)
		} else {
			fmt.Printf("\n分片上传URLs (共 %d 个分片):\n", len(partURLs))
			for i, url := range partURLs {
				fmt.Printf("  Part %d: %s...\n", i+1, url.URL[:80])
			}
		}
		// 清理
		_ = client.AbortMultipartUpload(ctx, bucket, "large/file.bin", uploadID)
	}
}

// 辅助函数
type bytesReaderHelper struct {
	data []byte
	pos  int
}

func newBytesReader(data []byte) *bytesReaderHelper {
	return &bytesReaderHelper{data: data}
}

func (r *bytesReaderHelper) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, nil
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
