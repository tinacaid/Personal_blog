<script setup lang="ts">
import { ChatLineRound, Sunny, Moon } from '@element-plus/icons-vue'
import { ref } from 'vue'
import { useTheme } from '../composables/useTheme'

const { isDark, toggle } = useTheme()
const contactDialogVisible = ref(false)

const showContactMessage = () => {
  contactDialogVisible.value = true
}

const scrollTo = (id: string) => {
  // 因为用了 vue-router hash 模式，href="#id" 会被路由拦截
  // 所以手动找元素 scrollIntoView
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<template>
  <header class="site-header page-width">
    <button class="brand" @click="scrollTo('top')" aria-label="回到首页">
      <span class="brand-mark">L</span>
      <span>LIN'S SPACE</span>
    </button>
    <nav class="main-nav" aria-label="主导航">
      <button class="nav-link" @click="scrollTo('top')">首页</button>
      <button class="nav-link" @click="scrollTo('tech-stack')">技术栈</button>
      <button class="nav-link" @click="scrollTo('areas')">正在做的事</button>
      <button class="nav-link" @click="scrollTo('life')">生活</button>
      <button class="nav-link" @click="scrollTo('recent')">记录</button>
    </nav>
    <div class="header-actions">
      <button class="theme-toggle" @click="toggle" :aria-label="isDark ? '切换到亮色主题' : '切换到暗色主题'" :title="isDark ? '切换到亮色主题' : '切换到暗色主题'">
        <el-icon :size="18"><Sunny v-if="isDark" /><Moon v-else /></el-icon>
      </button>
      <el-button class="contact-button" plain round @click="showContactMessage">
        <el-icon><ChatLineRound /></el-icon> 联系我
      </el-button>
    </div>

    <el-dialog v-model="contactDialogVisible" title="联系我" width="min(360px, 92vw)" append-to-body class="guestbook-dialog contact-dialog">
      <div class="contact-dialog-body">
        <img src="/media/20261230141702_250_16.jpg" alt="联系方式" />
        <p>扫码或保存图片，欢迎和我联系。</p>
      </div>
    </el-dialog>
  </header>
</template>

<style scoped>
.site-header {
  display: flex; align-items: center; justify-content: space-between;
  position: sticky; top: 0; z-index: 40; min-height: 68px; border-bottom: 1px solid var(--line);
  padding-inline: 20px; background: color-mix(in srgb, var(--bg-start) 88%, transparent);
  backdrop-filter: blur(18px); -webkit-backdrop-filter: blur(18px);
  box-shadow: 0 8px 24px rgba(0,0,0,.08);
}
.brand {
  display: inline-flex; align-items: center; gap: 10px;
  font-size: 13px; font-weight: 700; letter-spacing: .03em; color: var(--ink);
  background: none; border: 0; padding: 0;
}
.brand-mark {
  display: grid; width: 28px; aspect-ratio: 1; place-items: center;
  border-radius: 7px; background: var(--accent); color: #fff; font-size: 14px; font-weight: 700;
}
.main-nav { display: flex; gap: 28px; color: var(--muted); font-size: 15px; font-weight: 500; }
.nav-link {
  font: inherit; color: inherit; background: transparent; border: 0; padding: 0;
  position: relative; transition: color 220ms ease;
}
.nav-link::after {
  content: ''; position: absolute; left: 0; right: 0; bottom: -6px; height: 2px;
  background: var(--accent); transform: scaleX(0); transform-origin: left;
  transition: transform 300ms cubic-bezier(.2,.7,.2,1);
}
.nav-link:hover { color: var(--ink); }
.nav-link:hover::after { transform: scaleX(1); }
.text-link { transition: color 220ms ease; }
.text-link:hover { color: var(--accent); }
.header-actions { display: flex; align-items: center; gap: 12px; }
.contact-button.el-button {
  min-height: 38px; padding-inline: 20px; border-radius: 10px;
  font-size: 13px; font-weight: 600;
  border-color: var(--accent) !important; color: #fff !important;
  background: var(--accent) !important;
  box-shadow: 0 2px 8px rgba(193,127,62,.22);
  transition: transform 200ms cubic-bezier(0.25,0.46,0.45,0.94),
              box-shadow 200ms cubic-bezier(0.25,0.46,0.45,0.94) !important;
}
.contact-button.el-button:hover {
  background: #a86a2f !important; border-color: #a86a2f !important;
  box-shadow: 0 6px 20px rgba(193,127,62,.4) !important;
  transform: scale(1.02);
}
.contact-button.el-button:active { transform: scale(0.97); transition-duration: 80ms !important; }
@media (max-width: 540px) {
  .contact-button.el-button { min-height: 34px; padding-inline: 12px; font-size: 12px; }
  .main-nav { flex: 1; min-width: 0; max-width: calc(100vw - 190px); gap: 13px; overflow-x: auto; justify-content: flex-start; scrollbar-width: none; font-size: 12px; }
  .main-nav::-webkit-scrollbar { display: none; }
  .header-actions { flex: none; }
  .site-header { min-height: 60px; gap: 10px; }
}
</style>
