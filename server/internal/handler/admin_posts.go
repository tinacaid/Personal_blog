package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"personal-blog/server/internal/model"
)

type postInput struct {
	Title       string     `json:"title"`
	Category    string     `json:"category"`
	Summary     string     `json:"summary"`
	Content     string     `json:"content"`
	Cover       string     `json:"cover"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt"`
	Images      *[]string  `json:"images"`
}

func (a *App) AdminListPosts(c *gin.Context) {
	page, pageSize := pagination(c)
	query := a.DB.Model(&model.Post{})
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取文章失败")
		return
	}
	var posts []model.Post
	if err := query.
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Order("published_at desc, id desc").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&posts).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取文章失败")
		return
	}
	for i := range posts {
		if posts[i].PublishedAt != nil {
			posts[i].Date = formatPostDate(*posts[i].PublishedAt)
		}
		if posts[i].Images == nil {
			posts[i].Images = []model.PostImage{}
		}
	}
	if posts == nil {
		posts = []model.Post{}
	}
	ok(c, gin.H{"list": posts, "total": total, "page": page, "pageSize": pageSize})
}

func (a *App) CreatePost(c *gin.Context) {
	var input postInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = "published"
	}
	if status != "draft" && status != "published" {
		fail(c, http.StatusBadRequest, "status 只能是 draft / published")
		return
	}
	var publishedAt *time.Time
	if input.PublishedAt != nil {
		publishedAt = input.PublishedAt
	} else if status == "published" {
		now := time.Now()
		publishedAt = &now
	}
	post := model.Post{
		Title:         input.Title,
		Category:      input.Category,
		Summary:       input.Summary,
		Content:       input.Content,
		CoverImageURL: input.Cover,
		Status:        status,
		PublishedAt:   publishedAt,
		Images:        []model.PostImage{},
	}
	if input.Images != nil {
		for index, url := range *input.Images {
			if strings.TrimSpace(url) == "" {
				continue
			}
			post.Images = append(post.Images, model.PostImage{ImageURL: url, SortOrder: index})
		}
	}
	if err := a.DB.Create(&post).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建文章失败")
		return
	}
	if post.PublishedAt != nil {
		post.Date = formatPostDate(*post.PublishedAt)
	}
	created(c, post)
}

func (a *App) UpdatePost(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input postInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	var post model.Post
	if err := a.DB.First(&post, id).Error; err != nil {
		fail(c, http.StatusNotFound, "文章不存在")
		return
	}
	if input.Status != "" && input.Status != "draft" && input.Status != "published" {
		fail(c, http.StatusBadRequest, "status 只能是 draft / published")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		fields := map[string]any{
			"title":           input.Title,
			"category":        input.Category,
			"summary":         input.Summary,
			"content":         input.Content,
			"cover_image_url": input.Cover,
		}
		if input.Status != "" {
			fields["status"] = input.Status
			if input.Status == "published" && post.PublishedAt == nil && input.PublishedAt == nil {
				fields["published_at"] = time.Now()
			}
		}
		if input.PublishedAt != nil {
			fields["published_at"] = *input.PublishedAt
		}
		if err := tx.Model(&post).Updates(fields).Error; err != nil {
			return err
		}
		if input.Images != nil {
			if err := tx.Where("post_id = ?", id).Delete(&model.PostImage{}).Error; err != nil {
				return err
			}
			for index, url := range *input.Images {
				if strings.TrimSpace(url) == "" {
					continue
				}
				if err := tx.Create(&model.PostImage{PostID: id, ImageURL: url, SortOrder: index}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "更新文章失败")
		return
	}
	a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).First(&post, id)
	if post.PublishedAt != nil {
		post.Date = formatPostDate(*post.PublishedAt)
	}
	if post.Images == nil {
		post.Images = []model.PostImage{}
	}
	ok(c, post)
}

func (a *App) UpdatePostStatus(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "缺少 status")
		return
	}
	if input.Status != "draft" && input.Status != "published" {
		fail(c, http.StatusBadRequest, "status 只能是 draft / published")
		return
	}
	var post model.Post
	if err := a.DB.First(&post, id).Error; err != nil {
		fail(c, http.StatusNotFound, "文章不存在")
		return
	}
	fields := map[string]any{"status": input.Status}
	if input.Status == "published" && post.PublishedAt == nil {
		fields["published_at"] = time.Now()
	}
	if err := a.DB.Model(&post).Updates(fields).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新文章状态失败")
		return
	}
	a.DB.First(&post, id)
	if post.PublishedAt != nil {
		post.Date = formatPostDate(*post.PublishedAt)
	}
	ok(c, post)
}

func (a *App) DeletePost(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var post model.Post
	if err := a.DB.First(&post, id).Error; err != nil {
		fail(c, http.StatusNotFound, "文章不存在")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("post_id = ?", id).Delete(&model.PostImage{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Post{}, id).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除文章失败")
		return
	}
	ok(c, gin.H{"id": id})
}
