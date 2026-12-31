<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { deleteGuestbookMessage, fetchAdminMe, loginAdmin } from '../api/blog'
import { ApiError, getToken, setToken } from '../api/http'
import { getContentImageUrl, refreshManagedContent, saveManagedContent, siteContent } from '../composables/useManagedContent'

type AdminTab = 'profile' | 'areas' | 'life' | 'tech' | 'guestbook'

const tabs: { key: AdminTab; label: string }[] = [
  { key: 'profile', label: '个人介绍' },
  { key: 'areas', label: '学习与项目' },
  { key: 'life', label: '生活影集' },
  { key: 'tech', label: '技术栈' },
  { key: 'guestbook', label: '访客留言' },
]
const isAuthenticated = ref(false)
const isCheckingAuth = ref(true)
const isLoggingIn = ref(false)
const loginForm = reactive({ username: '', password: '' })

const activeTab = ref<AdminTab>('profile')
const selectedAreaIndex = ref(0)
const selectedAreaKey = ref('')
const areaTitleDraft = ref('')
const expandedCategoryIndex = ref<number | null>(null)
const expandedUpdateKey = ref('')
const selectedLifeIndex = ref(0)
const selectedTechIndex = ref(0)
const isSaving = ref(false)
const guestbookPage = ref(1)
const guestbookPageSize = 5
const isDeletingNote = ref(false)

const selectedArea = computed(() => siteContent.areas[selectedAreaIndex.value])
const selectedAreaDetail = computed(() => selectedAreaKey.value ? siteContent.areaDetails[selectedAreaKey.value] : undefined)
const selectedLife = computed(() => siteContent.lifeCollections[selectedLifeIndex.value])
const selectedTech = computed(() => siteContent.techGroups[selectedTechIndex.value])
const guestbookPageCount = computed(() => Math.max(1, Math.ceil(siteContent.visitorNotes.length / guestbookPageSize)))
const pageNotes = computed(() => {
  const start = (guestbookPage.value - 1) * guestbookPageSize
  return siteContent.visitorNotes.slice(start, start + guestbookPageSize).map((note, index) => ({ note, index: start + index }))
})

const saveAll = async () => {
  isSaving.value = true
  try {
    await saveManagedContent()
    selectArea(Math.min(selectedAreaIndex.value, Math.max(0, siteContent.areas.length - 1)))
    ElMessage.success('内容已保存到服务器')
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '保存失败，请检查网络或登录状态')
  } finally {
    isSaving.value = false
  }
}

const setProfileImage = (key: 'avatar' | 'banner', event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file) siteContent.profile[key] = file
}

const setAreaImage = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file && selectedArea.value) selectedArea.value.image = file
}

const setLifeImage = (event: Event) => {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file && selectedLife.value) {
    selectedLife.value.image = file
    const coverImage = selectedLife.value.images?.find((image) => image.id === `${selectedLife.value?.slug}-cover`)
    if (coverImage) coverImage.image = file
  }
}

const addLifeImages = (event: Event) => {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  if (selectedLife.value && files.length) {
    selectedLife.value.images ??= []
    selectedLife.value.images.push(...files.map((file) => ({
      id: `life-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
      image: file,
      alt: file.name.replace(/\.[^.]+$/, ''),
      caption: '',
      description: '',
    })))
  }
  input.value = ''
}

const removeLifeImage = (index: number) => {
  selectedLife.value?.images?.splice(index, 1)
}

const selectArea = (index: number) => {
  selectedAreaIndex.value = index
  selectedAreaKey.value = siteContent.areas[index]?.title ?? ''
  areaTitleDraft.value = siteContent.areas[index]?.title ?? ''
  expandedCategoryIndex.value = null
  expandedUpdateKey.value = ''
}

const addArea = () => {
  let title = '新建模块'
  let suffix = 2
  while (siteContent.areas.some((area) => area.title === title)) title = `新建模块 ${suffix++}`
  const area = { number: String(siteContent.areas.length + 1).padStart(2, '0'), category: '新的分类', title, description: '补充一段介绍。', tone: 'plain', image: '' as string | Blob }
  siteContent.areas.push(area)
  siteContent.areas.forEach((item, index) => { item.number = String(index + 1).padStart(2, '0') })
  siteContent.areaDetails[title] = { title, description: area.description, categories: [] }
  selectArea(siteContent.areas.length - 1)
}

const deleteArea = () => {
  const area = selectedArea.value
  if (!area || area.coreKey) return
  delete siteContent.areaDetails[selectedAreaKey.value]
  siteContent.areas.splice(selectedAreaIndex.value, 1)
  siteContent.areas.forEach((item, index) => { item.number = String(index + 1).padStart(2, '0') })
  selectArea(Math.max(0, selectedAreaIndex.value - 1))
}

const saveArea = () => {
  const area = selectedArea.value
  const detail = selectedAreaDetail.value
  const newKey = areaTitleDraft.value.trim()
  if (!area || !detail || !newKey) {
    ElMessage.warning('模块名称不能为空')
    return
  }
  if (siteContent.areas.some((item, index) => index !== selectedAreaIndex.value && item.title.trim() === newKey)) {
    ElMessage.warning('模块名称不能重复')
    return
  }
  area.title = newKey
  detail.title = newKey
  detail.description = area.description
  if (newKey !== selectedAreaKey.value) {
    delete siteContent.areaDetails[selectedAreaKey.value]
    siteContent.areaDetails[newKey] = detail
    selectedAreaKey.value = newKey
  }
  ElMessage.success('模块内容已更新，记得保存首页内容')
}

const addCategory = () => {
  const categories = selectedAreaDetail.value?.categories
  if (!categories) return
  categories.push({ name: '新分类', description: '', items: [] })
  expandedCategoryIndex.value = categories.length - 1
  expandedUpdateKey.value = ''
}

const deleteCategory = (index: number) => {
  selectedAreaDetail.value?.categories.splice(index, 1)
  if (expandedCategoryIndex.value === index) expandedCategoryIndex.value = null
  else if (expandedCategoryIndex.value !== null && expandedCategoryIndex.value > index) expandedCategoryIndex.value--
  expandedUpdateKey.value = ''
}

const toggleCategory = (index: number) => {
  expandedCategoryIndex.value = expandedCategoryIndex.value === index ? null : index
  expandedUpdateKey.value = ''
}

const updateKey = (categoryIndex: number, updateIndex: number) => `${categoryIndex}:${updateIndex}`
const toggleUpdate = (categoryIndex: number, updateIndex: number) => {
  const key = updateKey(categoryIndex, updateIndex)
  expandedUpdateKey.value = expandedUpdateKey.value === key ? '' : key
}

const addUpdate = (categoryIndex: number) => {
  const items = selectedAreaDetail.value?.categories[categoryIndex]?.items
  if (!items) return
  items.push({ title: '', type: '学习记录', time: '', content: '', images: [], blocks: [{ id: createBlockId(), type: 'text', text: '' }] })
  expandedCategoryIndex.value = categoryIndex
  expandedUpdateKey.value = updateKey(categoryIndex, items.length - 1)
}

const deleteUpdate = (categoryIndex: number, updateIndex: number) => {
  selectedAreaDetail.value?.categories[categoryIndex]?.items.splice(updateIndex, 1)
  expandedUpdateKey.value = ''
}

const createBlockId = () => `block-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`

const addTextBlock = (categoryIndex: number, updateIndex: number) => {
  const item = selectedAreaDetail.value?.categories[categoryIndex]?.items[updateIndex]
  if (!item) return
  item.blocks ??= []
  item.blocks.push({ id: createBlockId(), type: 'text', text: '' })
}

const addImageBlocks = (categoryIndex: number, updateIndex: number, event: Event) => {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  const item = selectedAreaDetail.value?.categories[categoryIndex]?.items[updateIndex]
  if (item && files.length) {
    item.blocks ??= []
    item.blocks.push(...files.map((file) => ({ id: createBlockId(), type: 'image' as const, image: file })))
  }
  input.value = ''
}

const removeBlock = (categoryIndex: number, updateIndex: number, blockIndex: number) => {
  selectedAreaDetail.value?.categories[categoryIndex]?.items[updateIndex]?.blocks?.splice(blockIndex, 1)
}

const moveBlock = (categoryIndex: number, updateIndex: number, blockIndex: number, direction: -1 | 1) => {
  const blocks = selectedAreaDetail.value?.categories[categoryIndex]?.items[updateIndex]?.blocks
  if (!blocks) return
  const target = blockIndex + direction
  if (target < 0 || target >= blocks.length) return
  const [moved] = blocks.splice(blockIndex, 1)
  blocks.splice(target, 0, moved)
}

const addLifeCollection = () => {
  const index = siteContent.lifeCollections.length + 1
  siteContent.lifeCollections.push({ slug: `life-${Date.now()}`, title: '新的生活影集', index: String(index).padStart(2, '0'), image: '', imageAlt: '', intro: '', caption: '', note: '', images: [] })
  selectedLifeIndex.value = siteContent.lifeCollections.length - 1
}

const deleteLifeCollection = () => {
  if (!selectedLife.value) return
  siteContent.lifeCollections.splice(selectedLifeIndex.value, 1)
  selectedLifeIndex.value = Math.max(0, selectedLifeIndex.value - 1)
  siteContent.lifeCollections.forEach((item, index) => { item.index = String(index + 1).padStart(2, '0') })
}

const addTechGroup = () => {
  siteContent.techGroups.push({ title: '新技术分类', skills: [] })
  selectedTechIndex.value = siteContent.techGroups.length - 1
}

const deleteTechGroup = () => {
  if (!selectedTech.value) return
  siteContent.techGroups.splice(selectedTechIndex.value, 1)
  selectedTechIndex.value = Math.max(0, selectedTechIndex.value - 1)
}

const addSkill = () => selectedTech.value?.skills.push({ name: '', url: 'https://www.runoob.com/' })
const deleteSkill = (index: number) => selectedTech.value?.skills.splice(index, 1)

const deleteVisitorNote = async (index: number) => {
  if (isDeletingNote.value) return
  const note = siteContent.visitorNotes[index]
  if (!note?.id) {
    ElMessage.error('留言缺少 ID，无法删除')
    return
  }
  isDeletingNote.value = true
  try {
    await deleteGuestbookMessage(note.id)
    siteContent.visitorNotes.splice(index, 1)
    guestbookPage.value = Math.min(guestbookPage.value, guestbookPageCount.value)
    ElMessage.success('留言已删除')
  } catch (error) {
    ElMessage.error(error instanceof ApiError ? error.message : '删除失败，请重试')
  } finally {
    isDeletingNote.value = false
  }
}

const loadAdminContent = async () => {
  await refreshManagedContent()
  selectArea(Math.min(selectedAreaIndex.value, Math.max(0, siteContent.areas.length - 1)))
}

const handleLogin = async () => {
  if (isLoggingIn.value || isCheckingAuth.value) return
  if (!loginForm.username.trim() || !loginForm.password) {
    ElMessage.warning('请输入账号和密码')
    return
  }
  isLoggingIn.value = true
  try {
    const result = await loginAdmin(loginForm.username.trim(), loginForm.password)
    setToken(result.token)
    isAuthenticated.value = true
    loginForm.password = ''
    await loadAdminContent()
    ElMessage.success('登录成功')
  } catch (error) {
    ElMessage.error(error instanceof ApiError ? error.message : '登录失败，请稍后重试')
  } finally {
    isLoggingIn.value = false
  }
}

const handleLogout = () => {
  setToken(null)
  isAuthenticated.value = false
  loginForm.password = ''
  ElMessage.success('已退出登录')
}

onMounted(async () => {
  if (!getToken()) {
    isCheckingAuth.value = false
    return
  }
  try {
    await fetchAdminMe()
    isAuthenticated.value = true
    await loadAdminContent()
  } catch {
    setToken(null)
    isAuthenticated.value = false
  } finally {
    isCheckingAuth.value = false
  }
})
</script>

<template>
  <main v-if="!isAuthenticated" class="admin-page admin-login-page">
    <div class="admin-login-card">
      <p class="admin-kicker">PRIVATE WORKSPACE</p>
      <h1>管理端登录</h1>
      <p class="admin-login-desc">登录后可直接管理服务器上的博客内容，图片会保存到阿里云 OSS。</p>
      <label class="admin-field">账号<input v-model="loginForm.username" autocomplete="username" placeholder="管理员账号" @keyup.enter="handleLogin" /></label>
      <label class="admin-field">密码<input v-model="loginForm.password" type="password" autocomplete="current-password" placeholder="管理员密码" @keyup.enter="handleLogin" /></label>
      <button class="save-all" type="button" :disabled="isLoggingIn || isCheckingAuth" @click="handleLogin">{{ isCheckingAuth ? '检查登录状态…' : isLoggingIn ? '登录中…' : '登录管理端' }}</button>
      <router-link to="/" class="admin-exit">← 返回博客</router-link>
    </div>
  </main>

  <main v-else class="admin-page">
    <header class="admin-topbar page-width">
      <router-link to="/" class="admin-brand"><span class="admin-mark">L</span>管理工作台</router-link>
      <router-link to="/" class="admin-exit">返回博客 <span aria-hidden="true">↗</span></router-link>
    </header>

    <div class="admin-shell page-width">
      <aside class="admin-sidebar">
        <p class="admin-kicker">PRIVATE WORKSPACE</p>
        <h1>内容管理</h1>
        <nav aria-label="管理分类">
          <button v-for="tab in tabs" :key="tab.key" type="button" :class="['admin-tab', { active: activeTab === tab.key }]" @click="activeTab = tab.key">{{ tab.label }}<span>↗</span></button>
        </nav>
        <button class="save-all" type="button" :disabled="isSaving" @click="saveAll">{{ isSaving ? '保存中…' : '保存首页修改' }}</button>
        <p class="admin-local-note">内容保存在服务器数据库，图片上传至阿里云 OSS。</p>
        <button class="admin-logout" type="button" @click="handleLogout">退出登录</button>
      </aside>

      <section class="admin-content">
        <template v-if="activeTab === 'profile'">
          <header class="panel-heading"><p class="admin-kicker">PROFILE</p><h2>个人介绍</h2><p>修改首页的个人信息、简介和展示图片。</p></header>
          <div class="editor-grid two-column">
            <label class="admin-field">姓名<input v-model="siteContent.profile.name" /></label>
            <label class="admin-field">个性标签<input v-model="siteContent.profile.personality" /></label>
            <label class="admin-field">专业 / 身份<input v-model="siteContent.profile.major" /></label>
            <label class="admin-field">所在地<input v-model="siteContent.profile.location" /></label>
            <label class="admin-field full-field">当前状态<input v-model="siteContent.profile.status" /></label>
            <label class="admin-field full-field">个人签名<textarea v-model="siteContent.profile.motto" rows="2"></textarea></label>
            <label class="admin-field full-field">个人介绍<textarea v-model="siteContent.profile.introduction" rows="5"></textarea></label>
          </div>
          <div class="image-edit-grid">
            <label class="image-edit-card"><span>头像</span><img :src="getContentImageUrl(siteContent.profile.avatar)" alt="当前头像" /><input type="file" accept="image/*" @change="setProfileImage('avatar', $event)" /></label>
            <label class="image-edit-card"><span>个人横幅</span><img :src="getContentImageUrl(siteContent.profile.banner)" alt="当前个人横幅" /><input type="file" accept="image/*" @change="setProfileImage('banner', $event)" /></label>
          </div>
        </template>

        <template v-else-if="activeTab === 'areas'">
          <header class="panel-heading"><p class="admin-kicker">LEARNING · PROJECTS</p><h2>学习、项目与成就</h2><p>管理首页模块、分类和每条更新记录。</p></header>
          <p class="fixed-area-note">学习、项目、成就、写作、探索是固定模块，会一直保留。你可以修改模块内容，也可以在下面添加自定义模块。</p>
          <div class="area-editor-layout">
            <aside class="item-selector"><button v-for="(area, index) in siteContent.areas" :key="area.number" :class="{ active: selectedAreaIndex === index }" @click="selectArea(index)">{{ area.title }}</button><button class="add-item" @click="addArea">＋ 新建模块</button></aside>
            <div v-if="selectedArea && selectedAreaDetail" class="area-editor">
              <div class="editor-grid two-column">
                <label class="admin-field">模块名称<input v-model="areaTitleDraft" /></label>
                <label class="admin-field">显示类别<input v-model="selectedArea.category" /></label>
                <label class="admin-field full-field">模块介绍<textarea v-model="selectedArea.description" rows="2"></textarea></label>
                <label class="admin-field">色调<select v-model="selectedArea.tone"><option value="plain">中性</option><option value="blue">冷色</option><option value="warm">暖色</option></select></label>
                <label class="admin-field file-field">背景图片<input type="file" accept="image/*" @change="setAreaImage" /></label>
                <button class="small-action" @click="saveArea">确认名称修改</button>
                <button v-if="!selectedArea.coreKey" class="small-action danger" @click="deleteArea">删除自定义模块</button>
                <span v-else class="fixed-area-lock">固定模块 · 不可删除</span>
              </div>
              <section v-for="(category, categoryIndex) in selectedAreaDetail.categories" :key="categoryIndex" class="category-editor">
                <button type="button" class="category-summary" :aria-expanded="expandedCategoryIndex === categoryIndex" @click="toggleCategory(categoryIndex)">
                  <span class="category-summary-main"><strong>{{ category.name || '未命名分类' }}</strong><small>{{ category.items.length }} 条记录</small></span><span class="accordion-mark">{{ expandedCategoryIndex === categoryIndex ? '−' : '+' }}</span>
                </button>
                <div v-if="expandedCategoryIndex === categoryIndex" class="category-details">
                  <div class="category-title"><label class="admin-field">分类名称<input v-model="category.name" /></label><button type="button" class="text-danger" @click="deleteCategory(categoryIndex)">删除分类</button></div>
                  <label class="admin-field">分类说明<input v-model="category.description" /></label>
                  <div class="update-list-editor">
                    <article v-for="(item, itemIndex) in category.items" :key="itemIndex" class="update-record">
                      <button type="button" class="update-record-summary" :aria-expanded="expandedUpdateKey === updateKey(categoryIndex, itemIndex)" @click="toggleUpdate(categoryIndex, itemIndex)">
                        <span class="update-record-name">{{ item.title || '未命名记录' }}</span><span class="update-record-meta">{{ item.type || '未设置类型' }}<span v-if="item.time">· {{ item.time }}</span></span><span class="accordion-mark">{{ expandedUpdateKey === updateKey(categoryIndex, itemIndex) ? '−' : '+' }}</span>
                      </button>
                      <div v-if="expandedUpdateKey === updateKey(categoryIndex, itemIndex)" class="update-editor">
                        <div class="update-fields">
                          <label class="admin-field">记录标题<input v-model="item.title" placeholder="例如：刷题中的题目或阶段记录" /></label>
                          <label class="admin-field">类型<input v-model="item.type" /></label>
                          <label class="admin-field">时间<input v-model="item.time" /></label>
                          <button type="button" class="text-danger" @click="deleteUpdate(categoryIndex, itemIndex)">移除记录</button>
                        </div>
                        <div class="update-blocks">
                          <p class="update-blocks-hint">按顺序排版：文字和图片可以交替出现，用「上移 / 下移」调整先后顺序。</p>
                          <div v-for="(block, blockIndex) in item.blocks ?? []" :key="block.id" class="update-block">
                            <textarea v-if="block.type === 'text'" v-model="block.text" class="update-block-text" rows="4" placeholder="写下这一段文字，支持分段书写。"></textarea>
                            <figure v-else class="update-block-image">
                              <img :src="getContentImageUrl(block.image)" :alt="`${item.title || '记录'}图片 ${blockIndex + 1}`" />
                            </figure>
                            <div class="update-block-actions">
                              <button type="button" :disabled="blockIndex === 0" @click="moveBlock(categoryIndex, itemIndex, blockIndex, -1)">↑ 上移</button>
                              <button type="button" :disabled="blockIndex === (item.blocks?.length ?? 0) - 1" @click="moveBlock(categoryIndex, itemIndex, blockIndex, 1)">↓ 下移</button>
                              <button type="button" class="text-danger" @click="removeBlock(categoryIndex, itemIndex, blockIndex)">移除</button>
                            </div>
                          </div>
                          <div class="update-block-tools">
                            <button type="button" class="small-action" @click="addTextBlock(categoryIndex, itemIndex)">＋ 添加文字</button>
                            <label class="small-action update-block-upload">＋ 添加图片<input type="file" accept="image/*" multiple @change="addImageBlocks(categoryIndex, itemIndex, $event)" /></label>
                          </div>
                        </div>
                      </div>
                    </article>
                  </div>
                  <button type="button" class="small-action" @click="addUpdate(categoryIndex)">＋ 添加记录</button>
                </div>
              </section>
              <button class="small-action" @click="addCategory">＋ 添加分类</button>
            </div>
            <p v-else class="empty-note">还没有模块，点击“新建模块”开始添加。</p>
          </div>
        </template>

        <template v-else-if="activeTab === 'life'">
          <header class="panel-heading"><p class="admin-kicker">LIFE EXHIBITION</p><h2>生活影集</h2><p>影集会展示在首页生活模块，并生成独立的图文页面。</p></header>
          <div class="collection-editor-layout">
            <aside class="item-selector"><button v-for="(item, index) in siteContent.lifeCollections" :key="item.slug" :class="{ active: selectedLifeIndex === index }" @click="selectedLifeIndex = index">{{ item.title }}</button><button class="add-item" @click="addLifeCollection">＋ 新建影集</button></aside>
            <div v-if="selectedLife" class="collection-editor">
              <div class="collection-preview" :style="{ backgroundImage: `url('${getContentImageUrl(selectedLife.image)}')` }"></div>
              <div class="editor-grid two-column">
                <label class="admin-field">影集名称<input v-model="selectedLife.title" /></label>
                <label class="admin-field">页面路径标识<input v-model="selectedLife.slug" /></label>
                <label class="admin-field full-field">介绍<textarea v-model="selectedLife.intro" rows="2"></textarea></label>
                <label class="admin-field">图片说明标题<input v-model="selectedLife.caption" /></label>
                <label class="admin-field">图片替代文字<input v-model="selectedLife.imageAlt" /></label>
                <label class="admin-field full-field">展览文字说明<textarea v-model="selectedLife.note" rows="3"></textarea></label>
                <label class="admin-field file-field full-field">首页影集入口封面<input type="file" accept="image/*" @change="setLifeImage" /></label>
              </div>
              <section class="life-gallery-editor">
                <div class="life-gallery-editor-heading"><div><h3>影集图片</h3><p>每张图片可填写独立说明，访客点击图片后会看到大图和文字。</p></div><label class="small-action">＋ 添加多张图片<input type="file" accept="image/*" multiple @change="addLifeImages" /></label></div>
                <div v-if="selectedLife.images?.length" class="life-image-admin-grid">
                  <article v-for="(image, imageIndex) in selectedLife.images" :key="image.id" class="life-image-admin-card">
                    <img :src="getContentImageUrl(image.image)" :alt="image.alt" />
                    <div class="life-image-admin-fields">
                      <label class="admin-field">图片标题<input v-model="image.caption" placeholder="给这张图片起个名字" /></label>
                      <label class="admin-field">图片说明<textarea v-model="image.description" rows="3" placeholder="写下拍摄地点、时间或当时的想法"></textarea></label>
                      <label class="admin-field">替代文字<input v-model="image.alt" /></label>
                      <button type="button" class="text-danger" @click="removeLifeImage(imageIndex)">移除这张图片</button>
                    </div>
                  </article>
                </div>
                <p v-else class="empty-note">这个影集还没有图片。</p>
              </section>
              <button class="small-action danger" @click="deleteLifeCollection">删除这个影集</button>
            </div>
            <p v-else class="empty-note">还没有生活影集，点击“新建影集”开始添加。</p>
          </div>
        </template>

        <template v-else-if="activeTab === 'tech'">
          <header class="panel-heading"><p class="admin-kicker">TECH STACK</p><h2>技术栈</h2><p>每个链接都会显示为首页可点击的技术标签。</p></header>
          <div class="collection-editor-layout">
            <aside class="item-selector"><button v-for="(group, index) in siteContent.techGroups" :key="index" :class="{ active: selectedTechIndex === index }" @click="selectedTechIndex = index">{{ group.title }}</button><button class="add-item" @click="addTechGroup">＋ 新建分组</button></aside>
            <div v-if="selectedTech" class="tech-editor">
              <label class="admin-field">分组名称<input v-model="selectedTech.title" /></label>
              <div v-for="(skill, index) in selectedTech.skills" :key="index" class="skill-editor"><label class="admin-field">技术名称<input v-model="skill.name" /></label><label class="admin-field">教程链接<input v-model="skill.url" type="url" /></label><button class="text-danger" @click="deleteSkill(index)">移除</button></div>
              <div class="editor-actions"><button class="small-action" @click="addSkill">＋ 添加技术</button><button class="small-action danger" @click="deleteTechGroup">删除分组</button></div>
            </div>
            <p v-else class="empty-note">还没有技术栈分组。</p>
          </div>
        </template>

        <template v-else>
          <header class="panel-heading"><p class="admin-kicker">GUESTBOOK</p><h2>访客留言</h2><p>这里只展示留言，支持分页浏览和删除。</p></header>
          <div class="guestbook-summary"><span>共 {{ siteContent.visitorNotes.length }} 条留言</span><span>第 {{ guestbookPage }} / {{ guestbookPageCount }} 页</span></div>
          <div v-if="pageNotes.length" class="guestbook-admin-list">
            <article v-for="entry in pageNotes" :key="entry.index" class="guestbook-admin-item">
              <div class="guestbook-admin-meta"><strong>{{ entry.note.name }}</strong><time>{{ entry.note.date }}</time></div>
              <p>{{ entry.note.message }}</p>
              <button type="button" class="text-danger" :disabled="isDeletingNote" @click="deleteVisitorNote(entry.index)">删除留言</button>
            </article>
          </div>
          <p v-else class="empty-note">目前没有访客留言。</p>
          <nav v-if="guestbookPageCount > 1" class="guestbook-pagination" aria-label="留言分页">
            <button type="button" :disabled="guestbookPage === 1" @click="guestbookPage--">上一页</button>
            <button v-for="page in guestbookPageCount" :key="page" type="button" :class="{ active: guestbookPage === page }" @click="guestbookPage = page">{{ page }}</button>
            <button type="button" :disabled="guestbookPage === guestbookPageCount" @click="guestbookPage++">下一页</button>
          </nav>
        </template>
      </section>
    </div>
  </main>
</template>

<style scoped>
.admin-page { min-height: 100vh; padding-bottom: 60px; background: var(--bg-start); color: var(--ink); }
.admin-topbar { display: flex; align-items: center; justify-content: space-between; height: 64px; border-bottom: 1px solid var(--line); }
.admin-brand { display: inline-flex; align-items: center; gap: 9px; color: var(--ink); font-size: 13px; font-weight: 600; }
.admin-mark { display: grid; width: 27px; height: 27px; place-items: center; border-radius: 50%; background: var(--accent); color: white; }
.admin-exit { color: var(--muted); font-size: 12px; }
.admin-shell { display: grid; grid-template-columns: 205px minmax(0, 1fr); gap: 36px; padding-top: 36px; }
.admin-sidebar { position: sticky; top: 20px; align-self: start; }
.admin-kicker { margin: 0 0 9px; color: var(--accent); font: 10px var(--mono); letter-spacing: .12em; }
.admin-sidebar h1 { margin: 0 0 25px; font: 400 29px Georgia, 'Songti SC', serif; }
.admin-sidebar nav { display: grid; gap: 3px; }
.admin-tab { display: flex; align-items: center; justify-content: space-between; padding: 11px 12px; border: 0; border-radius: 3px; background: transparent; color: var(--muted); font: inherit; font-size: 12px; text-align: left; cursor: pointer; }
.admin-tab span { opacity: 0; color: var(--accent); transition: opacity 160ms ease; }
.admin-tab:hover span, .admin-tab.active span { opacity: 1; }
.admin-tab:hover, .admin-tab.active { background: var(--card-bg); color: var(--accent); }
.save-all { width: 100%; margin-top: 24px; padding: 11px; border: 0; border-radius: 999px; background: var(--accent); color: white; font: inherit; font-size: 12px; cursor: pointer; }
.save-all:disabled { opacity: .6; cursor: wait; }
.admin-local-note { margin: 10px 2px; color: var(--muted); font-size: 10px; line-height: 1.5; }
.admin-logout { margin-top: 8px; padding: 7px 12px; border: 1px solid var(--line); border-radius: 999px; background: transparent; color: var(--muted); font: inherit; font-size: 11px; cursor: pointer; transition: border-color 160ms ease, color 160ms ease; }
.admin-logout:hover { border-color: var(--accent); color: var(--accent); }
.admin-login-page { display: grid; place-items: center; padding: 24px; }
.admin-login-card { display: grid; gap: 16px; width: min(380px, 100%); padding: 34px 30px; border: 1px solid var(--card-border); border-radius: 18px; background: var(--card-bg); box-shadow: 0 18px 50px rgba(0, 0, 0, .08); }
.admin-login-card h1 { margin: 0; font: 400 30px/1.2 Georgia, 'Songti SC', serif; }
.admin-login-desc { margin: 0 0 4px; color: var(--muted); font-size: 12px; line-height: 1.7; }
.admin-login-card .save-all { margin-top: 4px; padding: 12px; }
.admin-login-card .admin-exit { justify-self: center; margin-top: 2px; }
.admin-content { min-width: 0; padding: 28px; border: 1px solid var(--card-border); background: var(--card-bg); box-shadow: var(--card-shadow, 0 10px 30px rgba(0,0,0,.05)); }
.panel-heading { margin-bottom: 24px; padding-bottom: 18px; border-bottom: 1px solid var(--line); }
.panel-heading h2 { margin: 0; font: 400 29px/1.2 Georgia, 'Songti SC', serif; }
.panel-heading > p:last-child { margin: 9px 0 0; color: var(--muted); font-size: 12px; }
.editor-grid { display: grid; gap: 14px; }
.two-column { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.admin-field { display: grid; min-width: 0; gap: 7px; color: var(--muted); font-size: 11px; }
.admin-field input, .admin-field textarea, .admin-field select { width: 100%; min-width: 0; padding: 10px 11px; border: 1px solid var(--line); border-radius: 2px; outline: 0; background: var(--bg-start); color: var(--ink); font: 13px/1.6 inherit; }
.admin-field input:focus, .admin-field textarea:focus, .admin-field select:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-glow); }
.admin-field textarea { resize: vertical; }
.full-field { grid-column: 1 / -1; }
.image-edit-grid { display: grid; grid-template-columns: 130px minmax(0, 1fr); gap: 16px; margin-top: 23px; }
.image-edit-card { display: grid; gap: 7px; color: var(--muted); font-size: 11px; cursor: pointer; }
.image-edit-card img { width: 100%; height: 100px; object-fit: cover; background: var(--pale); }
.image-edit-card input, .file-field input { width: 100%; color: var(--muted); font-size: 10px; }
.area-editor-layout, .collection-editor-layout { display: grid; grid-template-columns: 150px minmax(0, 1fr); gap: 20px; align-items: start; }
.item-selector { display: grid; gap: 5px; }
.item-selector button { padding: 9px 10px; border: 1px solid transparent; border-radius: 3px; background: transparent; color: var(--ink-soft); font: inherit; font-size: 11px; text-align: left; cursor: pointer; }
.item-selector button.active, .item-selector button:hover { border-color: var(--line); background: var(--pale); color: var(--accent); }
.item-selector button.add-item { margin-top: 5px; border: 1px dashed var(--line); color: var(--accent); text-align: center; }
.area-editor, .collection-editor, .tech-editor { display: grid; min-width: 0; gap: 16px; }
.small-action { padding: 8px 11px; border: 1px solid var(--line); border-radius: 999px; background: var(--bg-start); color: var(--ink-soft); font: inherit; font-size: 10px; cursor: pointer; }
.small-action:hover { border-color: var(--accent); color: var(--accent); }
.small-action.primary { border-color: var(--accent); background: var(--accent); color: white; }
.small-action.danger, .text-danger { color: #a44c3f; }
.text-danger { border: 0; background: transparent; font-size: 10px; cursor: pointer; }
.category-editor { overflow: hidden; border: 1px solid var(--line); background: color-mix(in srgb, var(--pale) 65%, transparent); }
.category-summary, .update-record-summary { display: flex; width: 100%; align-items: center; gap: 12px; padding: 12px 14px; border: 0; background: transparent; color: var(--ink); text-align: left; cursor: pointer; }
.category-summary { justify-content: space-between; }
.category-summary:hover, .update-record-summary:hover { background: var(--accent-glow); }
.category-summary-main { display: flex; align-items: baseline; gap: 10px; min-width: 0; }
.category-summary-main strong, .update-record-name { overflow: hidden; font-size: 12px; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.category-summary-main small { flex: none; color: var(--muted); font-size: 10px; }
.accordion-mark { flex: none; color: var(--accent); font-size: 16px; }
.category-details { display: grid; gap: 12px; padding: 0 14px 14px; }
.category-title { display: flex; align-items: end; justify-content: space-between; gap: 12px; }
.update-list-editor { display: grid; border-top: 1px solid var(--line); }
.update-record { border-bottom: 1px solid var(--line); }
.update-record-summary { display: grid; grid-template-columns: minmax(0, 1fr) auto 16px; padding: 10px 8px; }
.update-record-meta { color: var(--muted); font-size: 10px; }
.update-editor { display: grid; gap: 12px; padding: 12px; border-top: 1px solid var(--line); background: color-mix(in srgb, var(--card-bg) 80%, var(--pale)); }
.update-fields { display: grid; grid-template-columns: minmax(0, 1fr) 110px 120px auto; gap: 8px; align-items: end; }
.update-blocks { display: grid; gap: 10px; }
.update-blocks-hint { margin: 0; color: var(--muted); font-size: 10px; line-height: 1.6; }
.update-block { display: grid; gap: 8px; padding: 10px; border: 1px solid var(--line); background: color-mix(in srgb, var(--card-bg) 80%, var(--pale)); }
.update-block-text { width: 100%; min-width: 0; padding: 10px 11px; border: 1px solid var(--line); border-radius: 2px; outline: 0; background: var(--bg-start); color: var(--ink); font: 13px/1.7 inherit; resize: vertical; }
.update-block-text:focus { border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-glow); }
.update-block-image { margin: 0; overflow: hidden; border: 1px solid var(--line); background: var(--pale); }
.update-block-image img { display: block; width: 100%; max-height: 220px; object-fit: contain; }
.update-block-actions { display: flex; align-items: center; gap: 6px; }
.update-block-actions button { padding: 5px 10px; border: 1px solid var(--line); border-radius: 999px; background: transparent; color: var(--muted); font: inherit; font-size: 10px; cursor: pointer; }
.update-block-actions button:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }
.update-block-actions button:disabled { opacity: .4; cursor: default; }
.update-block-actions .text-danger { border: 0; background: transparent; color: #a44c3f; }
.update-block-tools { display: flex; flex-wrap: wrap; gap: 8px; }
.update-block-upload { position: relative; overflow: hidden; }
.update-block-upload input { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer; }
.collection-preview { min-height: 145px; background-color: var(--pale); background-position: center; background-size: cover; }
.life-gallery-editor { display: grid; gap: 14px; padding-top: 17px; border-top: 1px solid var(--line); }
.life-gallery-editor-heading { display: flex; align-items: center; justify-content: space-between; gap: 14px; }
.life-gallery-editor-heading h3 { margin: 0; color: var(--ink); font: 400 19px Georgia, 'Songti SC', serif; }
.life-gallery-editor-heading p { margin: 5px 0 0; color: var(--muted); font-size: 10px; line-height: 1.5; }
.life-gallery-editor-heading .small-action { position: relative; flex: none; overflow: hidden; }
.life-gallery-editor-heading input { position: absolute; inset: 0; width: 100%; height: 100%; opacity: 0; cursor: pointer; }
.life-image-admin-grid { display: grid; gap: 12px; }
.life-image-admin-card { display: grid; grid-template-columns: minmax(140px, .7fr) minmax(0, 1.3fr); gap: 14px; padding: 12px; border: 1px solid var(--line); background: color-mix(in srgb, var(--pale) 60%, transparent); }
.life-image-admin-card > img { width: 100%; height: 100%; min-height: 175px; max-height: 260px; object-fit: cover; background: var(--pale); }
.life-image-admin-fields { display: grid; align-content: start; gap: 10px; }
.life-image-admin-fields .text-danger { justify-self: start; }
.skill-editor { display: grid; grid-template-columns: minmax(90px, .55fr) minmax(0, 1.45fr) auto; gap: 9px; align-items: end; padding: 12px; border: 1px solid var(--line); }
.editor-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.guestbook-summary { display: flex; justify-content: space-between; gap: 12px; padding-bottom: 12px; color: var(--muted); font: 10px var(--mono); }
.guestbook-admin-list { border-top: 1px solid var(--line); }
.guestbook-admin-item { padding: 16px 2px; border-bottom: 1px solid var(--line); }
.guestbook-admin-meta { display: flex; justify-content: space-between; gap: 12px; color: var(--ink-soft); font-size: 12px; }
.guestbook-admin-meta time { color: var(--muted); font: 10px var(--mono); }
.guestbook-admin-item p { margin: 9px 0 8px; color: var(--ink-soft); font-size: 12px; line-height: 1.7; white-space: pre-wrap; }
.guestbook-admin-item .text-danger { padding: 4px 0; }
.text-danger:disabled { opacity: .5; cursor: wait; }
.guestbook-pagination { display: flex; align-items: center; justify-content: center; gap: 6px; margin-top: 20px; }
.guestbook-pagination button { min-width: 32px; height: 32px; padding: 0 9px; border: 1px solid var(--line); border-radius: 999px; background: transparent; color: var(--muted); font: inherit; font-size: 11px; cursor: pointer; }
.guestbook-pagination button:hover:not(:disabled), .guestbook-pagination button.active { border-color: var(--accent); background: var(--accent); color: #fff; }
.guestbook-pagination button:disabled { opacity: .4; cursor: default; }
.empty-note { margin: 8px 0; color: var(--muted); font-size: 11px; }
@media (max-width: 780px) {
  .admin-shell { grid-template-columns: 1fr; gap: 16px; padding-top: 20px; }
  .admin-sidebar { position: static; }
  .admin-sidebar h1 { margin-bottom: 12px; }
  .admin-sidebar nav { display: flex; overflow-x: auto; }
  .admin-tab { flex: none; }
  .save-all { width: auto; margin-top: 10px; padding-inline: 18px; }
  .admin-local-note { display: inline-block; margin-left: 10px; }
}
@media (max-width: 560px) {
  .admin-content { padding: 16px; }
  .area-editor-layout, .collection-editor-layout { grid-template-columns: 1fr; }
  .item-selector { display: flex; overflow-x: auto; }
  .item-selector button { flex: none; }
  .update-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .update-fields .text-danger { justify-self: end; }
  .life-gallery-editor-heading { align-items: flex-start; }
  .life-image-admin-card { grid-template-columns: 1fr; }
  .life-image-admin-card > img { height: 180px; }
  .update-record-summary { grid-template-columns: minmax(0, 1fr) 16px; }
  .update-record-meta { grid-column: 1; grid-row: 2; }
  .update-record-summary .accordion-mark { grid-column: 2; grid-row: 1 / span 2; }
  .two-column { grid-template-columns: 1fr; }
  .full-field { grid-column: auto; }
  .image-edit-grid { grid-template-columns: 110px minmax(0, 1fr); }
  .skill-editor { grid-template-columns: 1fr; }
}
</style>
