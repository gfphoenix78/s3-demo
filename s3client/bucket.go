package s3client

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// ==================== Bucket 基本操作 ====================

// CreateBucket 创建Bucket
func (c *Client) CreateBucket(ctx context.Context, bucket string) error {
	input := &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	}

	// 如果不是us-east-1，需要指定LocationConstraint
	if c.cfg.Region != "" && c.cfg.Region != "us-east-1" {
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
			LocationConstraint: types.BucketLocationConstraint(c.cfg.Region),
		}
	}

	_, err := c.s3Client.CreateBucket(ctx, input)
	if err != nil {
		return err
	}

	// 等待Bucket创建完成
	waiter := s3.NewBucketExistsWaiter(c.s3Client)
	return waiter.Wait(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	}, 2*time.Minute)
}

// DeleteBucket 删除Bucket (Bucket必须为空)
func (c *Client) DeleteBucket(ctx context.Context, bucket string) error {
	_, err := c.s3Client.DeleteBucket(ctx, &s3.DeleteBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return err
	}

	// 等待Bucket删除完成
	waiter := s3.NewBucketNotExistsWaiter(c.s3Client)
	return waiter.Wait(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	}, 2*time.Minute)
}

// BucketExists 检查Bucket是否存在
func (c *Client) BucketExists(ctx context.Context, bucket string) (bool, error) {
	_, err := c.s3Client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		var notFound *types.NotFound
		if errors.As(err, &notFound) {
			return false, nil
		}
		// 检查其他常见错误
		var noSuchBucket *types.NoSuchBucket
		if errors.As(err, &noSuchBucket) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ListBuckets 列出所有Bucket
func (c *Client) ListBuckets(ctx context.Context) ([]BucketInfo, error) {
	output, err := c.s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, err
	}

	buckets := make([]BucketInfo, 0, len(output.Buckets))
	for _, b := range output.Buckets {
		buckets = append(buckets, BucketInfo{
			Name:         aws.ToString(b.Name),
			CreationDate: aws.ToTime(b.CreationDate),
		})
	}
	return buckets, nil
}

// GetBucketLocation 获取Bucket所在区域
func (c *Client) GetBucketLocation(ctx context.Context, bucket string) (string, error) {
	output, err := c.s3Client.GetBucketLocation(ctx, &s3.GetBucketLocationInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return "", err
	}

	location := string(output.LocationConstraint)
	if location == "" {
		location = "us-east-1" // 默认区域
	}
	return location, nil
}

// ==================== Bucket 版本控制 ====================

// EnableVersioning 启用Bucket版本控制
func (c *Client) EnableVersioning(ctx context.Context, bucket string) error {
	_, err := c.s3Client.PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{
		Bucket: aws.String(bucket),
		VersioningConfiguration: &types.VersioningConfiguration{
			Status: types.BucketVersioningStatusEnabled,
		},
	})
	return err
}

// SuspendVersioning 暂停Bucket版本控制
func (c *Client) SuspendVersioning(ctx context.Context, bucket string) error {
	_, err := c.s3Client.PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{
		Bucket: aws.String(bucket),
		VersioningConfiguration: &types.VersioningConfiguration{
			Status: types.BucketVersioningStatusSuspended,
		},
	})
	return err
}

// GetVersioningStatus 获取Bucket版本控制状态
func (c *Client) GetVersioningStatus(ctx context.Context, bucket string) (string, error) {
	output, err := c.s3Client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return "", err
	}
	return string(output.Status), nil
}

// ==================== Bucket ACL ====================

// SetBucketACL 设置Bucket ACL
func (c *Client) SetBucketACL(ctx context.Context, bucket string, acl types.BucketCannedACL) error {
	_, err := c.s3Client.PutBucketAcl(ctx, &s3.PutBucketAclInput{
		Bucket: aws.String(bucket),
		ACL:    acl,
	})
	return err
}

// GetBucketACL 获取Bucket ACL
func (c *Client) GetBucketACL(ctx context.Context, bucket string) (*s3.GetBucketAclOutput, error) {
	return c.s3Client.GetBucketAcl(ctx, &s3.GetBucketAclInput{
		Bucket: aws.String(bucket),
	})
}

// ==================== Bucket CORS ====================

// SetBucketCORS 设置Bucket CORS规则
func (c *Client) SetBucketCORS(ctx context.Context, bucket string, rules []types.CORSRule) error {
	_, err := c.s3Client.PutBucketCors(ctx, &s3.PutBucketCorsInput{
		Bucket: aws.String(bucket),
		CORSConfiguration: &types.CORSConfiguration{
			CORSRules: rules,
		},
	})
	return err
}

// GetBucketCORS 获取Bucket CORS规则
func (c *Client) GetBucketCORS(ctx context.Context, bucket string) ([]types.CORSRule, error) {
	output, err := c.s3Client.GetBucketCors(ctx, &s3.GetBucketCorsInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return nil, err
	}
	return output.CORSRules, nil
}

// DeleteBucketCORS 删除Bucket CORS规则
func (c *Client) DeleteBucketCORS(ctx context.Context, bucket string) error {
	_, err := c.s3Client.DeleteBucketCors(ctx, &s3.DeleteBucketCorsInput{
		Bucket: aws.String(bucket),
	})
	return err
}

// ==================== Bucket 生命周期 ====================

// SetBucketLifecycle 设置Bucket生命周期规则
func (c *Client) SetBucketLifecycle(ctx context.Context, bucket string, rules []types.LifecycleRule) error {
	_, err := c.s3Client.PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{
		Bucket: aws.String(bucket),
		LifecycleConfiguration: &types.BucketLifecycleConfiguration{
			Rules: rules,
		},
	})
	return err
}

// GetBucketLifecycle 获取Bucket生命周期规则
func (c *Client) GetBucketLifecycle(ctx context.Context, bucket string) ([]types.LifecycleRule, error) {
	output, err := c.s3Client.GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return nil, err
	}
	return output.Rules, nil
}

// DeleteBucketLifecycle 删除Bucket生命周期规则
func (c *Client) DeleteBucketLifecycle(ctx context.Context, bucket string) error {
	_, err := c.s3Client.DeleteBucketLifecycle(ctx, &s3.DeleteBucketLifecycleInput{
		Bucket: aws.String(bucket),
	})
	return err
}

// ==================== Bucket 策略 ====================

// SetBucketPolicy 设置Bucket策略 (JSON格式)
func (c *Client) SetBucketPolicy(ctx context.Context, bucket, policy string) error {
	_, err := c.s3Client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String(policy),
	})
	return err
}

// GetBucketPolicy 获取Bucket策略
func (c *Client) GetBucketPolicy(ctx context.Context, bucket string) (string, error) {
	output, err := c.s3Client.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(output.Policy), nil
}

// DeleteBucketPolicy 删除Bucket策略
func (c *Client) DeleteBucketPolicy(ctx context.Context, bucket string) error {
	_, err := c.s3Client.DeleteBucketPolicy(ctx, &s3.DeleteBucketPolicyInput{
		Bucket: aws.String(bucket),
	})
	return err
}

// ==================== Bucket 标签 ====================

// SetBucketTags 设置Bucket标签
func (c *Client) SetBucketTags(ctx context.Context, bucket string, tags map[string]string) error {
	tagSet := make([]types.Tag, 0, len(tags))
	for k, v := range tags {
		tagSet = append(tagSet, types.Tag{
			Key:   aws.String(k),
			Value: aws.String(v),
		})
	}

	_, err := c.s3Client.PutBucketTagging(ctx, &s3.PutBucketTaggingInput{
		Bucket: aws.String(bucket),
		Tagging: &types.Tagging{
			TagSet: tagSet,
		},
	})
	return err
}

// GetBucketTags 获取Bucket标签
func (c *Client) GetBucketTags(ctx context.Context, bucket string) (map[string]string, error) {
	output, err := c.s3Client.GetBucketTagging(ctx, &s3.GetBucketTaggingInput{
		Bucket: aws.String(bucket),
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

// DeleteBucketTags 删除Bucket标签
func (c *Client) DeleteBucketTags(ctx context.Context, bucket string) error {
	_, err := c.s3Client.DeleteBucketTagging(ctx, &s3.DeleteBucketTaggingInput{
		Bucket: aws.String(bucket),
	})
	return err
}

// ==================== 辅助函数 ====================

// DeleteBucketWithObjects 删除Bucket及其所有对象 (危险操作!)
func (c *Client) DeleteBucketWithObjects(ctx context.Context, bucket string) error {
	// 先删除所有对象
	objects, err := c.ListAllObjects(ctx, bucket, nil)
	if err != nil {
		return err
	}

	if len(objects) > 0 {
		keys := make([]string, len(objects))
		for i, obj := range objects {
			keys[i] = obj.Key
		}
		_, err = c.DeleteObjects(ctx, bucket, keys)
		if err != nil {
			return err
		}
	}

	// 如果启用了版本控制，还需要删除所有版本
	versions, err := c.ListObjectVersions(ctx, bucket)
	if err == nil && len(versions) > 0 {
		for _, v := range versions {
			_ = c.DeleteObjectVersion(ctx, bucket, v.Key, v.VersionID)
		}
	}

	// 删除Bucket
	return c.DeleteBucket(ctx, bucket)
}
