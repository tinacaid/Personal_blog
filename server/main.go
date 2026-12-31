package main

import (
	"log"

	"personal-blog/server/internal/config"
	"personal-blog/server/internal/database"
	"personal-blog/server/internal/handler"
	"personal-blog/server/internal/oss"
	"personal-blog/server/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	db, err := database.ConnectMySQL(cfg)
	if err != nil {
		log.Fatalf("连接 MySQL 失败: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	if err := database.Seed(db, cfg); err != nil {
		log.Fatalf("初始化示例数据失败: %v", err)
	}

	rdb := database.ConnectRedis(cfg)

	uploader, err := oss.New(cfg)
	if err != nil {
		log.Printf("[warn] OSS 初始化失败，上传接口将不可用: %v", err)
	} else {
		log.Printf("[info] OSS ready: bucket=%s endpoint=%s", cfg.OSSBucket, cfg.OSSEndpoint)
	}

	app := &handler.App{DB: db, Redis: rdb, Cfg: cfg, OSS: uploader}
	engine := router.New(app)

	log.Printf("[info] 后端服务启动: http://localhost%s", cfg.ServerAddr)
	if err := engine.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
