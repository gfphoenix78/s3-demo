package s3client

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ==================== 预签名URL ====================

// PresignGetObject 生成下载预签名URL
func (c *Client) PresignGetObject(ctx context.Context, bucket, key string, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// PresignGetObjectWithVersion 生成指定版本的下载预签名URL
func (c *Client) PresignGetObjectWithVersion(ctx context.Context, bucket, key, versionID string, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket:    aws.String(bucket),
		Key:       aws.String(key),
		VersionId: aws.String(versionID),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// PresignPutObject 生成上传预签名URL
func (c *Client) PresignPutObject(ctx context.Context, bucket, key string, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// PresignPutObjectWithContentType 生成带Content-Type的上传预签名URL
func (c *Client) PresignPutObjectWithContentType(ctx context.Context, bucket, key, contentType string, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// PresignDeleteObject 生成删除预签名URL
func (c *Client) PresignDeleteObject(ctx context.Context, bucket, key string, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignDeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// PresignHeadObject 生成获取元数据的预签名URL
func (c *Client) PresignHeadObject(ctx context.Context, bucket, key string, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignHeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// ==================== 分片上传预签名 ====================

// PresignUploadPart 生成上传分片的预签名URL
func (c *Client) PresignUploadPart(ctx context.Context, bucket, key, uploadID string, partNumber int32, expires time.Duration) (*PresignedRequest, error) {
	request, err := c.presignClient.PresignUploadPart(ctx, &s3.UploadPartInput{
		Bucket:     aws.String(bucket),
		Key:        aws.String(key),
		UploadId:   aws.String(uploadID),
		PartNumber: aws.Int32(partNumber),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		return nil, err
	}

	return &PresignedRequest{
		URL:     request.URL,
		Method:  request.Method,
		Headers: convertHeaders(request.SignedHeader),
	}, nil
}

// ==================== 便捷方法 ====================

// GetDownloadURL 获取下载URL (简化版, 默认1小时有效期)
func (c *Client) GetDownloadURL(ctx context.Context, bucket, key string) (string, error) {
	req, err := c.PresignGetObject(ctx, bucket, key, time.Hour)
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

// GetUploadURL 获取上传URL (简化版, 默认1小时有效期)
func (c *Client) GetUploadURL(ctx context.Context, bucket, key string) (string, error) {
	req, err := c.PresignPutObject(ctx, bucket, key, time.Hour)
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

// GenerateMultipartUploadURLs 为分片上传生成所有需要的URL
func (c *Client) GenerateMultipartUploadURLs(ctx context.Context, bucket, key, uploadID string, totalParts int, expires time.Duration) ([]PresignedRequest, error) {
	urls := make([]PresignedRequest, totalParts)
	for i := 0; i < totalParts; i++ {
		req, err := c.PresignUploadPart(ctx, bucket, key, uploadID, int32(i+1), expires)
		if err != nil {
			return nil, err
		}
		urls[i] = *req
	}
	return urls, nil
}

// ==================== 辅助函数 ====================

func convertHeaders(h map[string][]string) map[string]string {
	result := make(map[string]string)
	for k, v := range h {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}
