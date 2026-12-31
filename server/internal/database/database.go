package database

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"personal-blog/server/internal/config"
	"personal-blog/server/internal/model"
)

func ConnectMySQL(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	return db, nil
}

// tableComments 数据表注释（GORM 的字段 comment 标签负责列注释，这里补充表注释）
var tableComments = map[string]string{
	"users":              "管理员账号表",
	"profiles":           "个人资料表",
	"areas":              "首页模块表",
	"area_categories":    "模块分类表",
	"updates":            "更新记录表",
	"update_images":      "更新记录配图表",
	"life_collections":   "生活影集表",
	"life_images":        "生活影集图片表",
	"tech_groups":        "技术栈分组表",
	"tech_skills":        "技术栈技能表",
	"posts":              "文章/最近更新表",
	"post_images":        "文章配图表",
	"guestbook_messages": "访客留言表",
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.Profile{},
		&model.Area{},
		&model.AreaCategory{},
		&model.Update{},
		&model.UpdateImage{},
		&model.LifeCollection{},
		&model.LifeImage{},
		&model.TechGroup{},
		&model.TechSkill{},
		&model.Post{},
		&model.PostImage{},
		&model.GuestbookMessage{},
	); err != nil {
		return err
	}
	for table, comment := range tableComments {
		stmt := fmt.Sprintf("ALTER TABLE `%s` COMMENT = '%s'", table, strings.ReplaceAll(comment, "'", "''"))
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
		// GORM 不会给主键列写入 comment，这里统一补齐
		idStmt := fmt.Sprintf("ALTER TABLE `%s` MODIFY COLUMN `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID'", table)
		if err := db.Exec(idStmt).Error; err != nil {
			return err
		}
	}
	return nil
}

// ConnectRedis 连接 Redis；连接失败时返回 nil，业务侧会自动降级为内存计数 / 跳过限流。
func ConnectRedis(cfg *config.Config) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("[warn] Redis 不可用（%s）：%v，将使用内存降级", cfg.RedisAddr, err)
		_ = client.Close()
		return nil
	}
	log.Printf("[info] Redis connected: %s", cfg.RedisAddr)
	return client
}
