package database

import (
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"personal-blog/server/internal/config"
	"personal-blog/server/internal/model"
)

type seedUpdate struct {
	Title  string
	Type   string
	Time   string
	DayAgo int
}

type seedCategory struct {
	Name        string
	Description string
	Updates     []seedUpdate
}

type seedArea struct {
	CoreKey     string
	Number      string
	Category    string
	Title       string
	Description string
	Tone        string
	Image       string
	Categories  []seedCategory
}

// Seed 首次启动时写入管理员与前端现有的示例内容，方便 /api/home 直接联调。
func Seed(db *gorm.DB, cfg *config.Config) error {
	var userCount int64
	if err := db.Model(&model.User{}).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		admin := model.User{
			Username:     cfg.AdminUsername,
			PasswordHash: string(hash),
			Nickname:     "站长",
			AvatarURL:    "/media/cat.jpg",
		}
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
		log.Printf("[info] 已创建管理员账号：%s", cfg.AdminUsername)
	}

	var profileCount int64
	if err := db.Model(&model.Profile{}).Count(&profileCount).Error; err != nil {
		return err
	}
	if profileCount == 0 {
		profile := model.Profile{
			Name:         "mei",
			Personality:  "ISTJ",
			Major:        "计算机专业",
			Location:     "成都",
			Status:       "稳定学习，持续更新",
			Motto:        "喜欢清晰的计划，也给意外留一点空间。认真做事，也认真生活。",
			Introduction: "计算机专业在读，对系统如何运转这件事一直保持好奇。这里记录我学习路上的积累——读过的书、做过的项目、解决过的问题，以及一些不那么技术性的日常。",
			AvatarURL:    "/media/cat.jpg",
			BannerURL:    "/media/banner.jpg",
		}
		if err := db.Create(&profile).Error; err != nil {
			return err
		}
	}

	var areaCount int64
	if err := db.Model(&model.Area{}).Count(&areaCount).Error; err != nil {
		return err
	}
	if areaCount == 0 {
		areas := []seedArea{
			{
				CoreKey: "learning", Number: "01", Category: "课程、阅读与刷题", Title: "学习",
				Description: "课程、阅读、刷题，以及那些终于想明白的问题。", Tone: "blue", Image: "/media/area-learning.jpg",
				Categories: []seedCategory{
					{Name: "专业学习", Description: "计算机专业的核心课程与读书笔记", Updates: []seedUpdate{
						{Title: "数据结构复习：树和图", Type: "学习笔记", Time: "今天 · 18:40", DayAgo: 0},
						{Title: "计算机网络 TCP 三次握手的理解", Type: "学习笔记", Time: "昨天 · 20:15", DayAgo: 1},
						{Title: "操作系统进程调度算法对比", Type: "学习笔记", Time: "12 月 03 日", DayAgo: 3},
					}},
					{Name: "刷题", Description: "LeetCode 每日一题 + 专项训练", Updates: []seedUpdate{
						{Title: "刷了 20 道 LeetCode 动态规划题", Type: "刷题练习", Time: "12 月 05 日", DayAgo: 2},
						{Title: "重新理解了红黑树的插入逻辑", Type: "算法笔记", Time: "12 月 03 日", DayAgo: 4},
						{Title: "本周完成了 50 道链表专题", Type: "阶段记录", Time: "11 月 28 日", DayAgo: 8},
					}},
					{Name: "考研准备", Description: "如果决定考研的话，这里记录英语、政治、数学的进度", Updates: []seedUpdate{
						{Title: "考研英语红宝书 Unit 5 完成", Type: "单词背诵", Time: "12 月 01 日", DayAgo: 6},
						{Title: "高等数学极限部分二刷", Type: "高数复习", Time: "11 月 25 日", DayAgo: 11},
					}},
					{Name: "建模与竞赛", Description: "数学建模、ACM、蓝桥杯等竞赛相关", Updates: []seedUpdate{
						{Title: "蓝桥杯省赛 Java 组准备中", Type: "竞赛准备", Time: "11 月 20 日", DayAgo: 15},
					}},
				},
			},
			{
				CoreKey: "projects", Number: "02", Category: "从想法到上线", Title: "项目",
				Description: "正在做和已经完成的项目，记录过程与结果。", Tone: "plain", Image: "/media/area-projects.jpg",
				Categories: []seedCategory{
					{Name: "个人项目", Description: "自己发起的 Side Project", Updates: []seedUpdate{
						{Title: "个人博客首页完成第一版布局", Type: "项目进展", Time: "昨天 · 21:10", DayAgo: 1},
						{Title: "Vite + Vue 3 + Element Plus 技术选型确定", Type: "技术决策", Time: "12 月 01 日", DayAgo: 5},
						{Title: "个人知识库 v0.7 功能规划", Type: "功能设计", Time: "11 月 15 日", DayAgo: 18},
					}},
					{Name: "课程项目", Description: "课程要求的小组或个人作业", Updates: []seedUpdate{
						{Title: "数据库课程设计选题：图书管理系统", Type: "开题", Time: "11 月 30 日", DayAgo: 7},
					}},
				},
			},
			{
				CoreKey: "achievements", Number: "03", Category: "学习中的里程碑", Title: "成就",
				Description: "这些是我在学习过程中取得的成就。", Tone: "warm", Image: "/media/area-achievements.jpg",
				Categories: []seedCategory{
					{Name: "课程成绩", Description: "期末考试与 GPA", Updates: []seedUpdate{
						{Title: "通过了计算机网络课程期末考试", Type: "课程成绩", Time: "11 月 25 日", DayAgo: 12},
						{Title: "本学期 GPA 3.8 / 4.0", Type: "学期总结", Time: "11 月 20 日", DayAgo: 16},
					}},
					{Name: "阶段目标", Description: "每月/每季度完成的目标", Updates: []seedUpdate{
						{Title: "完成本月算法练习计划（120 题）", Type: "阶段记录", Time: "12 月 04 日", DayAgo: 3},
					}},
				},
			},
			{
				CoreKey: "writing", Number: "04", Category: "博客与读书笔记", Title: "写作",
				Description: "技术博客与读书笔记，把思考整理成文字。", Tone: "blue", Image: "/media/area-writing.jpg",
				Categories: []seedCategory{
					{Name: "技术博客", Description: "发表在博客上的技术文章", Updates: []seedUpdate{
						{Title: "Vue 3 响应式原理从 proxy 到 effect", Type: "技术写作", Time: "12 月 02 日", DayAgo: 4},
						{Title: "整理了 Go 语言 HTTP 标准库的用法", Type: "技术总结", Time: "11 月 28 日", DayAgo: 9},
					}},
					{Name: "读书笔记", Description: "非技术类书籍的阅读记录", Updates: []seedUpdate{
						{Title: "《程序员修炼之道》读完，写了 3 页笔记", Type: "读书笔记", Time: "11 月 18 日", DayAgo: 17},
					}},
				},
			},
			{
				CoreKey: "exploration", Number: "05", Category: "新技术与新领域", Title: "探索",
				Description: "新技术、新领域、新工具，保持好奇也保持怀疑。", Tone: "plain", Image: "/media/area-exploration.jpg",
				Categories: []seedCategory{
					{Name: "新技术尝试", Description: "前沿技术与冷门技术的试玩", Updates: []seedUpdate{
						{Title: "开始研究 Rust 与 WebAssembly 的结合", Type: "新技术探索", Time: "11 月 28 日", DayAgo: 10},
						{Title: "用 Bun 跑了一遍 Node 项目", Type: "工具测评", Time: "11 月 15 日", DayAgo: 20},
					}},
					{Name: "系统设计", Description: "高并发、分布式等方向的学习", Updates: []seedUpdate{
						{Title: "在看系统设计入门：Scalable Web", Type: "读书笔记", Time: "11 月 20 日", DayAgo: 14},
					}},
				},
			},
		}

		now := time.Now()
		for areaIndex, seed := range areas {
			area := model.Area{
				CoreKey:     seed.CoreKey,
				Number:      seed.Number,
				Category:    seed.Category,
				Title:       seed.Title,
				Description: seed.Description,
				Tone:        seed.Tone,
				ImageURL:    seed.Image,
				IsCore:      true,
				SortOrder:   areaIndex,
			}
			for catIndex, catSeed := range seed.Categories {
				cat := model.AreaCategory{
					Name:        catSeed.Name,
					Description: catSeed.Description,
					SortOrder:   catIndex,
				}
				for _, updSeed := range catSeed.Updates {
					cat.Updates = append(cat.Updates, model.Update{
						Title:      updSeed.Title,
						Type:       updSeed.Type,
						Content:    fmt.Sprintf("%s\n\n这里是「%s」的详细内容，后续可以在管理端继续补充正文与图片。", updSeed.Title, updSeed.Title),
						OccurredAt: now.AddDate(0, 0, -updSeed.DayAgo),
						TimeLabel:  updSeed.Time,
						Images:     []model.UpdateImage{},
					})
				}
				area.Categories = append(area.Categories, cat)
			}
			if err := db.Create(&area).Error; err != nil {
				return err
			}
		}
	}

	var techCount int64
	if err := db.Model(&model.TechGroup{}).Count(&techCount).Error; err != nil {
		return err
	}
	if techCount == 0 {
		techGroups := []model.TechGroup{
			{Title: "前端", SortOrder: 0, Skills: []model.TechSkill{
				{Name: "HTML", URL: "https://www.runoob.com/html/html-tutorial.html"},
				{Name: "CSS", URL: "https://www.runoob.com/css/css-tutorial.html"},
				{Name: "JavaScript", URL: "https://www.runoob.com/js/js-tutorial.html"},
				{Name: "Vue 3", URL: "https://www.runoob.com/vue3/vue3-tutorial.html"},
			}},
			{Title: "后端", SortOrder: 1, Skills: []model.TechSkill{
				{Name: "Go", URL: "https://www.runoob.com/go/go-tutorial.html"},
				{Name: "Python", URL: "https://www.runoob.com/python3/python3-tutorial.html"},
				{Name: "Gin", URL: "https://www.runoob.com/go/go-tutorial.html"},
			}},
			{Title: "数据与工具", SortOrder: 2, Skills: []model.TechSkill{
				{Name: "MySQL", URL: "https://www.runoob.com/mysql/mysql-tutorial.html"},
				{Name: "Git", URL: "https://www.runoob.com/git/git-tutorial.html"},
				{Name: "Docker", URL: "https://www.runoob.com/docker/docker-tutorial.html"},
			}},
			{Title: "正在补充", SortOrder: 3, Skills: []model.TechSkill{
				{Name: "算法", URL: "https://www.runoob.com/w3cnote/ten-sorting-algorithm.html"},
				{Name: "系统设计", URL: "https://www.runoob.com/w3cnote/system-design-intro.html"},
			}},
		}
		for i := range techGroups {
			for j := range techGroups[i].Skills {
				techGroups[i].Skills[j].SortOrder = j
			}
			if err := db.Create(&techGroups[i]).Error; err != nil {
				return err
			}
		}
	}

	var postCount int64
	if err := db.Model(&model.Post{}).Count(&postCount).Error; err != nil {
		return err
	}
	if postCount == 0 {
		posts := []struct {
			Title    string
			Category string
			Date     time.Time
		}{
			{"把博客首页重新想了一遍", "随笔", time.Date(2026, 12, 6, 10, 0, 0, 0, time.Local)},
			{"数据结构复习：树和图", "学习", time.Date(2026, 12, 2, 10, 0, 0, 0, time.Local)},
			{"下雨天也要出门走走", "生活", time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)},
			{"个人知识库 v0.7", "项目", time.Date(2026, 11, 19, 10, 0, 0, 0, time.Local)},
			{"最近在听的几张专辑", "兴趣", time.Date(2026, 11, 10, 10, 0, 0, 0, time.Local)},
			{"这个月完成了什么", "月记", time.Date(2026, 10, 31, 10, 0, 0, 0, time.Local)},
		}
		for _, p := range posts {
			publishedAt := p.Date
			post := model.Post{
				Title:       p.Title,
				Category:    p.Category,
				Summary:     p.Title + " —— 最近留下来的记录。",
				Content:     fmt.Sprintf("%s\n\n这里是文章正文，可在管理端继续编辑。", p.Title),
				Status:      "published",
				PublishedAt: &publishedAt,
				Images:      []model.PostImage{},
			}
			if err := db.Create(&post).Error; err != nil {
				return err
			}
		}
	}

	var lifeCount int64
	if err := db.Model(&model.LifeCollection{}).Count(&lifeCount).Error; err != nil {
		return err
	}
	if lifeCount == 0 {
		collections := []model.LifeCollection{
			{
				Slug: "city-walk", Title: "城市散步", IndexLabel: "01", CoverImageURL: "/media/life-city-walk.jpg",
				ImageAlt: "城市散步主题插画", Intro: "沿着熟悉的街道慢慢走，把不赶时间的片刻收进相册。",
				Caption: "街角与日常", Note: "脚步放慢以后，平常路过的街景也有了新的样子。", SortOrder: 0,
				Images: []model.LifeImage{{
					ImageURL: "/media/life-city-walk.jpg", Alt: "城市散步主题插画", Caption: "街角与日常",
					Description: "脚步放慢以后，平常路过的街景也有了新的样子。",
				}},
			},
			{
				Slug: "recent-skies", Title: "最近拍到的天空", IndexLabel: "02", CoverImageURL: "/media/life-recent-skies.jpg",
				ImageAlt: "天空与远景主题插画", Intro: "留意每天不同的光线、云层和颜色，给忙碌留一小段空白。",
				Caption: "一段安静的天色", Note: "有些瞬间不需要安排，只要停下来看看就好。", SortOrder: 1,
				Images: []model.LifeImage{{
					ImageURL: "/media/life-recent-skies.jpg", Alt: "天空与远景主题插画", Caption: "一段安静的天色",
					Description: "有些瞬间不需要安排，只要停下来看看就好。",
				}},
			},
			{
				Slug: "favorite-wallpapers", Title: "喜欢的壁纸", IndexLabel: "03", CoverImageURL: "/media/life-favorite-wallpapers.jpg",
				ImageAlt: "收藏的插画壁纸", Intro: "收藏最近喜欢的画面，让喜欢的颜色和故事留在日常里。",
				Caption: "近期收藏", Note: "一张喜欢的图，也能让桌面多一点自己的气息。", SortOrder: 2,
				Images: []model.LifeImage{{
					ImageURL: "/media/life-favorite-wallpapers.jpg", Alt: "收藏的插画壁纸", Caption: "近期收藏",
					Description: "一张喜欢的图，也能让桌面多一点自己的气息。",
				}},
			},
		}
		for i := range collections {
			if err := db.Create(&collections[i]).Error; err != nil {
				return err
			}
		}
	}

	var noteCount int64
	if err := db.Model(&model.GuestbookMessage{}).Count(&noteCount).Error; err != nil {
		return err
	}
	if noteCount == 0 {
		now := time.Now()
		notes := []model.GuestbookMessage{
			{Name: "访客 A", Content: "喜欢你的首页，很安静也很有自己的感觉。", Status: "approved", CreatedAt: now},
			{Name: "小周", Content: "期待看到你的项目和学习记录。", Status: "approved", CreatedAt: now.AddDate(0, 0, -1)},
			{Name: "路过的朋友", Content: "祝你一直保持好奇，也保持热爱。", Status: "approved", CreatedAt: time.Date(2026, 12, 3, 12, 0, 0, 0, time.Local)},
		}
		for i := range notes {
			if err := db.Create(&notes[i]).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
