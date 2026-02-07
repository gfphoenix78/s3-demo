package s3client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// ==================== 对象上传 ====================

// PutObject 上传对象 (从Reader读取)
func (c *Client) PutObject(ctx context.Context, bucket, key string, body io.Reader, opts *UploadOptions) error {
	input := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   body,
	}

	if opts != nil {
		applyUploadOptions(input, opts)
	}

	_, err := c.s3Client.PutObject(ctx, input)
	return err
}

// PutObjectFromBytes 上传对象 (从字节数组)
func (c *Client) PutObjectFromBytes(ctx context.Context, bucket, key string, data []byte, opts *UploadOptions) error {
	return c.PutObject(ctx, bucket, key, bytes.NewReader(data), opts)
}

// PutObjectFromString 上传对象 (从字符串)
func (c *Client) PutObjectFromString(ctx context.Context, bucket, key, content string, opts *UploadOptions) error {
	return c.PutObject(ctx, bucket, key, bytes.NewReader([]byte(content)), opts)
}

// PutObjectFromFile 上传对象 (从文件)
func (c *Client) PutObjectFromFile(ctx context.Context, bucket, key, filePath string, opts *UploadOptions) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	return c.PutObject(ctx, bucket, key, file, opts)
}

// UploadLargeObject 上传大文件 (自动分片)
func (c *Client) UploadLargeObject(ctx context.Context, bucket, key string, body io.Reader, opts *UploadOptions) error {
	input := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   body,
	}

	if opts != nil {
		applyUploadOptions(input, opts)
	}

	_, err := c.uploader.Upload(ctx, input)
	return err
}

// UploadLargeFile 上传大文件 (从文件路径, 自动分片)
func (c *Client) UploadLargeFile(ctx context.Context, bucket, key, filePath string, opts *UploadOptions) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	return c.UploadLargeObject(ctx, bucket, key, file, opts)
}

// ==================== 对象下载 ====================

// GetObject 下载对象 (返回io.ReadCloser, 调用者需要关闭)
func (c *Client) GetObject(ctx context.Context, bucket, key string, opts *DownloadOptions) (io.ReadCloser, *ObjectInfo, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}

	if opts != nil {
		applyDownloadOptions(input, opts)
	}

	output, err := c.s3Client.GetObject(ctx, input)
	if err != nil {
		return nil, nil, err
	}

	info := &ObjectInfo{
		Key:          key,
		Size:         aws.ToInt64(output.ContentLength),
		ETag:         aws.ToString(output.ETag),
		LastModified: aws.ToTime(output.LastModified),
		ContentType:  aws.ToString(output.ContentType),
	}

	return output.Body, info, nil
}

// GetObjectToBytes 下载对象到字节数组
func (c *Client) GetObjectToBytes(ctx context.Context, bucket, key string, opts *DownloadOptions) ([]byte, *ObjectInfo, error) {
	body, info, err := c.GetObject(ctx, bucket, key, opts)
	if err != nil {
		return nil, nil, err
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		return nil, nil, err
	}

	return data, info, nil
}

// GetObjectToString 下载对象到字符串
func (c *Client) GetObjectToString(ctx context.Context, bucket, key string, opts *DownloadOptions) (string, *ObjectInfo, error) {
	data, info, err := c.GetObjectToBytes(ctx, bucket, key, opts)
	if err != nil {
		return "", nil, err
	}
	return string(data), info, nil
}

// GetObjectToFile 下载对象到文件
func (c *Client) GetObjectToFile(ctx context.Context, bucket, key, filePath string, opts *DownloadOptions) (*ObjectInfo, error) {
	body, info, err := c.GetObject(ctx, bucket, key, opts)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	file, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	if err != nil {
		return nil, err
	}

	return info, nil
}

// DownloadLargeObject 下载大文件到字节数组 (自动分片)
func (c *Client) DownloadLargeObject(ctx context.Context, bucket, key string) ([]byte, error) {
	buffer := manager.NewWriteAtBuffer([]byte{})
	_, err := c.downloader.Download(ctx, buffer, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// DownloadLargeFile 下载大文件到本地文件 (自动分片)
func (c *Client) DownloadLargeFile(ctx context.Context, bucket, key, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = c.downloader.Download(ctx, file, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}

// ==================== 对象列表 ====================

// ListObjects 列出对象 (带分页)
func (c *Client) ListObjects(ctx context.Context, bucket string, opts *ListOptions) (*ListResult, error) {
	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
	}

	if opts != nil {
		if opts.Prefix != "" {
			input.Prefix = aws.String(opts.Prefix)
		}
		if opts.Delimiter != "" {
			input.Delimiter = aws.String(opts.Delimiter)
		}
		if opts.MaxKeys > 0 {
			input.MaxKeys = aws.Int32(opts.MaxKeys)
		}
		if opts.StartAfter != "" {
			input.StartAfter = aws.String(opts.StartAfter)
		}
		if opts.FetchOwner {
			input.FetchOwner = aws.Bool(true)
		}
	}

	output, err := c.s3Client.ListObjectsV2(ctx, input)
	if err != nil {
		return nil, err
	}

	result := &ListResult{
		IsTruncated: aws.ToBool(output.IsTruncated),
	}

	if output.NextContinuationToken != nil {
		result.NextMarker = aws.ToString(output.NextContinuationToken)
	}

	// 转换对象列表
	result.Objects = make([]ObjectInfo, 0, len(output.Contents))
	for _, obj := range output.Contents {
		result.Objects = append(result.Objects, ObjectInfo{
			Key:          aws.ToString(obj.Key),
			Size:         aws.ToInt64(obj.Size),
			ETag:         aws.ToString(obj.ETag),
			LastModified: aws.ToTime(obj.LastModified),
			StorageClass: string(obj.StorageClass),
		})
	}

	// 转换公共前缀 (目录)
	result.CommonPrefixes = make([]string, 0, len(output.CommonPrefixes))
	for _, prefix := range output.CommonPrefixes {
		result.CommonPrefixes = append(result.CommonPrefixes, aws.ToString(prefix.Prefix))
	}

	return result, nil
}

// ListAllObjects 列出所有对象 (自动分页)
func (c *Client) ListAllObjects(ctx context.Context, bucket string, opts *ListOptions) ([]ObjectInfo, error) {
	input := &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
	}

	if opts != nil {
		if opts.Prefix != "" {
			input.Prefix = aws.String(opts.Prefix)
		}
		if opts.Delimiter != "" {
			input.Delimiter = aws.String(opts.Delimiter)
		}
	}

	paginator := s3.NewListObjectsV2Paginator(c.s3Client, input)

	var objects []ObjectInfo
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, obj := range output.Contents {
			objects = append(objects, ObjectInfo{
				Key:          aws.ToString(obj.Key),
				Size:         aws.ToInt64(obj.Size),
				ETag:         aws.ToString(obj.ETag),
				LastModified: aws.ToTime(obj.LastModified),
				StorageClass: string(obj.StorageClass),
			})
		}
	}

	return objects, nil
}

// ListObjectVersions 列出对象的所有版本
func (c *Client) ListObjectVersions(ctx context.Context, bucket string) ([]ObjectVersionInfo, error) {
	paginator := s3.NewListObjectVersionsPaginator(c.s3Client, &s3.ListObjectVersionsInput{
		Bucket: aws.String(bucket),
	})

	var versions []ObjectVersionInfo
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, v := range output.Versions {
			versions = append(versions, ObjectVersionInfo{
				Key:          aws.ToString(v.Key),
				VersionID:    aws.ToString(v.VersionId),
				IsLatest:     aws.ToBool(v.IsLatest),
				Size:         aws.ToInt64(v.Size),
				ETag:         aws.ToString(v.ETag),
				LastModified: aws.ToTime(v.LastModified),
				StorageClass: string(v.StorageClass),
			})
		}
	}

	return versions, nil
}

// ==================== 对象元数据 ====================

// HeadObject 获取对象元数据 (不下载对象)
func (c *Client) HeadObject(ctx context.Context, bucket, key string) (*ObjectInfo, error) {
	output, err := c.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}

	return &ObjectInfo{
		Key:          key,
		Size:         aws.ToInt64(output.ContentLength),
		ETag:         aws.ToString(output.ETag),
		LastModified: aws.ToTime(output.LastModified),
		ContentType:  aws.ToString(output.ContentType),
		StorageClass: string(output.StorageClass),
	}, nil
}

// ObjectExists 检查对象是否存在
func (c *Client) ObjectExists(ctx context.Context, bucket, key string) (bool, error) {
	_, err := c.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var notFound *types.NotFound
		if errors.As(err, &notFound) {
			return false, nil
		}
		var noSuchKey *types.NoSuchKey
		if errors.As(err, &noSuchKey) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ==================== 对象复制 ====================

// CopyObject 复制对象
func (c *Client) CopyObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string, opts *CopyOptions) error {
	input := &s3.CopyObjectInput{
		Bucket:     aws.String(dstBucket),
		Key:        aws.String(dstKey),
		CopySource: aws.String(srcBucket + "/" + srcKey),
	}

	if opts != nil {
		if opts.ContentType != "" {
			input.ContentType = aws.String(opts.ContentType)
		}
		if opts.ContentDisposition != "" {
			input.ContentDisposition = aws.String(opts.ContentDisposition)
		}
		if len(opts.Metadata) > 0 {
			input.Metadata = opts.Metadata
		}
		if opts.MetadataDirective != "" {
			input.MetadataDirective = opts.MetadataDirective
		}
		if opts.StorageClass != "" {
			input.StorageClass = opts.StorageClass
		}
		if opts.ACL != "" {
			input.ACL = opts.ACL
		}
	}

	_, err := c.s3Client.CopyObject(ctx, input)
	return err
}

// CopyObjectInBucket 在同一Bucket内复制对象
func (c *Client) CopyObjectInBucket(ctx context.Context, bucket, srcKey, dstKey string, opts *CopyOptions) error {
	return c.CopyObject(ctx, bucket, srcKey, bucket, dstKey, opts)
}

// MoveObject 移动对象 (复制后删除源对象)
func (c *Client) MoveObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string, opts *CopyOptions) error {
	// 先复制
	if err := c.CopyObject(ctx, srcBucket, srcKey, dstBucket, dstKey, opts); err != nil {
		return err
	}
	// 再删除源对象
	return c.DeleteObject(ctx, srcBucket, srcKey)
}

// ==================== 对象删除 ====================

// DeleteObject 删除单个对象
func (c *Client) DeleteObject(ctx context.Context, bucket, key string) error {
	_, err := c.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}

// DeleteObjectVersion 删除对象的指定版本
func (c *Client) DeleteObjectVersion(ctx context.Context, bucket, key, versionID string) error {
	_, err := c.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket:    aws.String(bucket),
		Key:       aws.String(key),
		VersionId: aws.String(versionID),
	})
	return err
}

// DeleteObjects 批量删除对象
func (c *Client) DeleteObjects(ctx context.Context, bucket string, keys []string) (*DeleteResult, error) {
	if len(keys) == 0 {
		return &DeleteResult{}, nil
	}

	// S3限制每次最多删除1000个对象
	const maxKeys = 1000
	result := &DeleteResult{}

	for i := 0; i < len(keys); i += maxKeys {
		end := i + maxKeys
		if end > len(keys) {
			end = len(keys)
		}

		batch := keys[i:end]
		objectIds := make([]types.ObjectIdentifier, len(batch))
		for j, key := range batch {
			objectIds[j] = types.ObjectIdentifier{Key: aws.String(key)}
		}

		output, err := c.s3Client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(bucket),
			Delete: &types.Delete{
				Objects: objectIds,
				Quiet:   aws.Bool(false),
			},
		})
		if err != nil {
			return result, err
		}

		// 收集删除成功的对象
		for _, d := range output.Deleted {
			result.Deleted = append(result.Deleted, DeletedObject{
				Key:       aws.ToString(d.Key),
				VersionID: aws.ToString(d.VersionId),
			})
		}

		// 收集删除失败的对象
		for _, e := range output.Errors {
			result.Errors = append(result.Errors, DeleteError{
				Key:       aws.ToString(e.Key),
				VersionID: aws.ToString(e.VersionId),
				Code:      aws.ToString(e.Code),
				Message:   aws.ToString(e.Message),
			})
		}
	}

	return result, nil
}

// DeleteObjectsByPrefix 删除指定前缀的所有对象
func (c *Client) DeleteObjectsByPrefix(ctx context.Context, bucket, prefix string) (*DeleteResult, error) {
	// 先列出所有匹配的对象
	objects, err := c.ListAllObjects(ctx, bucket, &ListOptions{Prefix: prefix})
	if err != nil {
		return nil, err
	}

	if len(objects) == 0 {
		return &DeleteResult{}, nil
	}

	// 提取所有Key
	keys := make([]string, len(objects))
	for i, obj := range objects {
		keys[i] = obj.Key
	}

	// 批量删除
	return c.DeleteObjects(ctx, bucket, keys)
}

// ==================== 对象标签 ====================

// SetObjectTags 设置对象标签
func (c *Client) SetObjectTags(ctx context.Context, bucket, key string, tags map[string]string) error {
	tagSet := make([]types.Tag, 0, len(tags))
	for k, v := range tags {
		tagSet = append(tagSet, types.Tag{
			Key:   aws.String(k),
			Value: aws.String(v),
		})
	}

	_, err := c.s3Client.PutObjectTagging(ctx, &s3.PutObjectTaggingInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Tagging: &types.Tagging{
			TagSet: tagSet,
		},
	})
	return err
}

// GetObjectTags 获取对象标签
func (c *Client) GetObjectTags(ctx context.Context, bucket, key string) (map[string]string, error) {
	output, err := c.s3Client.GetObjectTagging(ctx, &s3.GetObjectTaggingInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}

	tags := make(map[string]string)
	for _, tag := range output.TagSet {
		tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}
	return tags, nil
}

// DeleteObjectTags 删除对象标签
func (c *Client) DeleteObjectTags(ctx context.Context, bucket, key string) error {
	_, err := c.s3Client.DeleteObjectTagging(ctx, &s3.DeleteObjectTaggingInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}

// ==================== 对象ACL ====================

// SetObjectACL 设置对象ACL
func (c *Client) SetObjectACL(ctx context.Context, bucket, key string, acl types.ObjectCannedACL) error {
	_, err := c.s3Client.PutObjectAcl(ctx, &s3.PutObjectAclInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		ACL:    acl,
	})
	return err
}

// GetObjectACL 获取对象ACL
func (c *Client) GetObjectACL(ctx context.Context, bucket, key string) (*s3.GetObjectAclOutput, error) {
	return c.s3Client.GetObjectAcl(ctx, &s3.GetObjectAclInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
}

// ==================== 辅助函数 ====================

func applyUploadOptions(input *s3.PutObjectInput, opts *UploadOptions) {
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
	if opts.Expires != nil {
		input.Expires = opts.Expires
	}
	if opts.Tagging != "" {
		input.Tagging = aws.String(opts.Tagging)
	}
}

func applyDownloadOptions(input *s3.GetObjectInput, opts *DownloadOptions) {
	if opts.Range != "" {
		input.Range = aws.String(opts.Range)
	}
	if opts.VersionID != "" {
		input.VersionId = aws.String(opts.VersionID)
	}
	if opts.IfModifiedSince != nil {
		input.IfModifiedSince = opts.IfModifiedSince
	}
	if opts.IfMatch != "" {
		input.IfMatch = aws.String(opts.IfMatch)
	}
}
