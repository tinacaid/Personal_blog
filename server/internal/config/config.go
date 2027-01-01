package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv       string
	ServerAddr   string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	RedisAddr    string
	RedisPassword string
	RedisDB      int
	JWTSecret    string
	JWTExpireHours int
	AdminUsername string
	AdminPassword string
	OSSEndpoint  string
	OSSAccessKeyID string
	OSSAccessKeySecret string
	OSSBucket    string
	OSSPublicHost string
	CORSOrigins  []string
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")

	redisDB, _ := strconv.Atoi(env("REDIS_DB", "0"))
	jwtExpire, _ := strconv.Atoi(env("JWT_EXPIRE_HOURS", "168"))

	origins := []string{}
	for _, item := range strings.Split(env("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"), ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	cfg := &Config{
		AppEnv:             env("APP_ENV", "development"),
		ServerAddr:         env("SERVER_ADDR", ":9881"),
		DBHost:             env("DB_HOST", "127.0.0.1"),
		DBPort:             env("DB_PORT", "3306"),
		DBUser:             env("DB_USER", "root"),
		DBPassword:         env("DB_PASSWORD", ""),
		DBName:             env("DB_NAME", "personal_blog"),
		RedisAddr:          env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:      env("REDIS_PASSWORD", ""),
		RedisDB:            redisDB,
		JWTSecret:          env("JWT_SECRET", "change_me_to_a_long_random_string"),
		JWTExpireHours:     jwtExpire,
		AdminUsername:      env("ADMIN_USERNAME", "admin"),
		AdminPassword:      env("ADMIN_PASSWORD", "admin123456"),
		OSSEndpoint:        env("OSS_ENDPOINT", ""),
		OSSAccessKeyID:     env("OSS_ACCESS_KEY_ID", ""),
		OSSAccessKeySecret: env("OSS_ACCESS_KEY_SECRET", ""),
		OSSBucket:          env("OSS_BUCKET", ""),
		OSSPublicHost:      env("OSS_PUBLIC_HOST", ""),
		CORSOrigins:        origins,
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET 不能为空")
	}
	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}
// DSN 数据库连接字符串
// RedisAddr Redis 地址
// RedisPassword Redis 密码
// RedisDB Redis 数据库
// JWTSecret JWT 密钥
// JWTExpireHours JWT 过期时间（小时）
// AdminUsername 管理员用户名
// AdminPassword 管理员密码
// OSSEndpoint OSS 端点
// OSSAccessKeyID OSS 访问密钥 ID
// OSSAccessKeySecret OSS 访问密钥密钥
// OSSBucket OSS 桶
// OSSPublicHost OSS 公共主机
// CORSOrigins CORS 允许的来源