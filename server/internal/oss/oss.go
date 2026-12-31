package oss

import (
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	aliyunoss "github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/google/uuid"

	"personal-blog/server/internal/config"
)

type Uploader struct {
	bucket       *aliyunoss.Bucket
	bucketName   string
	endpointHost string
	publicHost   string
}

type UploadResult struct {
	URL  string `json:"url"`
	Key  string `json:"key"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

var allowedDirs = map[string]bool{
	"avatar": true, "banner": true, "areas": true, "updates": true,
	"life": true, "posts": true, "music": true, "misc": true,
}

var imageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true}
var videoExts = map[string]bool{".mp4": true, ".webm": true, ".mov": true}
var audioExts = map[string]bool{".mp3": true, ".wav": true, ".m4a": true, ".ogg": true}

func New(cfg *config.Config) (*Uploader, error) {
	if cfg.OSSEndpoint == "" || cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" || cfg.OSSBucket == "" {
		return nil, errors.New("OSS 配置不完整（OSS_ENDPOINT / OSS_ACCESS_KEY_ID / OSS_ACCESS_KEY_SECRET / OSS_BUCKET）")
	}
	endpoint := strings.TrimRight(cfg.OSSEndpoint, "/")
	client, err := aliyunoss.New(endpoint, cfg.OSSAccessKeyID, cfg.OSSAccessKeySecret, aliyunoss.UseCname(false))
	if err != nil {
		return nil, fmt.Errorf("初始化 OSS 客户端失败: %w", err)
	}
	bucket, err := client.Bucket(cfg.OSSBucket)
	if err != nil {
		return nil, fmt.Errorf("获取 Bucket 失败: %w", err)
	}
	host := strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	return &Uploader{
		bucket:       bucket,
		bucketName:   cfg.OSSBucket,
		endpointHost: host,
		publicHost:   strings.TrimRight(cfg.OSSPublicHost, "/"),
	}, nil
}

func (u *Uploader) Upload(ctx context.Context, dir string, header *multipart.FileHeader) (*UploadResult, error) {
	if !allowedDirs[dir] {
		return nil, errors.New("不支持的上传目录")
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	var maxSize int64
	switch {
	case imageExts[ext]:
		maxSize = 10 << 20 // 10MB
	case videoExts[ext]:
		maxSize = 200 << 20 // 200MB
	case audioExts[ext]:
		maxSize = 50 << 20 // 50MB
	default:
		return nil, errors.New("不支持的文件类型")
	}
	if header.Size > maxSize {
		return nil, fmt.Errorf("文件过大，最大允许 %d MB", maxSize>>20)
	}

	file, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	key := fmt.Sprintf("blog/%s/%s-%s%s", dir, time.Now().Format("20060102"), uuid.NewString(), ext)
	if err := u.bucket.PutObject(key, file); err != nil {
		return nil, fmt.Errorf("上传到 OSS 失败: %w", err)
	}

	url := fmt.Sprintf("https://%s.%s/%s", u.bucketName, u.endpointHost, key)
	if u.publicHost != "" {
		url = fmt.Sprintf("%s/%s", u.publicHost, key)
	}
	_ = ctx
	return &UploadResult{URL: url, Key: key, Name: filepath.Base(header.Filename), Size: header.Size}, nil
}
