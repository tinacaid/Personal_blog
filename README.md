# Personal Blog · 个人博客

一个前后端分离的个人博客 / 个人主页项目：前端基于 **Vue 3 + TypeScript + Vite + Element Plus**，后端基于 **Go + Gin + GORM + MySQL + Redis + 阿里云 OSS**  地址：http://43.136.42.104:9866/#/。

网站采用亮色米白基调与立体卡片视觉风格，包含首屏视频欢迎页、个人介绍、生活影集、技术栈、学习 / 项目 / 成就 / 写作 / 探索等模块化内容、文章更新、访客留言板以及完整的后台管理端。

## 功能特性

- **首屏欢迎页**：全屏背景视频 + 深色渐变遮罩 + 文字动画，滚动过渡进入正文。
- **个人介绍与访客留言**：展示个人信息卡片，访客可提交留言（后端审核后公开展示）。
- **最近更新**：展示最新文章 / 动态，支持分页查看列表与详情。
- **模块化内容区**：学习、项目、成就、写作、探索等模块，支持后台新增自定义模块、排序与分类管理；每条更新记录支持正文、配图与浏览量统计。
- **生活影集**：按主题分组的照片集，支持灯箱查看大图与文字说明。
- **技术栈展示**：分组展示技能标签与链接。
- **背景音乐播放器**：内置多首背景音乐可切换播放。
- **站内搜索**：支持按关键字搜索内容并查看详情。
- **后台管理端**（`/#/manage/content`）：
  - 管理员账号密码登录（bcrypt 校验 + JWT 鉴权）
  - 编辑个人资料、首页模块、分类、更新记录、生活影集、技术栈、文章
  - 图片上传至阿里云 OSS，数据库仅保存 URL
  - 留言审核与删除、文章发布 / 下架 / 删除
  - 一键保存整站首页内容
- **访问统计**：基于 Redis 统计页面浏览量（Redis 不可用时自动降级为内存计数），展示留言数与浏览量。
- **站点健康检查**：`GET /api/health` 返回服务、数据库、Redis、OSS 状态。

## 技术栈

### 前端

| 技术 | 说明 |
| --- | --- |
| Vue 3 | 组合式 API + `<script setup>` |
| TypeScript | 类型约束 |
| Vite 6 | 开发服务器与构建工具 |
| Vue Router 4 | Hash 路由 |
| Element Plus | UI 组件库（全局注册）、图标库 `@element-plus/icons-vue` |

### 后端

| 技术 | 说明 |
| --- | --- |
| Go 1.26 | 后端语言 |
| Gin | HTTP Web 框架 |
| GORM | ORM 与自动迁移（模型字段带中文注释） |
| MySQL | 业务数据存储 |
| Redis | 页面浏览计数 |
| JWT | 管理端登录鉴权 |
| 阿里云 OSS | 图片对象存储 |

## 项目结构

```text
Personal blog/
├─ index.html                 前端 HTML 入口
├─ package.json               前端依赖与脚本
├─ vite.config.ts             Vite 配置
├─ tsconfig*.json             TypeScript 配置
├─ public/
│  └─ media/                  静态媒体资源（图片、背景视频、音乐）
├─ src/
│  ├─ main.ts                 应用入口：创建 Vue、注册 Element Plus、加载全局样式
│  ├─ App.vue                 根组件（路由出口）
│  ├─ api/
│  │  ├─ http.ts              统一请求封装（API 地址、Token、错误处理、上传）
│  │  └─ blog.ts              业务接口与数据类型定义
│  ├─ components/
│  │  ├─ SiteHeader.vue       顶部导航
│  │  └─ SectionHeading.vue   区块标题
│  ├─ composables/
│  │  ├─ useManagedContent.ts 站点内容加载与状态管理
│  │  └─ useTheme.ts          主题相关逻辑
│  ├─ router/index.ts         路由配置
│  ├─ pages/
│  │  ├─ HomePage.vue         首页（欢迎页、个人介绍、留言板、最近更新等）
│  │  ├─ AreaPage.vue         模块详情页（分类与更新列表）
│  │  ├─ UpdateDetail.vue     更新记录详情页
│  │  ├─ LifeGallery.vue      生活影集页（灯箱浏览）
│  │  └─ AdminPage.vue        后台管理页
│  └─ styles/main.css         全局样式与主题变量
├─ server/
│  ├─ main.go                 后端入口：加载配置、连接数据库、迁移、启动服务
│  ├─ .env.example            环境变量示例
│  └─ internal/
│     ├─ config/              配置加载（.env）
│     ├─ database/            MySQL / Redis 连接、AutoMigrate、初始化数据
│     ├─ model/               GORM 数据模型（字段均带中文注释）
│     ├─ middleware/          CORS、JWT 鉴权中间件
│     ├─ oss/                 阿里云 OSS 上传封装
│     ├─ handler/             公开接口与管理端接口处理器
│     └─ router/              路由注册
└─ PROJECT_GUIDE.md           项目结构与开发说明
```

## 数据模型

后端启动时自动执行 `AutoMigrate`，主要数据表：

| 模型 | 说明 |
| --- | --- |
| `User` | 管理员账号（bcrypt 密码哈希） |
| `Profile` | 个人资料（单行表） |
| `Area` / `AreaCategory` | 首页模块与模块下的分类 |
| `Update` / `UpdateImage` | 更新记录及配图 |
| `LifeCollection` / `LifeImage` | 生活影集与照片 |
| `TechGroup` / `TechSkill` | 技术栈分组与技能 |
| `Post` / `PostImage` | 文章 / 最近更新及配图 |
| `GuestbookMessage` | 访客留言 |

## 快速开始

### 环境要求

- Node.js 18+（建议 20+）
- Go 1.26+
- MySQL 5.7+ / 8.0
- Redis（可选，不可用时自动降级）
- 阿里云 OSS 账号（可选，仅图片上传需要）

### 1. 启动后端

```bash
cd server
cp .env.example .env
# 编辑 .env，填写数据库、Redis、JWT、管理员账号、OSS 等配置

go mod download
go run .
```

后端默认监听 `:9881`，启动时会自动建表并写入初始化数据（管理员账号按 `.env` 中的 `ADMIN_USERNAME` / `ADMIN_PASSWORD` 创建）。

### 2. 启动前端

```bash
npm install
npm run dev
```

开发地址默认 `http://localhost:5173`。

常用脚本：

| 命令 | 说明 |
| --- | --- |
| `npm run dev` | 启动开发服务器 |
| `npm run build` | 类型检查并构建到 `dist/` |
| `npm run preview` | 本地预览构建产物 |

### 环境变量

前端可通过 `VITE_API_BASE_URL` 指定后端接口地址，未配置时使用默认地址。

后端配置见 `server/.env.example`：

| 变量 | 说明 |
| --- | --- |
| `APP_ENV` | 运行环境（development / production） |
| `SERVER_ADDR` | 监听地址，默认 `:9881` |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | MySQL 配置 |
| `REDIS_ADDR` / `REDIS_PASSWORD` / `REDIS_DB` | Redis 配置 |
| `JWT_SECRET` / `JWT_EXPIRE_HOURS` | JWT 密钥与有效期（小时） |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` | 初始化管理员账号密码 |
| `OSS_ENDPOINT` / `OSS_ACCESS_KEY_ID` / `OSS_ACCESS_KEY_SECRET` / `OSS_BUCKET` / `OSS_PUBLIC_HOST` | 阿里云 OSS 配置 |
| `CORS_ORIGINS` | 允许跨域的前端地址，逗号分隔 |

> `.env` 已被 `.gitignore` 忽略，请勿将真实密码、密钥提交到仓库。

## 接口概览

所有接口以 `/api` 为前缀，响应统一为 `{ code, message, data }`，`code = 0` 表示成功。

### 公开接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查（DB / Redis / OSS） |
| GET | `/api/home` | 首页聚合数据 |
| GET | `/api/profile` | 个人资料 |
| GET | `/api/areas/:key` | 模块详情 |
| GET | `/api/updates/:id` | 更新记录详情 |
| GET | `/api/life/collections` | 生活影集列表 |
| GET | `/api/life/collections/:slug` | 生活影集详情 |
| GET | `/api/posts` | 文章列表（分页、搜索） |
| GET | `/api/posts/:id` | 文章详情 |
| GET | `/api/guestbook` | 留言列表（分页） |
| POST | `/api/guestbook` | 提交留言 |
| POST | `/api/stats/view` | 记录一次页面浏览 |
| GET | `/api/stats` | 站点统计（留言数、浏览量） |

### 管理端接口

需先调用 `POST /api/admin/login` 获取 JWT，后续请求携带 `Authorization: Bearer <token>`：

- `GET /api/admin/me`：校验登录状态
- `POST /api/admin/upload`：上传图片至 OSS
- `PUT /api/admin/profile`、`PUT /api/admin/content`：更新个人资料 / 保存整站首页内容
- `/api/admin/areas`、`/api/admin/area-categories`、`/api/admin/updates`、`/api/admin/life-collections`、`/api/admin/tech-groups`、`/api/admin/posts`、`/api/admin/guestbook`：内容增删改查、排序与审核

## 部署说明

1. 前端执行 `npm run build`，将 `dist/` 上传至服务器（如 Nginx 静态目录），并确保 `public/media` 下资源随 `dist/` 一并部署。
2. 后端使用 `go build -o server .` 编译，在服务器上配置 `.env` 后运行，反向代理或直接暴露 `9881` 端口。
3. 在 `CORS_ORIGINS` 中加入前端访问地址，修改后重启后端生效。
4. 建议为 Nginx 配置 `mp4`、`webm`、`mp3`、图片等静态资源的长期缓存头。
5. 当前端使用 Hash 路由时，无需额外配置 history 回退规则。

## 路由说明

| 路径 | 页面 |
| --- | --- |
| `/#/` | 首页 |
| `/#/area/:title` | 模块详情 |
| `/#/update/:area/:id` | 更新记录详情 |
| `/#/life/:slug` | 生活影集 |
| `/#/manage/content` | 后台管理 |
