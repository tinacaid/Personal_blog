package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"personal-blog/server/internal/model"
)

type areaDetailItem struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	Time      string    `json:"time"`
	Content   string    `json:"content"`
	Images    []string  `json:"images"`
	CreatedAt time.Time `json:"createdAt"`
}

type areaDetailCategory struct {
	ID          uint             `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Items       []areaDetailItem `json:"items"`
}

type areaDetail struct {
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Categories  []areaDetailCategory `json:"categories"`
}

type postBrief struct {
	ID       uint   `json:"id"`
	Date     string `json:"date"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
}

func updateTimeLabel(u model.Update) string {
	if u.TimeLabel != "" {
		return u.TimeLabel
	}
	return formatPostDate(u.OccurredAt)
}

func summarizeUpdate(content string) string {
	text := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", " "), "\n", " "))
	if text == "" {
		return ""
	}
	runes := []rune(text)
	if len(runes) > 60 {
		return string(runes[:60]) + "…"
	}
	return text
}

func (a *App) currentPageViews(ctx context.Context) int64 {
	if a.Redis != nil {
		value, err := a.Redis.Get(ctx, "blog:pv").Int64()
		if err == nil {
			return value
		}
		if err != redis.Nil {
			// Redis 异常时降级到内存计数
		}
	}
	return a.memPV.Load()
}

func (a *App) approvedGuestbookCount() int64 {
	var count int64
	a.DB.Model(&model.GuestbookMessage{}).Where("status = ?", "approved").Count(&count)
	return count
}

// Home 首页聚合接口
func (a *App) Home(c *gin.Context) {
	var profile model.Profile
	if err := a.DB.First(&profile).Error; err != nil {
		profile = model.Profile{}
	}

	var areas []model.Area
	if err := a.DB.
		Preload("Categories", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Preload("Categories.Updates", func(db *gorm.DB) *gorm.DB { return db.Order("occurred_at desc, id desc") }).
		Preload("Categories.Updates.Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Order("sort_order asc, id asc").
		Find(&areas).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取模块失败")
		return
	}
	areaDetails := make(map[string]areaDetail, len(areas))
	for _, area := range areas {
		detail := areaDetail{Title: area.Title, Description: area.Description, Categories: make([]areaDetailCategory, 0, len(area.Categories))}
		for _, cat := range area.Categories {
			items := make([]areaDetailItem, 0, len(cat.Updates))
			for _, u := range cat.Updates {
				images := make([]string, 0, len(u.Images))
				for _, img := range u.Images {
					images = append(images, img.ImageURL)
				}
				items = append(items, areaDetailItem{ID: u.ID, Title: u.Title, Type: u.Type, Time: updateTimeLabel(u), Content: u.Content, Images: images, CreatedAt: u.CreatedAt})
			}
			detail.Categories = append(detail.Categories, areaDetailCategory{ID: cat.ID, Name: cat.Name, Description: cat.Description, Items: items})
		}
		areaDetails[area.Title] = detail
	}
	for i := range areas {
		areas[i].Categories = nil
	}
	if areas == nil {
		areas = []model.Area{}
	}

	var techGroups []model.TechGroup
	if err := a.DB.
		Preload("Skills", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Order("sort_order asc, id asc").
		Find(&techGroups).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取技术栈失败")
		return
	}
	for i := range techGroups {
		if techGroups[i].Skills == nil {
			techGroups[i].Skills = []model.TechSkill{}
		}
	}
	if techGroups == nil {
		techGroups = []model.TechGroup{}
	}

	// 最近更新：按「添加时间」倒序取最新创建的更新记录，修改旧记录不会顶到前面
	var latestUpdates []model.Update
	if err := a.DB.Order("created_at desc, id desc").Limit(6).Find(&latestUpdates).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取最近更新失败")
		return
	}
	var allCategories []model.AreaCategory
	if err := a.DB.Find(&allCategories).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取分类失败")
		return
	}
	areaTitleByID := make(map[uint]string, len(areas))
	for _, area := range areas {
		areaTitleByID[area.ID] = area.Title
	}
	areaTitleByCategory := make(map[uint]string, len(allCategories))
	for _, cat := range allCategories {
		areaTitleByCategory[cat.ID] = areaTitleByID[cat.AreaID]
	}
	recentPosts := make([]postBrief, 0, len(latestUpdates))
	for _, u := range latestUpdates {
		recentPosts = append(recentPosts, postBrief{
			ID:       u.ID,
			Date:     formatPostDate(u.CreatedAt),
			Title:    u.Title,
			Category: areaTitleByCategory[u.CategoryID],
			Summary:  summarizeUpdate(u.Content),
		})
	}

	var collections []model.LifeCollection
	if err := a.DB.
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Order("sort_order asc, id asc").
		Find(&collections).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取生活影集失败")
		return
	}
	for i := range collections {
		if collections[i].Images == nil {
			collections[i].Images = []model.LifeImage{}
		}
	}
	if collections == nil {
		collections = []model.LifeCollection{}
	}

	var notes []model.GuestbookMessage
	if err := a.DB.Where("status = ?", "approved").Order("created_at desc, id desc").Limit(20).Find(&notes).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取留言失败")
		return
	}
	for i := range notes {
		notes[i].Date = formatGuestbookDate(notes[i].CreatedAt)
	}
	if notes == nil {
		notes = []model.GuestbookMessage{}
	}

	ok(c, gin.H{
		"profile":         profile,
		"areas":           areas,
		"areaDetails":     areaDetails,
		"techGroups":      techGroups,
		"recentPosts":     recentPosts,
		"lifeCollections": collections,
		"visitorNotes":    notes,
		"stats": gin.H{
			"guestbookCount": a.approvedGuestbookCount(),
			"pageViews":      a.currentPageViews(c.Request.Context()),
		},
	})
}

func (a *App) GetProfile(c *gin.Context) {
	var profile model.Profile
	if err := a.DB.First(&profile).Error; err != nil {
		profile = model.Profile{}
	}
	ok(c, profile)
}

// GetArea 模块详情：支持 id / coreKey / 标题
func (a *App) GetArea(c *gin.Context) {
	key := c.Param("key")
	var area model.Area
	query := a.DB.
		Preload("Categories", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Preload("Categories.Updates", func(db *gorm.DB) *gorm.DB { return db.Order("occurred_at desc, id desc") }).
		Preload("Categories.Updates.Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") })
	if id, err := strconv.ParseUint(key, 10, 64); err == nil {
		query = query.Where("id = ?", id)
	} else {
		query = query.Where("core_key = ? OR title = ?", key, key)
	}
	if err := query.First(&area).Error; err != nil {
		fail(c, http.StatusNotFound, "模块不存在")
		return
	}
	for i := range area.Categories {
		for j := range area.Categories[i].Updates {
			u := &area.Categories[i].Updates[j]
			u.TimeLabel = updateTimeLabel(*u)
			if u.Images == nil {
				u.Images = []model.UpdateImage{}
			}
		}
	}
	ok(c, area)
}

func (a *App) GetUpdate(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var update model.Update
	if err := a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).First(&update, id).Error; err != nil {
		fail(c, http.StatusNotFound, "更新记录不存在")
		return
	}
	a.DB.Model(&update).UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	update.ViewCount++
	update.TimeLabel = updateTimeLabel(update)
	if update.Images == nil {
		update.Images = []model.UpdateImage{}
	}
	ok(c, update)
}

func (a *App) ListLifeCollections(c *gin.Context) {
	var collections []model.LifeCollection
	if err := a.DB.
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Order("sort_order asc, id asc").
		Find(&collections).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取生活影集失败")
		return
	}
	for i := range collections {
		if collections[i].Images == nil {
			collections[i].Images = []model.LifeImage{}
		}
	}
	if collections == nil {
		collections = []model.LifeCollection{}
	}
	ok(c, collections)
}

func (a *App) GetLifeCollection(c *gin.Context) {
	key := c.Param("slug")
	var collection model.LifeCollection
	query := a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") })
	if id, err := strconv.ParseUint(key, 10, 64); err == nil {
		query = query.Where("id = ?", id)
	} else {
		query = query.Where("slug = ?", key)
	}
	if err := query.First(&collection).Error; err != nil {
		fail(c, http.StatusNotFound, "影集不存在")
		return
	}
	if collection.Images == nil {
		collection.Images = []model.LifeImage{}
	}
	ok(c, collection)
}

func (a *App) ListPosts(c *gin.Context) {
	page, pageSize := pagination(c)
	query := a.DB.Model(&model.Post{}).Where("status = ?", "published")
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取文章失败")
		return
	}
	var posts []model.Post
	if err := query.Order("published_at desc, id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&posts).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取文章失败")
		return
	}
	for i := range posts {
		if posts[i].PublishedAt != nil {
			posts[i].Date = formatPostDate(*posts[i].PublishedAt)
		}
	}
	if posts == nil {
		posts = []model.Post{}
	}
	ok(c, gin.H{"list": posts, "total": total, "page": page, "pageSize": pageSize})
}

func (a *App) GetPost(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var post model.Post
	if err := a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).
		Where("id = ? AND status = ?", id, "published").First(&post).Error; err != nil {
		fail(c, http.StatusNotFound, "文章不存在")
		return
	}
	a.DB.Model(&post).UpdateColumn("view_count", gorm.Expr("view_count + 1"))
	post.ViewCount++
	if post.PublishedAt != nil {
		post.Date = formatPostDate(*post.PublishedAt)
	}
	if post.Images == nil {
		post.Images = []model.PostImage{}
	}
	ok(c, post)
}

func (a *App) RecordView(c *gin.Context) {
	if a.Redis != nil {
		if _, err := a.Redis.Incr(c.Request.Context(), "blog:pv").Result(); err != nil {
			a.memPV.Add(1)
		}
	} else {
		a.memPV.Add(1)
	}
	ok(c, gin.H{"pageViews": a.currentPageViews(c.Request.Context())})
}

func (a *App) GetStats(c *gin.Context) {
	var postCount int64
	a.DB.Model(&model.Post{}).Where("status = ?", "published").Count(&postCount)
	ok(c, gin.H{
		"guestbookCount": a.approvedGuestbookCount(),
		"postCount":      postCount,
		"pageViews":      a.currentPageViews(c.Request.Context()),
	})
}
