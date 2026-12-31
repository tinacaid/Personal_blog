package model

import "time"

// User 管理员账号表
type User struct {
	ID           uint      `gorm:"primaryKey;comment:主键ID" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex;not null;comment:登录账号" json:"username"`
	PasswordHash string    `gorm:"size:255;not null;comment:密码哈希（bcrypt）" json:"-"`
	Nickname     string    `gorm:"size:64;comment:显示昵称" json:"nickname"`
	AvatarURL    string    `gorm:"column:avatar_url;size:512;comment:头像地址" json:"avatar"`
	CreatedAt    time.Time `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt    time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// Profile 个人资料表（单行表，保存首页个人介绍）
type Profile struct {
	ID           uint      `gorm:"primaryKey;comment:主键ID" json:"id"`
	Name         string    `gorm:"size:64;comment:姓名/昵称" json:"name"`
	Personality  string    `gorm:"size:64;comment:个性标签（如 ISTJ）" json:"personality"`
	Major        string    `gorm:"size:128;comment:专业/身份" json:"major"`
	Location     string    `gorm:"size:128;comment:所在城市" json:"location"`
	Status       string    `gorm:"size:255;comment:当前状态" json:"status"`
	Motto        string    `gorm:"type:text;comment:个人签名" json:"motto"`
	Introduction string    `gorm:"type:text;comment:个人介绍" json:"introduction"`
	AvatarURL    string    `gorm:"column:avatar_url;size:512;comment:头像地址" json:"avatar"`
	BannerURL    string    `gorm:"column:banner_url;size:512;comment:个人横幅地址" json:"banner"`
	UpdatedAt    time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// Area 首页模块表（学习、项目、成就、写作、探索及自定义模块）
type Area struct {
	ID          uint           `gorm:"primaryKey;comment:主键ID" json:"id"`
	CoreKey     string         `gorm:"column:core_key;size:64;index;comment:固定模块标识（learning/projects/achievements/writing/exploration），自定义模块为空" json:"coreKey"`
	Number      string         `gorm:"size:8;comment:展示序号（01、02…）" json:"number"`
	Category    string         `gorm:"size:128;comment:模块类别说明/副标题" json:"category"`
	Title       string         `gorm:"size:128;not null;comment:模块名称" json:"title"`
	Description string         `gorm:"type:text;comment:模块介绍" json:"description"`
	Tone        string         `gorm:"size:32;comment:卡片色调（plain/blue/warm）" json:"tone"`
	ImageURL    string         `gorm:"column:image_url;size:512;comment:模块背景图地址" json:"image"`
	IsCore      bool           `gorm:"column:is_core;comment:是否为固定核心模块（固定模块不可删除）" json:"isCore"`
	SortOrder   int            `gorm:"column:sort_order;index;comment:排序值（越小越靠前）" json:"sortOrder"`
	Categories  []AreaCategory `gorm:"foreignKey:AreaID;constraint:OnDelete:CASCADE" json:"categories,omitempty"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
}

// AreaCategory 模块分类表（一个模块下的多个分类）
type AreaCategory struct {
	ID          uint      `gorm:"primaryKey;comment:主键ID" json:"id"`
	AreaID      uint      `gorm:"column:area_id;index;not null;comment:所属模块ID" json:"areaId"`
	Name        string    `gorm:"size:128;not null;comment:分类名称" json:"name"`
	Description string    `gorm:"type:text;comment:分类说明" json:"description"`
	SortOrder   int       `gorm:"column:sort_order;comment:分类排序值（越小越靠前）" json:"sortOrder"`
	Updates     []Update  `gorm:"foreignKey:CategoryID;constraint:OnDelete:CASCADE" json:"updates,omitempty"`
	CreatedAt   time.Time `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// Update 更新记录表（学习/项目等模块里的每条记录，正文与配图）
type Update struct {
	ID         uint          `gorm:"primaryKey;comment:主键ID" json:"id"`
	CategoryID uint          `gorm:"column:category_id;index;not null;comment:所属分类ID" json:"categoryId"`
	Title      string        `gorm:"size:255;not null;comment:记录标题" json:"title"`
	Type       string        `gorm:"column:type;size:64;comment:记录类型（学习笔记/项目进展/刷题练习等）" json:"type"`
	Content    string        `gorm:"type:longtext;comment:正文内容" json:"content"`
	OccurredAt time.Time     `gorm:"column:occurred_at;comment:发生时间（用于排序）" json:"occurredAt"`
	TimeLabel  string        `gorm:"column:time_label;size:64;comment:前端展示时间文案（如 今天 · 18:40、12 月 03 日）" json:"time"`
	ViewCount  int           `gorm:"column:view_count;default:0;comment:浏览次数" json:"viewCount"`
	Images     []UpdateImage `gorm:"foreignKey:UpdateID;constraint:OnDelete:CASCADE" json:"images"`
	CreatedAt  time.Time     `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt  time.Time     `gorm:"comment:更新时间" json:"updatedAt"`
}

// UpdateImage 更新记录配图表
type UpdateImage struct {
	ID        uint   `gorm:"primaryKey;comment:主键ID" json:"id"`
	UpdateID  uint   `gorm:"column:update_id;index;not null;comment:所属更新记录ID" json:"updateId"`
	ImageURL  string `gorm:"column:image_url;size:512;not null;comment:图片地址（OSS 或本地 /media 路径）" json:"image"`
	Alt       string `gorm:"size:255;comment:图片替代文字" json:"alt"`
	SortOrder int    `gorm:"column:sort_order;comment:图片排序值（越小越靠前）" json:"sortOrder"`
}

// LifeCollection 生活影集表
type LifeCollection struct {
	ID            uint        `gorm:"primaryKey;comment:主键ID" json:"id"`
	Slug          string      `gorm:"size:128;uniqueIndex;not null;comment:访问路径标识（唯一，如 city-walk）" json:"slug"`
	Title         string      `gorm:"size:128;not null;comment:影集名称" json:"title"`
	IndexLabel    string      `gorm:"column:index_label;size:8;comment:展示序号（01、02…）" json:"index"`
	CoverImageURL string      `gorm:"column:cover_image_url;size:512;comment:封面图地址" json:"image"`
	ImageAlt      string      `gorm:"column:image_alt;size:255;comment:封面图替代文字" json:"imageAlt"`
	Intro         string      `gorm:"type:text;comment:影集介绍" json:"intro"`
	Caption       string      `gorm:"size:255;comment:图片说明标题" json:"caption"`
	Note          string      `gorm:"type:text;comment:展览文字说明" json:"note"`
	SortOrder     int         `gorm:"column:sort_order;comment:影集排序值（越小越靠前）" json:"sortOrder"`
	Images        []LifeImage `gorm:"foreignKey:CollectionID;constraint:OnDelete:CASCADE" json:"images,omitempty"`
	CreatedAt     time.Time   `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt     time.Time   `gorm:"comment:更新时间" json:"updatedAt"`
}

// LifeImage 生活影集图片表
type LifeImage struct {
	ID           uint   `gorm:"primaryKey;comment:主键ID" json:"id"`
	CollectionID uint   `gorm:"column:collection_id;index;not null;comment:所属影集ID" json:"collectionId"`
	ImageURL     string `gorm:"column:image_url;size:512;not null;comment:图片地址（OSS 或本地 /media 路径）" json:"image"`
	Alt          string `gorm:"size:255;comment:图片替代文字" json:"alt"`
	Caption      string `gorm:"size:255;comment:图片标题" json:"caption"`
	Description  string `gorm:"type:text;comment:图片详细说明" json:"description"`
	SortOrder    int    `gorm:"column:sort_order;comment:图片排序值（越小越靠前）" json:"sortOrder"`
}

// TechGroup 技术栈分组表
type TechGroup struct {
	ID        uint        `gorm:"primaryKey;comment:主键ID" json:"id"`
	Title     string      `gorm:"size:128;not null;comment:技术分组名称" json:"title"`
	SortOrder int         `gorm:"column:sort_order;comment:分组排序值（越小越靠前）" json:"sortOrder"`
	Skills    []TechSkill `gorm:"foreignKey:GroupID;constraint:OnDelete:CASCADE" json:"skills"`
	CreatedAt time.Time   `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time   `gorm:"comment:更新时间" json:"updatedAt"`
}

// TechSkill 技术栈技能表
type TechSkill struct {
	ID        uint   `gorm:"primaryKey;comment:主键ID" json:"id"`
	GroupID   uint   `gorm:"column:group_id;index;not null;comment:所属技术分组ID" json:"groupId"`
	Name      string `gorm:"size:64;not null;comment:技术名称" json:"name"`
	URL       string `gorm:"column:url;size:512;comment:教程或官网链接" json:"url"`
	SortOrder int    `gorm:"column:sort_order;comment:技能排序值（越小越靠前）" json:"sortOrder"`
}

// Post 文章/最近更新表
type Post struct {
	ID            uint        `gorm:"primaryKey;comment:主键ID" json:"id"`
	Title         string      `gorm:"size:255;not null;comment:文章标题" json:"title"`
	Category      string      `gorm:"size:64;comment:文章分类（随笔/学习/生活/项目等）" json:"category"`
	Summary       string      `gorm:"type:text;comment:文章摘要" json:"summary"`
	Content       string      `gorm:"type:longtext;comment:文章正文内容" json:"content"`
	CoverImageURL string      `gorm:"column:cover_image_url;size:512;comment:文章封面图地址" json:"cover"`
	Status        string      `gorm:"size:16;default:published;index;comment:发布状态（draft 草稿 / published 已发布）" json:"status"`
	PublishedAt   *time.Time  `gorm:"column:published_at;index;comment:发布时间" json:"publishedAt"`
	ViewCount     int         `gorm:"column:view_count;default:0;comment:浏览次数" json:"viewCount"`
	Images        []PostImage `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"images,omitempty"`
	Date          string      `gorm:"-" json:"date"` // 展示用日期（非数据库字段，由发布时间格式化得到）
	CreatedAt     time.Time   `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt     time.Time   `gorm:"comment:更新时间" json:"updatedAt"`
}

// PostImage 文章配图表
type PostImage struct {
	ID        uint   `gorm:"primaryKey;comment:主键ID" json:"id"`
	PostID    uint   `gorm:"column:post_id;index;not null;comment:所属文章ID" json:"postId"`
	ImageURL  string `gorm:"column:image_url;size:512;not null;comment:图片地址（OSS 或本地 /media 路径）" json:"image"`
	Alt       string `gorm:"size:255;comment:图片替代文字" json:"alt"`
	SortOrder int    `gorm:"column:sort_order;comment:图片排序值（越小越靠前）" json:"sortOrder"`
}

// GuestbookMessage 访客留言表
type GuestbookMessage struct {
	ID        uint      `gorm:"primaryKey;comment:主键ID" json:"id"`
	Name      string    `gorm:"size:64;not null;comment:访客昵称" json:"name"`
	Content   string    `gorm:"type:text;not null;comment:留言内容" json:"message"`
	Status    string    `gorm:"size:16;default:approved;index;comment:审核状态（approved 已通过 / pending 待审核 / rejected 已拒绝）" json:"status"`
	IP        string    `gorm:"column:ip;size:64;comment:提交者IP地址" json:"-"`
	Date      string    `gorm:"-" json:"date"` // 展示用日期（非数据库字段，由创建时间格式化得到）
	CreatedAt time.Time `gorm:"comment:创建时间" json:"createdAt"`
}
