package s3client

import (
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// 常见错误定义
var (
	ErrBucketNotFound  = errors.New("bucket not found")
	ErrBucketNotEmpty  = errors.New("bucket is not empty")
	ErrObjectNotFound  = errors.New("object not found")
	ErrAccessDenied    = errors.New("access denied")
	ErrInvalidArgument = errors.New("invalid argument")
)

// S3Error S3错误包装
type S3Error struct {
	Code      string // 错误码
	Message   string // 错误信息
	Resource  string // 相关资源
	RequestID string // 请求ID
	Err       error  // 原始错误
}

func (e *S3Error) Error() string {
	return fmt.Sprintf("S3Error: %s - %s (Resource: %s, RequestID: %s)", e.Code, e.Message, e.Resource, e.RequestID)
}

func (e *S3Error) Unwrap() error {
	return e.Err
}

// IsNotFoundError 检查是否是NotFound错误
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	// 检查S3特定的NotFound类型
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return true
	}

	var noSuchBucket *types.NoSuchBucket
	if errors.As(err, &noSuchBucket) {
		return true
	}

	var noSuchKey *types.NoSuchKey
	if errors.As(err, &noSuchKey) {
		return true
	}

	var noSuchUpload *types.NoSuchUpload
	if errors.As(err, &noSuchUpload) {
		return true
	}

	// 检查smithy错误
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.ErrorCode()
		return code == "NotFound" || code == "NoSuchBucket" || code == "NoSuchKey" || code == "404"
	}

	return false
}

// IsAccessDeniedError 检查是否是访问拒绝错误
func IsAccessDeniedError(err error) bool {
	if err == nil {
		return false
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.ErrorCode()
		return code == "AccessDenied" || code == "Forbidden" || code == "403"
	}

	return false
}

// IsBucketExistsError 检查是否是Bucket已存在错误
func IsBucketExistsError(err error) bool {
	if err == nil {
		return false
	}

	var bucketExists *types.BucketAlreadyExists
	if errors.As(err, &bucketExists) {
		return true
	}

	var bucketOwnedByYou *types.BucketAlreadyOwnedByYou
	if errors.As(err, &bucketOwnedByYou) {
		return true
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.ErrorCode()
		return code == "BucketAlreadyExists" || code == "BucketAlreadyOwnedByYou"
	}

	return false
}

// IsBucketNotEmptyError 检查是否是Bucket非空错误
func IsBucketNotEmptyError(err error) bool {
	if err == nil {
		return false
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode() == "BucketNotEmpty"
	}

	return false
}

// IsInvalidRangeError 检查是否是无效范围错误
func IsInvalidRangeError(err error) bool {
	if err == nil {
		return false
	}

	var invalidRange *types.InvalidObjectState
	if errors.As(err, &invalidRange) {
		return true
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode() == "InvalidRange"
	}

	return false
}

// GetErrorCode 获取S3错误码
func GetErrorCode(err error) string {
	if err == nil {
		return ""
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode()
	}

	return ""
}

// GetErrorMessage 获取S3错误信息
func GetErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorMessage()
	}

	return err.Error()
}

// WrapError 包装错误并添加上下文
func WrapError(err error, operation, resource string) error {
	if err == nil {
		return nil
	}

	code := GetErrorCode(err)
	message := GetErrorMessage(err)

	return &S3Error{
		Code:     code,
		Message:  message,
		Resource: resource,
		Err:      err,
	}
}
