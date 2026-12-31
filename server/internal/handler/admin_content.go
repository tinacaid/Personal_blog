package handler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"personal-blog/server/internal/model"
)

/* ---------- Profile ---------- */

type profileInput struct {
	Name         string `json:"name"`
	Personality  string `json:"personality"`
	Major        string `json:"major"`
	Location     string `json:"location"`
	Status       string `json:"status"`
	Motto        string `json:"motto"`
	Introduction string `json:"introduction"`
	Avatar       string `json:"avatar"`
	Banner       string `json:"banner"`
}

func (a *App) UpdateProfile(c *gin.Context) {
	var input profileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	var profile model.Profile
	err := a.DB.First(&profile).Error
	if err == gorm.ErrRecordNotFound {
		profile = model.Profile{}
	} else if err != nil {
		fail(c, http.StatusInternalServerError, "读取个人资料失败")
		return
	}
	profile.Name = input.Name
	profile.Personality = input.Personality
	profile.Major = input.Major
	profile.Location = input.Location
	profile.Status = input.Status
	profile.Motto = input.Motto
	profile.Introduction = input.Introduction
	profile.AvatarURL = input.Avatar
	profile.BannerURL = input.Banner
	if err := a.DB.Save(&profile).Error; err != nil {
		fail(c, http.StatusInternalServerError, "保存个人资料失败")
		return
	}
	ok(c, profile)
}

/* ---------- Areas ---------- */

type areaInput struct {
	CoreKey     string `json:"coreKey"`
	Number      string `json:"number"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Tone        string `json:"tone"`
	Image       string `json:"image"`
	SortOrder   *int   `json:"sortOrder"`
}

func (a *App) AdminListAreas(c *gin.Context) {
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
	if areas == nil {
		areas = []model.Area{}
	}
	ok(c, areas)
}

func (a *App) CreateArea(c *gin.Context) {
	var input areaInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	var maxSort int
	a.DB.Model(&model.Area{}).Select("COALESCE(MAX(sort_order), -1)").Scan(&maxSort)
	sortOrder := maxSort + 1
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	}
	area := model.Area{
		CoreKey:     strings.TrimSpace(input.CoreKey),
		Number:      input.Number,
		Category:    input.Category,
		Title:       input.Title,
		Description: input.Description,
		Tone:        input.Tone,
		ImageURL:    input.Image,
		IsCore:      false,
		SortOrder:   sortOrder,
	}
	if err := a.DB.Create(&area).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建模块失败")
		return
	}
	created(c, area)
}

func (a *App) UpdateArea(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input areaInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	var area model.Area
	if err := a.DB.First(&area, id).Error; err != nil {
		fail(c, http.StatusNotFound, "模块不存在")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	updates := map[string]any{
		"number":      input.Number,
		"category":    input.Category,
		"title":       input.Title,
		"description": input.Description,
		"tone":        input.Tone,
		"image_url":   input.Image,
	}
	if input.SortOrder != nil {
		updates["sort_order"] = *input.SortOrder
	}
	if err := a.DB.Model(&area).Updates(updates).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新模块失败")
		return
	}
	a.DB.Preload("Categories", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).First(&area, id)
	ok(c, area)
}

func (a *App) DeleteArea(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var area model.Area
	if err := a.DB.First(&area, id).Error; err != nil {
		fail(c, http.StatusNotFound, "模块不存在")
		return
	}
	if area.IsCore {
		fail(c, http.StatusBadRequest, "核心模块不可删除")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		var categoryIDs []uint
		if err := tx.Model(&model.AreaCategory{}).Where("area_id = ?", id).Pluck("id", &categoryIDs).Error; err != nil {
			return err
		}
		if len(categoryIDs) > 0 {
			var updateIDs []uint
			if err := tx.Model(&model.Update{}).Where("category_id IN ?", categoryIDs).Pluck("id", &updateIDs).Error; err != nil {
				return err
			}
			if len(updateIDs) > 0 {
				if err := tx.Where("update_id IN ?", updateIDs).Delete(&model.UpdateImage{}).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("category_id IN ?", categoryIDs).Delete(&model.Update{}).Error; err != nil {
				return err
			}
			if err := tx.Where("area_id = ?", id).Delete(&model.AreaCategory{}).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&model.Area{}, id).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除模块失败")
		return
	}
	ok(c, gin.H{"id": id})
}

func (a *App) ReorderAreas(c *gin.Context) {
	var input struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || len(input.IDs) == 0 {
		fail(c, http.StatusBadRequest, "请提供排序后的 ids 数组")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		for index, id := range input.IDs {
			if err := tx.Model(&model.Area{}).Where("id = ?", id).Update("sort_order", index).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "保存排序失败")
		return
	}
	ok(c, gin.H{"ids": input.IDs})
}

/* ---------- Area Categories ---------- */

type categoryInput struct {
	AreaID      uint   `json:"areaId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   *int   `json:"sortOrder"`
}

func (a *App) CreateCategory(c *gin.Context) {
	var input categoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.AreaID == 0 || input.Name == "" {
		fail(c, http.StatusBadRequest, "areaId 和分类名称不能为空")
		return
	}
	var area model.Area
	if err := a.DB.First(&area, input.AreaID).Error; err != nil {
		fail(c, http.StatusNotFound, "所属模块不存在")
		return
	}
	sortOrder := 0
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	} else {
		var maxSort int
		a.DB.Model(&model.AreaCategory{}).Where("area_id = ?", input.AreaID).Select("COALESCE(MAX(sort_order), -1)").Scan(&maxSort)
		sortOrder = maxSort + 1
	}
	category := model.AreaCategory{AreaID: input.AreaID, Name: input.Name, Description: input.Description, SortOrder: sortOrder}
	if err := a.DB.Create(&category).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建分类失败")
		return
	}
	created(c, category)
}

func (a *App) UpdateCategory(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input categoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		fail(c, http.StatusBadRequest, "分类名称不能为空")
		return
	}
	var category model.AreaCategory
	if err := a.DB.First(&category, id).Error; err != nil {
		fail(c, http.StatusNotFound, "分类不存在")
		return
	}
	updates := map[string]any{"name": input.Name, "description": input.Description}
	if input.SortOrder != nil {
		updates["sort_order"] = *input.SortOrder
	}
	if err := a.DB.Model(&category).Updates(updates).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新分类失败")
		return
	}
	a.DB.First(&category, id)
	ok(c, category)
}

func (a *App) DeleteCategory(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var category model.AreaCategory
	if err := a.DB.First(&category, id).Error; err != nil {
		fail(c, http.StatusNotFound, "分类不存在")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		var updateIDs []uint
		if err := tx.Model(&model.Update{}).Where("category_id = ?", id).Pluck("id", &updateIDs).Error; err != nil {
			return err
		}
		if len(updateIDs) > 0 {
			if err := tx.Where("update_id IN ?", updateIDs).Delete(&model.UpdateImage{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("category_id = ?", id).Delete(&model.Update{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.AreaCategory{}, id).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除分类失败")
		return
	}
	ok(c, gin.H{"id": id})
}

/* ---------- Updates ---------- */

type updateInput struct {
	CategoryID uint       `json:"categoryId"`
	Title      string     `json:"title"`
	Type       string     `json:"type"`
	Content    string     `json:"content"`
	OccurredAt *time.Time `json:"occurredAt"`
	Time       string     `json:"time"`
	Images     *[]string  `json:"images"`
}

func (a *App) AdminListUpdates(c *gin.Context) {
	var updates []model.Update
	query := a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).Order("occurred_at desc, id desc")
	if categoryID := c.Query("categoryId"); categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}
	if err := query.Find(&updates).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取更新记录失败")
		return
	}
	if updates == nil {
		updates = []model.Update{}
	}
	ok(c, updates)
}

func (a *App) CreateUpdate(c *gin.Context) {
	var input updateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.CategoryID == 0 || input.Title == "" {
		fail(c, http.StatusBadRequest, "categoryId 和标题不能为空")
		return
	}
	var category model.AreaCategory
	if err := a.DB.First(&category, input.CategoryID).Error; err != nil {
		fail(c, http.StatusNotFound, "所属分类不存在")
		return
	}
	occurredAt := time.Now()
	if input.OccurredAt != nil {
		occurredAt = *input.OccurredAt
	}
	timeLabel := strings.TrimSpace(input.Time)
	if timeLabel == "" {
		timeLabel = formatPostDate(occurredAt)
	}
	update := model.Update{
		CategoryID: input.CategoryID,
		Title:      input.Title,
		Type:       input.Type,
		Content:    input.Content,
		OccurredAt: occurredAt,
		TimeLabel:  timeLabel,
		Images:     []model.UpdateImage{},
	}
	if input.Images != nil {
		for index, url := range *input.Images {
			if strings.TrimSpace(url) == "" {
				continue
			}
			update.Images = append(update.Images, model.UpdateImage{ImageURL: url, SortOrder: index})
		}
	}
	if err := a.DB.Create(&update).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建更新记录失败")
		return
	}
	created(c, update)
}

func (a *App) UpdateUpdate(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input updateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	var update model.Update
	if err := a.DB.First(&update, id).Error; err != nil {
		fail(c, http.StatusNotFound, "更新记录不存在")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		fields := map[string]any{
			"title":   input.Title,
			"type":    input.Type,
			"content": input.Content,
		}
		if input.OccurredAt != nil {
			fields["occurred_at"] = *input.OccurredAt
		}
		if strings.TrimSpace(input.Time) != "" {
			fields["time_label"] = strings.TrimSpace(input.Time)
		}
		if err := tx.Model(&update).Updates(fields).Error; err != nil {
			return err
		}
		if input.Images != nil {
			if err := tx.Where("update_id = ?", id).Delete(&model.UpdateImage{}).Error; err != nil {
				return err
			}
			for index, url := range *input.Images {
				if strings.TrimSpace(url) == "" {
					continue
				}
				img := model.UpdateImage{UpdateID: id, ImageURL: url, SortOrder: index}
				if err := tx.Create(&img).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "更新记录保存失败")
		return
	}
	a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).First(&update, id)
	ok(c, update)
}

func (a *App) DeleteUpdate(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var update model.Update
	if err := a.DB.First(&update, id).Error; err != nil {
		fail(c, http.StatusNotFound, "更新记录不存在")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("update_id = ?", id).Delete(&model.UpdateImage{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Update{}, id).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除更新记录失败")
		return
	}
	ok(c, gin.H{"id": id})
}

/* ---------- Life Collections ---------- */

type lifeImageInput struct {
	Image       string `json:"image"`
	Alt         string `json:"alt"`
	Caption     string `json:"caption"`
	Description string `json:"description"`
	SortOrder   *int   `json:"sortOrder"`
}

type lifeCollectionInput struct {
	Slug        string           `json:"slug"`
	Title       string           `json:"title"`
	Index       string           `json:"index"`
	Image       string           `json:"image"`
	ImageAlt    string           `json:"imageAlt"`
	Intro       string           `json:"intro"`
	Caption     string           `json:"caption"`
	Note        string           `json:"note"`
	SortOrder   *int             `json:"sortOrder"`
	Images      []lifeImageInput `json:"images"`
}

func (a *App) AdminListLifeCollections(c *gin.Context) {
	var collections []model.LifeCollection
	if err := a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).Order("sort_order asc, id asc").Find(&collections).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取生活影集失败")
		return
	}
	if collections == nil {
		collections = []model.LifeCollection{}
	}
	ok(c, collections)
}

func (a *App) CreateLifeCollection(c *gin.Context) {
	var input lifeCollectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	slug := strings.TrimSpace(input.Slug)
	if slug == "" {
		slug = fmt.Sprintf("life-%d", time.Now().UnixNano())
	}
	sortOrder := 0
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	} else {
		var maxSort int
		a.DB.Model(&model.LifeCollection{}).Select("COALESCE(MAX(sort_order), -1)").Scan(&maxSort)
		sortOrder = maxSort + 1
	}
	collection := model.LifeCollection{
		Slug:          slug,
		Title:         input.Title,
		IndexLabel:    input.Index,
		CoverImageURL: input.Image,
		ImageAlt:      input.ImageAlt,
		Intro:         input.Intro,
		Caption:       input.Caption,
		Note:          input.Note,
		SortOrder:     sortOrder,
		Images:        []model.LifeImage{},
	}
	for index, img := range input.Images {
		if strings.TrimSpace(img.Image) == "" {
			continue
		}
		order := index
		if img.SortOrder != nil {
			order = *img.SortOrder
		}
		collection.Images = append(collection.Images, model.LifeImage{
			ImageURL: img.Image, Alt: img.Alt, Caption: img.Caption, Description: img.Description, SortOrder: order,
		})
	}
	if err := a.DB.Create(&collection).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建生活影集失败")
		return
	}
	created(c, collection)
}

func (a *App) UpdateLifeCollection(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input lifeCollectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "标题不能为空")
		return
	}
	var collection model.LifeCollection
	if err := a.DB.First(&collection, id).Error; err != nil {
		fail(c, http.StatusNotFound, "生活影集不存在")
		return
	}
	fields := map[string]any{
		"title":           input.Title,
		"index_label":     input.Index,
		"cover_image_url": input.Image,
		"image_alt":       input.ImageAlt,
		"intro":           input.Intro,
		"caption":         input.Caption,
		"note":            input.Note,
	}
	if slug := strings.TrimSpace(input.Slug); slug != "" {
		fields["slug"] = slug
	}
	if input.SortOrder != nil {
		fields["sort_order"] = *input.SortOrder
	}
	if err := a.DB.Model(&collection).Updates(fields).Error; err != nil {
		fail(c, http.StatusInternalServerError, "更新生活影集失败")
		return
	}
	a.DB.Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).First(&collection, id)
	ok(c, collection)
}

func (a *App) DeleteLifeCollection(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var collection model.LifeCollection
	if err := a.DB.First(&collection, id).Error; err != nil {
		fail(c, http.StatusNotFound, "生活影集不存在")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("collection_id = ?", id).Delete(&model.LifeImage{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.LifeCollection{}, id).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除生活影集失败")
		return
	}
	ok(c, gin.H{"id": id})
}

func (a *App) AddLifeImage(c *gin.Context) {
	collectionID, valid := parseID(c)
	if !valid {
		return
	}
	var input lifeImageInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	if strings.TrimSpace(input.Image) == "" {
		fail(c, http.StatusBadRequest, "图片地址不能为空")
		return
	}
	var collection model.LifeCollection
	if err := a.DB.First(&collection, collectionID).Error; err != nil {
		fail(c, http.StatusNotFound, "生活影集不存在")
		return
	}
	sortOrder := 0
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	} else {
		var maxSort int
		a.DB.Model(&model.LifeImage{}).Where("collection_id = ?", collectionID).Select("COALESCE(MAX(sort_order), -1)").Scan(&maxSort)
		sortOrder = maxSort + 1
	}
	image := model.LifeImage{
		CollectionID: collectionID,
		ImageURL:     input.Image,
		Alt:          input.Alt,
		Caption:      input.Caption,
		Description:  input.Description,
		SortOrder:    sortOrder,
	}
	if err := a.DB.Create(&image).Error; err != nil {
		fail(c, http.StatusInternalServerError, "添加影集图片失败")
		return
	}
	created(c, image)
}

func (a *App) DeleteLifeImage(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	result := a.DB.Delete(&model.LifeImage{}, id)
	if result.Error != nil {
		fail(c, http.StatusInternalServerError, "删除影集图片失败")
		return
	}
	if result.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "影集图片不存在")
		return
	}
	ok(c, gin.H{"id": id})
}

/* ---------- Tech Groups ---------- */

type techSkillInput struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type techGroupInput struct {
	Title     string           `json:"title"`
	SortOrder *int             `json:"sortOrder"`
	Skills    []techSkillInput `json:"skills"`
}

func (a *App) AdminListTechGroups(c *gin.Context) {
	var groups []model.TechGroup
	if err := a.DB.Preload("Skills", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).Order("sort_order asc, id asc").Find(&groups).Error; err != nil {
		fail(c, http.StatusInternalServerError, "读取技术栈失败")
		return
	}
	if groups == nil {
		groups = []model.TechGroup{}
	}
	ok(c, groups)
}

func (a *App) CreateTechGroup(c *gin.Context) {
	var input techGroupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "分组标题不能为空")
		return
	}
	sortOrder := 0
	if input.SortOrder != nil {
		sortOrder = *input.SortOrder
	} else {
		var maxSort int
		a.DB.Model(&model.TechGroup{}).Select("COALESCE(MAX(sort_order), -1)").Scan(&maxSort)
		sortOrder = maxSort + 1
	}
	group := model.TechGroup{Title: input.Title, SortOrder: sortOrder, Skills: []model.TechSkill{}}
	for index, skill := range input.Skills {
		name := strings.TrimSpace(skill.Name)
		if name == "" {
			continue
		}
		group.Skills = append(group.Skills, model.TechSkill{Name: name, URL: skill.URL, SortOrder: index})
	}
	if err := a.DB.Create(&group).Error; err != nil {
		fail(c, http.StatusInternalServerError, "创建技术分组失败")
		return
	}
	created(c, group)
}

func (a *App) UpdateTechGroup(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var input techGroupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		fail(c, http.StatusBadRequest, "分组标题不能为空")
		return
	}
	var group model.TechGroup
	if err := a.DB.First(&group, id).Error; err != nil {
		fail(c, http.StatusNotFound, "技术分组不存在")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		fields := map[string]any{"title": input.Title}
		if input.SortOrder != nil {
			fields["sort_order"] = *input.SortOrder
		}
		if err := tx.Model(&group).Updates(fields).Error; err != nil {
			return err
		}
		if input.Skills != nil {
			if err := tx.Where("group_id = ?", id).Delete(&model.TechSkill{}).Error; err != nil {
				return err
			}
			for index, skill := range input.Skills {
				name := strings.TrimSpace(skill.Name)
				if name == "" {
					continue
				}
				if err := tx.Create(&model.TechSkill{GroupID: id, Name: name, URL: skill.URL, SortOrder: index}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "更新技术分组失败")
		return
	}
	a.DB.Preload("Skills", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order asc, id asc") }).First(&group, id)
	ok(c, group)
}

func (a *App) DeleteTechGroup(c *gin.Context) {
	id, valid := parseID(c)
	if !valid {
		return
	}
	var group model.TechGroup
	if err := a.DB.First(&group, id).Error; err != nil {
		fail(c, http.StatusNotFound, "技术分组不存在")
		return
	}
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", id).Delete(&model.TechSkill{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.TechGroup{}, id).Error
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, "删除技术分组失败")
		return
	}
	ok(c, gin.H{"id": id})
}
