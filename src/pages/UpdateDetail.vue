<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Sunny, Moon } from '@element-plus/icons-vue'
import { fetchUpdate, type UpdateDetailData } from '../api/blog'
import { getContentImageUrl, parseUpdateContent, siteContent } from '../composables/useManagedContent'
import { useTheme } from '../composables/useTheme'

const route = useRoute()
const router = useRouter()
const { isDark, toggle } = useTheme()

const areaTitle = computed(() => decodeURIComponent(String(route.params.area ?? '')))
const updateId = computed(() => Number(route.params.id))

const area = computed(() => siteContent.areas.find((item) => item.title === areaTitle.value))
const brief = computed(() => {
  const detail = siteContent.areaDetails[areaTitle.value]
  if (!detail) return undefined
  for (const category of detail.categories) {
    const found = category.items.find((item) => item.id === updateId.value)
    if (found) return found
  }
  return undefined
})

const detail = ref<UpdateDetailData | null>(null)
watch(updateId, async (id) => {
  detail.value = null
  if (!id) return
  try {
    const data = await fetchUpdate(id)
    if (updateId.value === id) detail.value = data
  } catch {
    // 详情接口失败时退回首页聚合中的数据
  }
}, { immediate: true })

const update = computed(() => {
  const data = detail.value
  if (data) {
    return {
      title: data.title,
      type: data.type,
      time: data.time || brief.value?.time || '',
      content: data.content ?? '',
      images: (data.images ?? []).map((image) => image.image) as (string | Blob)[],
    }
  }
  if (!brief.value) return null
  return {
    title: brief.value.title,
    type: brief.value.type,
    time: brief.value.time,
    content: brief.value.content ?? '',
    images: (brief.value.images ?? []) as (string | Blob)[],
  }
})

// 正文按文字、图片混排顺序拆成段落，支持「文字 → 图片 → 文字 → 图片」的发布结构
const contentSegments = computed(() => {
  const current = update.value
  if (!current) return []
  return parseUpdateContent(current.content, current.images)
})

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/')
  }
}
</script>

<template>
  <div class="update-detail">
    <button class="theme-toggle theme-toggle--float" @click="toggle" :aria-label="isDark ? '切换到亮色主题' : '切换到暗色主题'">
      <el-icon :size="18"><Sunny v-if="isDark" /><Moon v-else /></el-icon>
    </button>
    <header class="detail-header">
      <button class="back-btn" @click="goBack">← 返回首页</button>
      <template v-if="area">
        <div class="detail-meta">
          <span class="detail-category">{{ area.category }}</span>
          <span class="detail-breadcrumb">{{ area.title }} · 最新更新</span>
        </div>
      </template>
    </header>

    <main v-if="update" class="detail-content">
      <div class="detail-tags">
        <span class="detail-type">{{ update.type }}</span>
        <time class="detail-time">{{ update.time }}</time>
      </div>
      <h1 class="detail-title">{{ update.title }}</h1>
      <p class="detail-description" v-if="area">{{ area.description }}</p>

      <article class="detail-body">
        <template v-if="contentSegments.length">
          <template v-for="(segment, index) in contentSegments" :key="index">
            <p v-if="segment.type === 'text'" class="detail-copy">{{ segment.text }}</p>
            <figure v-else class="detail-image">
              <img :src="getContentImageUrl(segment.image)" :alt="`${update.title}图片 ${segment.imageNumber ?? index + 1}`" />
              <figcaption>{{ update.title }} · {{ String(segment.imageNumber ?? index + 1).padStart(2, '0') }}</figcaption>
            </figure>
          </template>
        </template>
        <p v-else class="detail-copy">这条记录还没有补充详细内容。</p>
      </article>
    </main>

    <main v-else class="detail-not-found">
      <h1>没有找到这条更新</h1>
      <p>可能是链接已过期，或者该模块暂无更新记录。</p>
      <button class="back-btn" @click="goBack">← 返回首页</button>
    </main>
  </div>
</template>

<style scoped>
.update-detail {
  min-height: 100vh;
  padding: 48px 24px;
  background: linear-gradient(170deg, var(--bg-start) 0%, var(--bg-end) 100%);
  color: var(--ink);
  font-family: 'DM Sans', 'Microsoft YaHei', sans-serif;
}
html.theme-dark .update-detail {
  background: linear-gradient(170deg, #0e0c09 0%, #060503 100%);
  color: var(--ink);
}

.detail-header {
  width: min(720px, 100%);
  margin: 0 auto 40px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.back-btn {
  align-self: flex-start;
  padding: 8px 16px;
  border: 1px solid rgba(193,127,62,.3);
  border-radius: 9px;
  background: rgba(193,127,62,.06);
  color: var(--accent);
  font-size: 13px;
  cursor: pointer;
  transition: all 220ms cubic-bezier(0.25,0.46,0.45,0.94);
}
.back-btn:hover {
  border-color: var(--accent); color: #fff; background: var(--accent);
  box-shadow: 0 4px 14px rgba(193,127,62,.28);
}
.back-btn:active { transform: scale(0.97); }
html.theme-dark .back-btn {
  border-color: rgba(212,167,83,.35); color: var(--accent);
  background: rgba(22,20,16,.7);
}
html.theme-dark .back-btn:hover { border-color: var(--accent); color: #1a1816; }

.detail-meta { display: flex; align-items: center; gap: 12px; }
.detail-category { color: var(--accent); font-size: 12px; font-weight: 600; font-family: var(--mono); }
.detail-breadcrumb { color: var(--muted); font-size: 12px; }

.detail-content { width: min(720px, 100%); margin: 0 auto; }

.detail-tags { display: flex; align-items: center; gap: 16px; margin-bottom: 18px; }
.detail-type { color: var(--accent); font-size: 12px; font-weight: 500; font-family: var(--mono); }
.detail-time { color: var(--muted); font-size: 12px; font-family: var(--mono); }

.detail-title { margin: 0 0 20px; font: 600 clamp(28px,4vw,42px)/1.18 Georgia, 'Songti SC', serif; letter-spacing: -.02em; color: var(--ink); }
.detail-description { margin: 0 0 32px; color: var(--muted); font-size: 13px; line-height: 1.7; }

.detail-body { padding-top: 24px; border-top: 1px solid var(--line); color: var(--ink-soft); font-size: 14px; line-height: 1.9; }
.detail-copy { margin: 0; white-space: pre-wrap; }
.detail-copy + .detail-copy, .detail-image + .detail-copy { margin-top: 24px; }
.detail-image { margin: 24px 0 0; padding: 10px; border: 1px solid var(--line); background: var(--card-bg); }
.detail-image img { display: block; width: 100%; max-height: 620px; object-fit: contain; }
.detail-image figcaption { padding: 9px 2px 0; color: var(--muted); font: 10px var(--mono); }

.detail-not-found { width: min(480px, 100%); margin: 80px auto; text-align: center; }
.detail-not-found h1 { color: var(--ink); margin-bottom: 12px; }
.detail-not-found p { color: var(--muted); margin-bottom: 24px; }
</style>
