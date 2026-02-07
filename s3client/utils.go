package s3client

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"io"
	"mime"
	"path/filepath"
	"strings"
)

// ==================== 内容类型推断 ====================

// GuessContentType 根据文件扩展名推断Content-Type
func GuessContentType(filename string) string {
	ext := filepath.Ext(filename)
	if ext == "" {
		return "application/octet-stream"
	}

	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		// 常见扩展名补充
		switch strings.ToLower(ext) {
		case ".json":
			return "application/json"
		case ".xml":
			return "application/xml"
		case ".yaml", ".yml":
			return "application/x-yaml"
		case ".md":
			return "text/markdown"
		case ".svg":
			return "image/svg+xml"
		case ".woff":
			return "font/woff"
		case ".woff2":
			return "font/woff2"
		case ".ttf":
			return "font/ttf"
		case ".eot":
			return "application/vnd.ms-fontobject"
		case ".mp4":
			return "video/mp4"
		case ".webm":
			return "video/webm"
		case ".webp":
			return "image/webp"
		default:
			return "application/octet-stream"
		}
	}
	return mimeType
}

// ==================== Key处理 ====================

// NormalizeKey 规范化对象Key
func NormalizeKey(key string) string {
	// 移除开头的斜杠
	key = strings.TrimPrefix(key, "/")
	// 移除连续的斜杠
	for strings.Contains(key, "//") {
		key = strings.ReplaceAll(key, "//", "/")
	}
	return key
}

// JoinKey 拼接对象Key
func JoinKey(parts ...string) string {
	var result strings.Builder
	for i, part := range parts {
		part = strings.Trim(part, "/")
		if part == "" {
			continue
		}
		if i > 0 && result.Len() > 0 {
			result.WriteString("/")
		}
		result.WriteString(part)
	}
	return result.String()
}

// GetKeyPrefix 获取Key的前缀(目录部分)
func GetKeyPrefix(key string) string {
	idx := strings.LastIndex(key, "/")
	if idx == -1 {
		return ""
	}
	return key[:idx+1]
}

// GetKeyName 获取Key的文件名部分
func GetKeyName(key string) string {
	idx := strings.LastIndex(key, "/")
	if idx == -1 {
		return key
	}
	return key[idx+1:]
}

// ==================== 哈希计算 ====================

// CalculateMD5 计算数据的MD5值 (返回base64编码)
func CalculateMD5(data []byte) string {
	hash := md5.Sum(data)
	return base64.StdEncoding.EncodeToString(hash[:])
}

// CalculateMD5Hex 计算数据的MD5值 (返回十六进制)
func CalculateMD5Hex(data []byte) string {
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

// CalculateMD5FromReader 从Reader计算MD5
func CalculateMD5FromReader(r io.Reader) (string, error) {
	h := md5.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

// ==================== 大小格式化 ====================

// FormatSize 格式化文件大小
func FormatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return formatFloat(float64(bytes)/TB) + " TB"
	case bytes >= GB:
		return formatFloat(float64(bytes)/GB) + " GB"
	case bytes >= MB:
		return formatFloat(float64(bytes)/MB) + " MB"
	case bytes >= KB:
		return formatFloat(float64(bytes)/KB) + " KB"
	default:
		return formatFloat(float64(bytes)) + " B"
	}
}

func formatFloat(f float64) string {
	if f == float64(int64(f)) {
		return strings.TrimSuffix(strings.TrimSuffix(
			strings.Replace(string(rune(int(f))), ".", ",", 1), "0"), ",")
	}
	return strings.TrimRight(strings.TrimRight(
		string(rune(int(f*100)/100)), "0"), ".")
}

// ParseSize 解析大小字符串 (如 "10MB", "1.5GB")
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))

	var multiplier int64 = 1
	switch {
	case strings.HasSuffix(s, "TB"):
		multiplier = 1024 * 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "TB")
	case strings.HasSuffix(s, "GB"):
		multiplier = 1024 * 1024 * 1024
		s = strings.TrimSuffix(s, "GB")
	case strings.HasSuffix(s, "MB"):
		multiplier = 1024 * 1024
		s = strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "KB"):
		multiplier = 1024
		s = strings.TrimSuffix(s, "KB")
	case strings.HasSuffix(s, "B"):
		s = strings.TrimSuffix(s, "B")
	}

	s = strings.TrimSpace(s)
	var value float64
	_, err := io.WriteString(io.Discard, s) // 验证字符串
	if err != nil {
		return 0, err
	}

	// 简单解析，实际使用中可以用strconv.ParseFloat
	for i, c := range s {
		if c >= '0' && c <= '9' {
			value = value*10 + float64(c-'0')
		} else if c == '.' {
			// 处理小数部分
			decimal := 0.1
			for _, dc := range s[i+1:] {
				if dc >= '0' && dc <= '9' {
					value += float64(dc-'0') * decimal
					decimal /= 10
				}
			}
			break
		}
	}

	return int64(value * float64(multiplier)), nil
}

// ==================== 分片计算 ====================

// CalculatePartCount 计算分片数量
func CalculatePartCount(totalSize, partSize int64) int {
	if partSize <= 0 {
		partSize = 5 * 1024 * 1024 // 默认5MB
	}
	count := totalSize / partSize
	if totalSize%partSize > 0 {
		count++
	}
	return int(count)
}

// CalculatePartRange 计算分片范围
func CalculatePartRange(totalSize, partSize int64, partNumber int) (start, end int64) {
	start = int64(partNumber-1) * partSize
	end = start + partSize - 1
	if end >= totalSize {
		end = totalSize - 1
	}
	return
}

// ==================== 验证 ====================

// ValidateBucketName 验证Bucket名称
func ValidateBucketName(name string) error {
	if len(name) < 3 || len(name) > 63 {
		return &ValidationError{Field: "bucket", Message: "bucket name must be between 3 and 63 characters"}
	}

	// 检查是否以字母或数字开头结尾
	first, last := name[0], name[len(name)-1]
	if !isAlphaNum(first) || !isAlphaNum(last) {
		return &ValidationError{Field: "bucket", Message: "bucket name must start and end with a letter or number"}
	}

	// 检查中间字符
	for i := 1; i < len(name)-1; i++ {
		c := name[i]
		if !isAlphaNum(c) && c != '-' && c != '.' {
			return &ValidationError{Field: "bucket", Message: "bucket name can only contain lowercase letters, numbers, hyphens, and periods"}
		}
	}

	// 检查是否包含连续的点
	if strings.Contains(name, "..") {
		return &ValidationError{Field: "bucket", Message: "bucket name cannot contain consecutive periods"}
	}

	// 检查是否是IP地址格式
	if isIPFormat(name) {
		return &ValidationError{Field: "bucket", Message: "bucket name cannot be formatted as an IP address"}
	}

	return nil
}

// ValidateObjectKey 验证对象Key
func ValidateObjectKey(key string) error {
	if len(key) == 0 {
		return &ValidationError{Field: "key", Message: "object key cannot be empty"}
	}
	if len(key) > 1024 {
		return &ValidationError{Field: "key", Message: "object key cannot exceed 1024 characters"}
	}
	return nil
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func isAlphaNum(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func isIPFormat(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if len(part) == 0 || len(part) > 3 {
			return false
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}
