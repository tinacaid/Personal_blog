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

type bulkUpdateInput struct {
	Title     string   `json:"title"`
	Type      string   `json:"type"`
	Time      string   `json:"time"`
	Content   string   `json:"content"`
	Images    []string `json:"images"`
	CreatedAt string   `json:"createdAt"`
}

type bulkCategoryInput struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Items       []bulkUpdateInput `json:"items"`
}

type bulkAreaInput struct {
	CoreKey     string              `json:"coreKey"`
	Number      string              `json:"number"`
	Category    string              `json:"category"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Tone        string              `json:"tone"`
	Image       string              `json:"image"`
	Categories  []bulkCategoryInput `json:"categories"`
}

type bulkContentInput struct {
	Profile         profileInput        `json:"profile"`
	Areas           []bulkAreaInput     `json:"areas"`
	TechGroups      []techGroupInput    `json:"techGroups"`
	LifeCollections []lifeCollectionInput `json:"lifeCollections"`
}

// SaveAllContent 管理端「保存首页修改」：整站内容一次性覆盖写入（不动文章与留言）。
func (a *App) SaveAllContent(c *gin.Context) {
	var input bulkContentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	now := time.Now()
	err := a.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 个人资料
		var profile model.Profile
		if err := tx.First(&profile).Error; err == gorm.ErrRecordNotFound {
			profile = model.Profile{}
		} else if err != nil {
			return err
		}
		profile.Name = input.Profile.Name
		profile.Personality = input.Profile.Personality
		profile.Major = input.Profile.Major
		profile.Location = input.Profile.Location
		profile.Status = input.Profile.Status
		profile.Motto = input.Profile.Motto
		profile.Introduction = input.Profile.Introduction
		profile.AvatarURL = input.Profile.Avatar
		profile.BannerURL = input.Profile.Banner
		if err := tx.Save(&profile).Error; err != nil {
			return err
		}

		// 2. 清空旧内容（子表 -> 父表）
		for _, table := range []string{
			"update_images", "updates", "area_categories", "areas",
			"life_images", "life_collections", "tech_skills", "tech_groups",
		} {
			if err := tx.Exec("DELETE FROM " + table).Error; err != nil {
				return err
			}
		}

		// 3. 写入模块 / 分类 / 更新记录
		for areaIndex, areaInput := range input.Areas {
			title := strings.TrimSpace(areaInput.Title)
			if title == "" {
				return fmt.Errorf("模块名称不能为空")
			}
			coreKey := strings.TrimSpace(areaInput.CoreKey)
			area := model.Area{
				CoreKey:     coreKey,
				Number:      areaInput.Number,
				Category:    areaInput.Category,
				Title:       title,
				Description: areaInput.Description,
				Tone:        areaInput.Tone,
				ImageURL:    areaInput.Image,
				IsCore:      coreKey != "",
				SortOrder:   areaIndex,
			}
			if err := tx.Create(&area).Error; err != nil {
				return err
			}
			for catIndex, catInput := range areaInput.Categories {
				name := strings.TrimSpace(catInput.Name)
				if name == "" {
					name = "未命名分类"
				}
				category := model.AreaCategory{
					AreaID:      area.ID,
					Name:        name,
					Description: catInput.Description,
					SortOrder:   catIndex,
				}
				if err := tx.Create(&category).Error; err != nil {
					return err
				}
				for itemIndex, itemInput := range catInput.Items {
					itemTitle := strings.TrimSpace(itemInput.Title)
					if itemTitle == "" {
						itemTitle = "未命名记录"
					}
					// 保留原有记录的创建时间，只有新增记录才使用当前时间，避免修改旧记录被当成最新更新
					createdAt := now
					if raw := strings.TrimSpace(itemInput.CreatedAt); raw != "" {
						if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
							createdAt = parsed
						} else if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
							createdAt = parsed
						}
					}
					update := model.Update{
						CategoryID: category.ID,
						Title:      itemTitle,
						Type:       itemInput.Type,
						Content:    itemInput.Content,
						OccurredAt: now.Add(-time.Duration(itemIndex) * time.Minute),
						TimeLabel:  strings.TrimSpace(itemInput.Time),
						Images:     []model.UpdateImage{},
						CreatedAt:  createdAt,
					}
					for imgIndex, url := range itemInput.Images {
						url = strings.TrimSpace(url)
						if url == "" {
							continue
						}
						update.Images = append(update.Images, model.UpdateImage{ImageURL: url, SortOrder: imgIndex})
					}
					if err := tx.Create(&update).Error; err != nil {
						return err
					}
				}
			}
		}

		// 4. 生活影集
		for lifeIndex, lifeInput := range input.LifeCollections {
			title := strings.TrimSpace(lifeInput.Title)
			if title == "" {
				return fmt.Errorf("影集名称不能为空")
			}
			slug := strings.TrimSpace(lifeInput.Slug)
			if slug == "" {
				slug = fmt.Sprintf("life-%d-%d", now.Unix(), lifeIndex)
			}
			collection := model.LifeCollection{
				Slug:          slug,
				Title:         title,
				IndexLabel:    lifeInput.Index,
				CoverImageURL: lifeInput.Image,
				ImageAlt:      lifeInput.ImageAlt,
				Intro:         lifeInput.Intro,
				Caption:       lifeInput.Caption,
				Note:          lifeInput.Note,
				SortOrder:     lifeIndex,
				Images:        []model.LifeImage{},
			}
			for imgIndex, img := range lifeInput.Images {
				url := strings.TrimSpace(img.Image)
				if url == "" {
					continue
				}
				collection.Images = append(collection.Images, model.LifeImage{
					ImageURL:    url,
					Alt:         img.Alt,
					Caption:     img.Caption,
					Description: img.Description,
					SortOrder:   imgIndex,
				})
			}
			if err := tx.Create(&collection).Error; err != nil {
				return err
			}
		}

		// 5. 技术栈
		for groupIndex, groupInput := range input.TechGroups {
			title := strings.TrimSpace(groupInput.Title)
			if title == "" {
				return fmt.Errorf("技术分组名称不能为空")
			}
			group := model.TechGroup{
				Title:     title,
				SortOrder: groupIndex,
				Skills:    []model.TechSkill{},
			}
			for skillIndex, skill := range groupInput.Skills {
				name := strings.TrimSpace(skill.Name)
				if name == "" {
					continue
				}
				group.Skills = append(group.Skills, model.TechSkill{Name: name, URL: skill.URL, SortOrder: skillIndex})
			}
			if err := tx.Create(&group).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		fail(c, http.StatusBadRequest, "保存失败："+err.Error())
		return
	}
	ok(c, gin.H{"saved": true})
}
