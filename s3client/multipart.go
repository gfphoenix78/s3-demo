package s3client

import (
	"context"
	"io"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// ==================== 分片上传 ====================

// CreateMultipartUpload 创建分片上传
func (c *Client) CreateMultipartUpload(ctx context.Context, bucket, key string, opts *UploadOptions) (string, error) {
	input := &s3.CreateMultipartUploadInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	if opts != nil {
		if opts.ContentType != "" {
			input.ContentType = aws.String(opts.ContentType)
		}
		if opts.ContentDisposition != "" {
			input.ContentDisposition = aws.String(opts.ContentDisposition)
		}
		if opts.ContentEncoding != "" {
			input.ContentEncoding = aws.String(opts.ContentEncoding)
		}
		if opts.CacheControl != "" {
			input.CacheControl = aws.String(opts.CacheControl)
		}
		if len(opts.Metadata) > 0 {
			input.Metadata = opts.Metadata
		}
		if opts.StorageClass != "" {
			input.StorageClass = opts.StorageClass
		}
		if opts.ACL != "" {
			input.ACL = opts.ACL
		}
	}

	output, err := c.s3Client.CreateMultipartUpload(ctx, input)
	if err != nil {
		return "", err
	}

	return aws.ToString(output.UploadId), nil
}

// UploadPart 上传分片
func (c *Client) UploadPart(ctx context.Context, bucket, key, uploadID string, partNumber int32, body io.Reader) (*CompletedPart, error) {
	output, err := c.s3Client.UploadPart(ctx, &s3.UploadPartInput{
		Bucket:     aws.String(bucket),
		Key:        aws.String(key),
		UploadId:   aws.String(uploadID),
		PartNumber: aws.Int32(partNumber),
		Body:       body,
	})
	if err != nil {
		return nil, err
	}

	return &CompletedPart{
		PartNumber: partNumber,
		ETag:       aws.ToString(output.ETag),
	}, nil
}

// UploadPartFromBytes 从字节数组上传分片
func (c *Client) UploadPartFromBytes(ctx context.Context, bucket, key, uploadID string, partNumber int32, data []byte) (*CompletedPart, error) {
	output, err := c.s3Client.UploadPart(ctx, &s3.UploadPartInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		UploadId:      aws.String(uploadID),
		PartNumber:    aws.Int32(partNumber),
		Body:          nil, // 将在下面设置
		ContentLength: aws.Int64(int64(len(data))),
	})
	// 重新构建请求，因为Body需要io.Reader
	if err != nil {
		// 使用正确的方式
		return c.UploadPart(ctx, bucket, key, uploadID, partNumber, io.NopCloser(newBytesReader(data)))
	}

	return &CompletedPart{
		PartNumber: partNumber,
		ETag:       aws.ToString(output.ETag),
	}, nil
}

// bytesReader 是一个简单的bytes.Reader包装
type bytesReader struct {
	data []byte
	pos  int
}

func newBytesReader(data []byte) *bytesReader {
	return &bytesReader{data: data}
}

func (r *bytesReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n = copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

// UploadPartCopy 复制分片 (从已存在的对象复制)
func (c *Client) UploadPartCopy(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey, uploadID string, partNumber int32, startByte, endByte int64) (*CompletedPart, error) {
	copySource := srcBucket + "/" + srcKey
	copyRange := ""
	if startByte >= 0 && endByte > startByte {
		copyRange = aws.ToString(aws.String("bytes=" + string(rune(startByte)) + "-" + string(rune(endByte))))
	}

	input := &s3.UploadPartCopyInput{
		Bucket:     aws.String(dstBucket),
		Key:        aws.String(dstKey),
		UploadId:   aws.String(uploadID),
		PartNumber: aws.Int32(partNumber),
		CopySource: aws.String(copySource),
	}

	if copyRange != "" {
		input.CopySourceRange = aws.String(copyRange)
	}

	output, err := c.s3Client.UploadPartCopy(ctx, input)
	if err != nil {
		return nil, err
	}

	return &CompletedPart{
		PartNumber: partNumber,
		ETag:       aws.ToString(output.CopyPartResult.ETag),
	}, nil
}

// CompleteMultipartUpload 完成分片上传
func (c *Client) CompleteMultipartUpload(ctx context.Context, bucket, key, uploadID string, parts []CompletedPart) error {
	// 按分片编号排序
	sort.Slice(parts, func(i, j int) bool {
		return parts[i].PartNumber < parts[j].PartNumber
	})

	// 转换为SDK类型
	completedParts := make([]types.CompletedPart, len(parts))
	for i, p := range parts {
		completedParts[i] = types.CompletedPart{
			PartNumber: aws.Int32(p.PartNumber),
			ETag:       aws.String(p.ETag),
		}
	}

	_, err := c.s3Client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: completedParts,
		},
	})
	return err
}

// AbortMultipartUpload 取消分片上传
func (c *Client) AbortMultipartUpload(ctx context.Context, bucket, key, uploadID string) error {
	_, err := c.s3Client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
		Bucket:   aws.String(bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
	})
	return err
}

// ListMultipartUploads 列出正在进行的分片上传
func (c *Client) ListMultipartUploads(ctx context.Context, bucket string) ([]MultipartUploadInfo, error) {
	output, err := c.s3Client.ListMultipartUploads(ctx, &s3.ListMultipartUploadsInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return nil, err
	}

	uploads := make([]MultipartUploadInfo, 0, len(output.Uploads))
	for _, u := range output.Uploads {
		uploads = append(uploads, MultipartUploadInfo{
			UploadID:  aws.ToString(u.UploadId),
			Key:       aws.ToString(u.Key),
			Bucket:    bucket,
			Initiated: aws.ToTime(u.Initiated),
		})
	}
	return uploads, nil
}

// ListParts 列出已上传的分片
func (c *Client) ListParts(ctx context.Context, bucket, key, uploadID string) ([]PartInfo, error) {
	output, err := c.s3Client.ListParts(ctx, &s3.ListPartsInput{
		Bucket:   aws.String(bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
	})
	if err != nil {
		return nil, err
	}

	parts := make([]PartInfo, 0, len(output.Parts))
	for _, p := range output.Parts {
		parts = append(parts, PartInfo{
			PartNumber:   aws.ToInt32(p.PartNumber),
			Size:         aws.ToInt64(p.Size),
			ETag:         aws.ToString(p.ETag),
			LastModified: aws.ToTime(p.LastModified),
		})
	}
	return parts, nil
}

// ==================== 便捷方法 ====================

// MultipartUploader 分片上传器
type MultipartUploader struct {
	client     *Client
	bucket     string
	key        string
	uploadID   string
	parts      []CompletedPart
	partNumber int32
}

// NewMultipartUploader 创建分片上传器
func (c *Client) NewMultipartUploader(ctx context.Context, bucket, key string, opts *UploadOptions) (*MultipartUploader, error) {
	uploadID, err := c.CreateMultipartUpload(ctx, bucket, key, opts)
	if err != nil {
		return nil, err
	}

	return &MultipartUploader{
		client:     c,
		bucket:     bucket,
		key:        key,
		uploadID:   uploadID,
		parts:      make([]CompletedPart, 0),
		partNumber: 0,
	}, nil
}

// UploadPart 上传一个分片
func (u *MultipartUploader) UploadPart(ctx context.Context, data []byte) error {
	u.partNumber++
	part, err := u.client.UploadPart(ctx, u.bucket, u.key, u.uploadID, u.partNumber, newBytesReader(data))
	if err != nil {
		return err
	}
	u.parts = append(u.parts, *part)
	return nil
}

// UploadPartFromReader 从Reader上传一个分片
func (u *MultipartUploader) UploadPartFromReader(ctx context.Context, reader io.Reader) error {
	u.partNumber++
	part, err := u.client.UploadPart(ctx, u.bucket, u.key, u.uploadID, u.partNumber, reader)
	if err != nil {
		return err
	}
	u.parts = append(u.parts, *part)
	return nil
}

// Complete 完成分片上传
func (u *MultipartUploader) Complete(ctx context.Context) error {
	return u.client.CompleteMultipartUpload(ctx, u.bucket, u.key, u.uploadID, u.parts)
}

// Abort 取消分片上传
func (u *MultipartUploader) Abort(ctx context.Context) error {
	return u.client.AbortMultipartUpload(ctx, u.bucket, u.key, u.uploadID)
}

// GetUploadID 获取上传ID
func (u *MultipartUploader) GetUploadID() string {
	return u.uploadID
}

// GetParts 获取已上传的分片
func (u *MultipartUploader) GetParts() []CompletedPart {
	return u.parts
}

// CleanupIncompleteUploads 清理未完成的分片上传
func (c *Client) CleanupIncompleteUploads(ctx context.Context, bucket string) error {
	uploads, err := c.ListMultipartUploads(ctx, bucket)
	if err != nil {
		return err
	}

	for _, upload := range uploads {
		if err := c.AbortMultipartUpload(ctx, bucket, upload.Key, upload.UploadID); err != nil {
			return err
		}
	}
	return nil
}
