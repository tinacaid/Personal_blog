<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Sunny, Moon } from '@element-plus/icons-vue'
import { siteContent } from '../composables/useManagedContent'
import { useTheme } from '../composables/useTheme'

const props = defineProps<{ title?: string }>()
const route = useRoute()
const router = useRouter()
const { isDark, toggle } = useTheme()

const areaTitle = computed(() => decodeURIComponent(props.title ?? ''))
const area = computed(() => siteContent.areas.find((item) => item.title === areaTitle.value))
const detail = computed(() => siteContent.areaDetails[areaTitle.value])

const activeCategory = ref<string>('')

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/')
  }
}

watch(
  () => route.fullPath,
  () => {
    const q = String(route.query.category ?? '')
    if (q && detail.value?.categories.some((c) => c.name === q)) {
      activeCategory.value = q
    } else if (detail.value?.categories.length) {
      activeCategory.value = detail.value.categories[0].name
    }
  },
  { immediate: true },
)

const currentCategory = computed(() =>
  detail.value?.categories.find((c) => c.name === activeCategory.value),
)

const totalItems = computed(
  () => detail.value?.categories.reduce((acc, c) => acc + c.items.length, 0) ?? 0,
)

const selectCategory = (name: string) => {
  activeCategory.value = name
  router.replace({ name: 'area', params: route.params, query: { category: name } })
}
</script>

<template>
  <div class="area-page" :class="`area-page--${area?.tone ?? 'plain'}`">
    <button class="theme-toggle theme-toggle--float" @click="toggle" :aria-label="isDark ? '切换到亮色主题' : '切换到暗色主题'">
      <el-icon :size="18"><Sunny v-if="isDark" /><Moon v-else /></el-icon>
    </button>
    <header class="area-header">
      <button class="back-btn" @click="goBack">← 返回首页</button>
    </header>

    <main v-if="detail" class="area-main">
      <section class="area-hero">
        <p class="area-eyebrow">{{ area?.category }}</p>
        <h1>{{ areaTitle }}</h1>
        <p class="area-desc">{{ detail.description }}</p>
        <div class="area-stats">
          <span>{{ detail.categories.length }} 个分类</span>
          <span class="dot">·</span>
          <span>{{ totalItems }} 条记录</span>
        </div>
      </section>

      <div class="area-body">
        <aside class="area-sidebar">
          <button
            v-for="cat in detail.categories"
            :key="cat.name"
            :class="['cat-tab', activeCategory === cat.name ? 'cat-tab--active' : '']"
            @click="selectCategory(cat.name)"
          >
            <span class="cat-tab-name">{{ cat.name }}</span>
            <span class="cat-tab-count">{{ cat.items.length }}</span>
          </button>
        </aside>

        <section class="area-content">
          <template v-if="currentCategory">
            <header class="cat-header">
              <h2>{{ currentCategory.name }}</h2>
              <p>{{ currentCategory.description }}</p>
            </header>

            <ul class="cat-items">
              <li v-for="(item, i) in currentCategory.items" :key="item.id ?? i" class="cat-item">
                <div class="cat-item-meta">
                  <span class="cat-item-type">{{ item.type }}</span>
                  <time>{{ item.time }}</time>
                </div>
                <router-link
                  :to="`/update/${encodeURIComponent(areaTitle)}/${item.id ?? i}`"
                  class="cat-item-title"
                >
                  {{ item.title }}
                </router-link>
              </li>
            </ul>
          </template>
        </section>
      </div>
    </main>

    <main v-else class="area-not-found">
      <h1>没有找到这个模块</h1>
      <p>可能是链接已过期，或者该模块还没有创建内容。</p>
      <button class="back-btn" @click="goBack">← 返回首页</button>
    </main>
  </div>
</template>

<style scoped>
.area-page {
  min-height: 100vh;
  padding: 40px 24px 80px;
  background: linear-gradient(170deg, var(--bg-start) 0%, var(--bg-end) 100%);
  color: var(--ink);
  font-family: 'DM Sans', 'Microsoft YaHei', sans-serif;
}
html.theme-dark .area-page {
  background: linear-gradient(170deg, #0e0c09 0%, #060503 100%);
  color: var(--ink);
}
/* 卡片暖棕深灰 */
html.theme-dark .cat-tab, html.theme-dark .cat-item {
  background: var(--card-bg); border-color: var(--card-border);
  color: var(--ink);
}
html.theme-dark .cat-tab:hover, html.theme-dark .cat-item:hover { border-color: rgba(212,167,83,.3); }
html.theme-dark .cat-tab--active { background: rgba(212,167,83,.09); border-color: rgba(212,167,83,.4); }
html.theme-dark .cat-tab-count { background: rgba(212,167,83,.12); color: var(--accent); }
html.theme-dark .cat-item-title { color: var(--ink); }
html.theme-dark .cat-item-title:hover { color: var(--accent); }
html.theme-dark .back-btn {
  border-color: rgba(212,167,83,.35); color: var(--accent);
  background: rgba(212,167,83,.08);
}

.area-header { width: min(1180px, 100%); margin: 0 auto 32px; }

.back-btn {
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

.area-main { width: min(1180px, 100%); margin: 0 auto; }

.area-hero { padding-bottom: 28px; border-bottom: 1px solid var(--line); margin-bottom: 32px; }
.area-eyebrow { margin: 0 0 12px; color: var(--accent); font-size: 12px; font-weight: 600; font-family: var(--mono); }
.area-hero h1 { margin: 0 0 14px; font: 600 clamp(32px,5vw,52px)/1.15 Georgia, 'Songti SC', serif; letter-spacing: -.02em; color: var(--ink); }
.area-desc { margin: 0 0 16px; color: var(--muted); font-size: 14px; line-height: 1.7; max-width: 560px; }
.area-stats { display: flex; align-items: center; gap: 10px; color: var(--muted); font-size: 12px; font-family: var(--mono); }
.area-stats .dot { opacity: .5; }

.area-body { display: grid; grid-template-columns: 220px 1fr; gap: 40px; align-items: start; }

.area-sidebar { display: flex; flex-direction: column; gap: 6px; position: sticky; top: 40px; }
.cat-tab {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  padding: 12px 16px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--card-bg);
  color: var(--muted);
  font-size: 13px;
  cursor: pointer;
  transition: all 220ms cubic-bezier(0.25,0.46,0.45,0.94);
}
.cat-tab:hover { color: var(--ink); border-color: rgba(193,127,62,.3); }
.cat-tab--active {
  border-color: rgba(193,127,62,.4);
  background: rgba(193,127,62,.07);
  color: var(--accent);
  box-shadow: 0 2px 10px rgba(193,127,62,.12);
}
.cat-tab-name { font-weight: 500; }
.cat-tab-count {
  min-width: 26px; text-align: center;
  padding: 2px 8px; border-radius: 10px;
  background: rgba(193,127,62,.1);
  color: var(--accent); font-size: 11px; font-weight: 600; font-family: var(--mono);
}

.cat-header { margin-bottom: 24px; }
.cat-header h2 { margin: 0 0 8px; font: 500 26px/1.3 Georgia, 'Songti SC', serif; color: var(--ink); }
.cat-header p { margin: 0; color: var(--muted); font-size: 13px; }

.cat-items { list-style: none; padding: 0; margin: 0; display: grid; gap: 8px; }
.cat-item {
  padding: 14px 18px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--card-bg);
  transition: all 220ms cubic-bezier(0.25,0.46,0.45,0.94);
}
.cat-item:hover { border-color: rgba(193,127,62,.3); transform: translateX(3px); box-shadow: 0 4px 14px rgba(0,0,0,.05); }

.cat-item-meta { display: flex; align-items: center; justify-content: space-between; margin-bottom: 6px; }
.cat-item-type { color: var(--accent); font-size: 11px; font-weight: 500; font-family: var(--mono); }
.cat-item-meta time { color: var(--muted); font-size: 11px; font-family: var(--mono); }

.cat-item-title { color: var(--ink); font-size: 16px; line-height: 1.5; text-decoration: none; transition: color 220ms ease; }
.cat-item-title:hover { color: var(--accent); }

.area-not-found { text-align: center; padding-top: 120px; color: var(--muted); }
.area-not-found h1 { color: var(--ink); margin-bottom: 12px; }
.area-not-found p { margin-bottom: 24px; }

@media (max-width: 720px) {
  .area-body { grid-template-columns: 1fr; gap: 24px; }
  .area-sidebar { position: static; flex-direction: row; flex-wrap: wrap; }
  .cat-tab { flex: 0 0 auto; }
}
</style>
