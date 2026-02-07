package s3client

import (
	"context"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Client S3兼容对象存储客户端
type Client struct {
	cfg           *Config
	s3Client      *s3.Client
	presignClient *s3.PresignClient
	uploader      *manager.Uploader
	downloader    *manager.Downloader
}

// New 创建新的客户端
func New(cfg *Config) (*Client, error) {
	return NewWithContext(context.Background(), cfg)
}

// NewWithContext 使用context创建新的客户端
func NewWithContext(ctx context.Context, cfg *Config) (*Client, error) {
	// 创建凭证提供者
	credProvider := credentials.NewStaticCredentialsProvider(
		cfg.AccessKeyID,
		cfg.SecretAccessKey,
		"", // session token (可选)
	)

	// 创建自定义端点解析器
	customResolver := aws.EndpointResolverWithOptionsFunc(
		func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			if cfg.Endpoint != "" {
				return aws.Endpoint{
					URL:               cfg.Endpoint,
					SigningRegion:     cfg.Region,
					HostnameImmutable: true,
				}, nil
			}
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		},
	)

	// 加载配置
	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(credProvider),
		config.WithEndpointResolverWithOptions(customResolver),
	)
	if err != nil {
		return nil, err
	}

	// 创建S3客户端
	s3Options := func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
		if cfg.DisableSSL {
			o.EndpointOptions.DisableHTTPS = true
		}
	}

	s3Client := s3.NewFromConfig(awsCfg, s3Options)

	// 创建预签名客户端
	presignClient := s3.NewPresignClient(s3Client)

	// 创建传输管理器 (用于大文件)
	uploader := manager.NewUploader(s3Client, func(u *manager.Uploader) {
		u.PartSize = 10 * 1024 * 1024  // 10MB per part
		u.Concurrency = 5              // 并发数
	})

	downloader := manager.NewDownloader(s3Client, func(d *manager.Downloader) {
		d.PartSize = 10 * 1024 * 1024  // 10MB per part
		d.Concurrency = 5              // 并发数
	})

	return &Client{
		cfg:           cfg,
		s3Client:      s3Client,
		presignClient: presignClient,
		uploader:      uploader,
		downloader:    downloader,
	}, nil
}

// GetS3Client 获取底层S3客户端 (用于高级操作)
func (c *Client) GetS3Client() *s3.Client {
	return c.s3Client
}

// GetPresignClient 获取预签名客户端
func (c *Client) GetPresignClient() *s3.PresignClient {
	return c.presignClient
}

// GetUploader 获取上传管理器
func (c *Client) GetUploader() *manager.Uploader {
	return c.uploader
}

// GetDownloader 获取下载管理器
func (c *Client) GetDownloader() *manager.Downloader {
	return c.downloader
}

// DefaultBucket 获取默认Bucket名称
func (c *Client) DefaultBucket() string {
	return c.cfg.BucketName
}

// WithBucket 返回使用指定Bucket的新客户端配置
func (c *Client) WithBucket(bucket string) *Config {
	newCfg := *c.cfg
	newCfg.BucketName = bucket
	return &newCfg
}

// SetUploadPartSize 设置分片上传大小 (字节)
func (c *Client) SetUploadPartSize(size int64) {
	c.uploader = manager.NewUploader(c.s3Client, func(u *manager.Uploader) {
		u.PartSize = size
	})
}

// SetDownloadPartSize 设置分片下载大小 (字节)
func (c *Client) SetDownloadPartSize(size int64) {
	c.downloader = manager.NewDownloader(c.s3Client, func(d *manager.Downloader) {
		d.PartSize = size
	})
}

// SetConcurrency 设置并发数
func (c *Client) SetConcurrency(uploadConcurrency, downloadConcurrency int) {
	c.uploader = manager.NewUploader(c.s3Client, func(u *manager.Uploader) {
		u.Concurrency = uploadConcurrency
	})
	c.downloader = manager.NewDownloader(c.s3Client, func(d *manager.Downloader) {
		d.Concurrency = downloadConcurrency
	})
}

// NewFromEnv 从环境变量创建客户端
// 环境变量: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_REGION, S3_ENDPOINT, S3_BUCKET
func NewFromEnv(ctx context.Context) (*Client, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	s3Client := s3.NewFromConfig(awsCfg)
	presignClient := s3.NewPresignClient(s3Client)
	uploader := manager.NewUploader(s3Client)
	downloader := manager.NewDownloader(s3Client)

	return &Client{
		cfg:           &Config{},
		s3Client:      s3Client,
		presignClient: presignClient,
		uploader:      uploader,
		downloader:    downloader,
	}, nil
}

// WithHTTPClient 使用自定义HTTP客户端创建Client
func NewWithHTTPClient(ctx context.Context, cfg *Config, httpClient *http.Client) (*Client, error) {
	credProvider := credentials.NewStaticCredentialsProvider(
		cfg.AccessKeyID,
		cfg.SecretAccessKey,
		"",
	)

	customResolver := aws.EndpointResolverWithOptionsFunc(
		func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			if cfg.Endpoint != "" {
				return aws.Endpoint{
					URL:               cfg.Endpoint,
					SigningRegion:     cfg.Region,
					HostnameImmutable: true,
				}, nil
			}
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		},
	)

	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(credProvider),
		config.WithEndpointResolverWithOptions(customResolver),
		config.WithHTTPClient(httpClient),
	)
	if err != nil {
		return nil, err
	}

	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
	})

	presignClient := s3.NewPresignClient(s3Client)
	uploader := manager.NewUploader(s3Client)
	downloader := manager.NewDownloader(s3Client)

	return &Client{
		cfg:           cfg,
		s3Client:      s3Client,
		presignClient: presignClient,
		uploader:      uploader,
		downloader:    downloader,
	}, nil
}
