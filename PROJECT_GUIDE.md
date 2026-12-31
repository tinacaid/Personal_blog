# 项目结构与开发说明

本文结合当前个人博客首页，介绍文件职责、Vue 3 与 Element Plus 的用法、代码显得集中的原因，以及后续接入后端的建议。当前仍是首页原型，展示数据是前端静态示例。

## 项目文件

    personal-blog/
    ├─ index.html                 浏览器加载的 HTML 外壳
    ├─ package.json               依赖、脚本命令和项目元信息
    ├─ package-lock.json          锁定 npm 实际安装的依赖版本
    ├─ vite.config.ts             Vite 配置，启用 Vue 单文件组件插件
    ├─ tsconfig*.json             TypeScript 配置，覆盖项目引用、浏览器端和 Node 端
    ├─ cat.jpg                    首页头像图片
    ├─ southeast.jpg              全局淡化背景图片
    ├─ src/
    │  ├─ main.ts                 应用入口：创建 Vue、注册 Element Plus、加载全局样式
    │  ├─ App.vue                 根组件；未来可放路由出口
    │  ├─ components/             跨页面或重复使用的界面组件
    │  │  ├─ SiteHeader.vue       品牌、主导航和联系按钮
    │  │  └─ SectionHeading.vue   区块标题和副标题
    │  ├─ pages/                  页面级组件
    │  │  └─ HomePage.vue         首页区块的组合和少量交互
    │  ├─ data/
    │  │  └─ home.ts              当前首页静态展示数据
    │  └─ styles/
    │     └─ main.css             全局配色、布局、响应式样式和背景
    ├─ node_modules/              npm 安装的依赖，不手动编辑
    └─ dist/                      构建输出，不手动编辑

图片目前放在项目根目录并由 Vite 处理。后续可统一放入 public/images/，用 /images/cat.jpg 引用；或者放入 src/assets/ 并通过模块导入，让构建工具处理资源。

## 页面如何启动

浏览器先加载 index.html，再执行 src/main.ts。入口初始化 Vue、安装 Element Plus、加载 CSS，最后挂载 App.vue。根组件目前直接显示 HomePage.vue，首页再组合顶部栏、个人概况、技术栈、栏目卡片、生活和最近更新。

常用命令：

    npm run dev
    npm run build
    npm run preview

dev 启动开发服务；build 先运行 Vue/TypeScript 检查再生成 dist/；preview 本地预览构建产物。

## Vue 3 组件怎么读

.vue 是单文件组件，通常包含：

- script setup lang="ts"：导入组件、定义数据和方法。变量可直接在模板使用。
- template：声明页面结构。双花括号显示变量，v-for 循环列表，:prop 绑定属性，@click 绑定事件，v-if 控制显示。
- style：组件自己的样式。本项目目前把样式统一放在 src/styles/main.css。

例如 src/data/home.ts 的 techGroups 保存技术分类，HomePage.vue 用 v-for 遍历分类和技术标签。改内容时修改数据即可，不需要复制多份 HTML。列表上的 key 帮助 Vue 识别每一项并准确更新。

## Element Plus 怎么用

Element Plus 是 Vue 3 的 UI 组件库，提供按钮、卡片、标签、表单、提示和图标等组件。当前在 src/main.ts 全局注册：

    import ElementPlus from 'element-plus'
    import 'element-plus/dist/index.css'

    createApp(App).use(ElementPlus).mount('#app')

全局注册之后，模板中可直接使用 el-button、el-card、el-tag 等组件，不必逐个导入 UI 组件。Element Plus 的基础样式也在入口处加载。

图标来自独立的 @element-plus/icons-vue 包：在 script setup 中导入后，放进 el-icon 使用。当前按钮、卡片、标签和少量消息提示使用 Element Plus；布局、导航和内容排版用普通 HTML 与 CSS，以保留个人博客的视觉风格，而不是默认后台界面。

消息提示在组件脚本显式导入 ElMessage，例如 ElMessage.info('提示内容')。不要在模板直接调用没有类型声明的 $message，否则 TypeScript 会报错。

## 为什么会感觉代码有些乱

这种感觉有依据：当前目标是先把首页原型落地，结构还没有完全整理成长期扩展的形态。

1. HomePage.vue 包含很多首页区块、图标、少量交互和样式类名，是页面组合器但细节偏多。
2. 部分内容放在 src/data/home.ts，生活图片区块等数据仍在页面组件中，数据边界不统一。
3. 栏目图标通过数组下标关联，跳转还依赖中文标题判断。改动顺序或文案时容易发生意外关联。
4. 项目目前是单页原型，没有路由、API 层、统一类型和测试。页面变多后不能继续把所有内容堆进首页。
5. 一些按钮和链接是占位交互，尚未对应真实文章、相册或联系地址。

建议后续逐步形成下面的结构，不必一次引入所有工具：

    src/
    ├─ components/       跨页面复用的通用组件
    ├─ pages/            HomePage、LearningPage、LifePage 等路由页面
    ├─ features/         技术栈、文章列表、生活相册等业务区块
    ├─ data/             接后端前暂用的静态数据
    ├─ services/         HTTP 请求和 API 函数
    ├─ types/            TypeScript 数据类型
    ├─ router/           页面路由
    └─ styles/           全局样式与设计变量

例如把技术栈、生活、最近更新拆成各自的区块组件，HomePage.vue 只决定它们的顺序。只有区块有独立逻辑、需要复用或继续增长时才拆，不需要每一行都做成组件。栏目数据也应包含自己的 href 或路由名称和图标，避免依赖数组下标或中文标题。

## 后续如何接入后端

前端不直接连接数据库。后端提供 HTTP API，Vue 发请求获取 JSON。数据库连接串、密码和服务端密钥必须保留在后端，不能写进浏览器会下载到的前端代码。

推荐步骤：

1. **确定接口和数据结构**：例如 GET /api/profile、GET /api/tech-stack、GET /api/posts?limit=6、GET /api/life/highlights。管理文章或资料时再设计 POST、PUT、DELETE，并由后端检查登录权限。
2. **定义 TypeScript 类型**：在 src/types/ 声明 Profile、TechGroup、PostSummary 等数据结构。
3. **建立请求层**：用 src/services/http.ts 统一处理 API 地址、JSON、超时和错误；再用 profile.ts、posts.ts 等封装具体接口。页面调用函数，不在每个组件里散写 fetch。
4. **替换静态数据并处理状态**：每个区块处理加载中、失败、无数据和成功。只有数据需要跨多页面共享或逻辑复杂时再考虑 Pinia，不必现在就引入。
5. **配置代理和部署地址**：本地可由 Vite 把 /api 转发给后端；生产环境配置 API 地址并设置服务器反向代理或 CORS。前端环境变量最终会进入浏览器，因此不能放秘密。
6. **规划管理与图片存储**：如果要在线发布文章，需要后端登录、权限和内容管理 API。照片通常存对象存储，数据库保存图片 URL 和标题等信息。

请求层的简单示意：

    // src/services/posts.ts
    import type { PostSummary } from '../types/post'

    export async function getRecentPosts(): Promise<PostSummary[]> {
      const response = await fetch('/api/posts?limit=6')
      if (!response.ok) throw new Error('获取文章列表失败')
      return response.json() as Promise<PostSummary[]>
    }

页面负责展示，services 负责通信，后端负责业务规则、数据存取和权限。这个边界能让以后调整后端时不必重写页面。

## 当前原型的数据边界

src/data/home.ts 里的数据是静态示例，修改后需要重新构建发布；访客不能通过页面编辑并持久保存。实现在线写文章和管理内容需要后端 API 或内容管理系统。发布网站时，cat.jpg 与 southeast.jpg 也要一并部署。头像目前约 2 MB，正式发布前建议压缩成合适尺寸的 WebP 或 JPEG。

