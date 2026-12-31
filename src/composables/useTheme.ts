import { ref, watch } from 'vue'

const STORAGE_KEY = 'blog-theme'
const DARK = 'dark'
const LIGHT = 'light'

export function useTheme() {
  const saved = localStorage.getItem(STORAGE_KEY)
  const prefersDark = window.matchMedia?.('(prefers-color-scheme: dark)').matches
  const initial = saved ?? (prefersDark ? DARK : LIGHT)
  const isDark = ref(initial === DARK)

  // 把 class 挂到 <html> 上，所有页面共享这一处
  const applyToHtml = () => {
    const el = document.documentElement
    if (isDark.value) el.classList.add('theme-dark')
    else el.classList.remove('theme-dark')
  }

  applyToHtml()

  watch(isDark, (val) => {
    localStorage.setItem(STORAGE_KEY, val ? DARK : LIGHT)
    applyToHtml()
  })

  const toggle = () => { isDark.value = !isDark.value }

  return { isDark, toggle }
}
