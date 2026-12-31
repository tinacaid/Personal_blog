<script setup lang="ts">
import { ArrowLeft, ArrowRight, ChatDotRound, Compass, Connection, EditPen, Reading, Trophy, VideoPause, VideoPlay } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import SiteHeader from '../components/SiteHeader.vue'
import SectionHeading from '../components/SectionHeading.vue'
import { createGuestbook, fetchGuestbook, recordPageView } from '../api/blog'
import { ApiError } from '../api/http'
import { getContentImageUrl, siteContent, type VisitorNote } from '../composables/useManagedContent'
const jazzTrackUrl = '/media/music-jazz.mp3'
const calmTrackUrl = '/media/music-mountain.mp3'

// 把每个 area 的所有 categories 下的 items 聚合起来，首页只取前 3 条做预览
const areaPreviewItems = computed(() => {
  const map: Record<string, { id?: number; title: string; type: string; time: string }[]> = {}
  for (const [areaTitle, detail] of Object.entries(siteContent.areaDetails)) {
    const all: { id?: number; title: string; type: string; time: string }[] = []
    for (const cat of detail.categories) all.push(...cat.items)
    map[areaTitle] = all.slice(0, 3)
  }
  return map
})
const areaCategoryCount = computed(() => {
  const map: Record<string, number> = {}
  for (const [areaTitle, detail] of Object.entries(siteContent.areaDetails)) {
    map[areaTitle] = detail.categories.length
  }
  return map
})

const topicIcons = [Reading, Connection, Trophy, EditPen, Compass]
const areaCardStyle = (area: typeof siteContent.areas[number]) => {
  const imageUrl = getContentImageUrl(area.image)
  return imageUrl ? { backgroundImage: `url('${imageUrl}')` } : {}
}

const toDateKey = (date: Date) => `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
const currentMonth = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1))
const selectedDate = ref(new Date())
// 日历标记：来自后端真实更新记录的创建日期
const recordDates = computed(() => {
  const dates = new Set<string>()
  for (const detail of Object.values(siteContent.areaDetails)) {
    for (const category of detail.categories) {
      for (const item of category.items) {
        if (!item.createdAt) continue
        const date = new Date(item.createdAt)
        if (!Number.isNaN(date.getTime())) dates.add(toDateKey(date))
      }
    }
  }
  return [...dates]
})
const monthLabel = computed(() => `${currentMonth.value.getFullYear()}年 ${currentMonth.value.getMonth() + 1}月`)
const calendarDays = computed(() => {
  const year = currentMonth.value.getFullYear()
  const month = currentMonth.value.getMonth()
  const firstDay = new Date(year, month, 1)
  const mondayOffset = (firstDay.getDay() + 6) % 7
  const start = new Date(year, month, 1 - mondayOffset)
  return Array.from({ length: 42 }, (_, index) => {
    const date = new Date(start)
    date.setDate(start.getDate() + index)
    return {
      key: toDateKey(date),
      day: date.getDate(),
      inMonth: date.getMonth() === month,
      isToday: date.toDateString() === new Date().toDateString(),
    }
  })
})
const selectedDateLabel = computed(() => `${selectedDate.value.getMonth() + 1}月${selectedDate.value.getDate()}日`)
const selectedDayRecords = computed(() => recordDates.value.filter((date) => date === toDateKey(selectedDate.value)))
const shiftMonth = (amount: number) => {
  currentMonth.value = new Date(currentMonth.value.getFullYear(), currentMonth.value.getMonth() + amount, 1)
}
// 标签统计：来自后端真实的各模块更新记录数量
const tagStats = computed(() => {
  const counts: Record<string, number> = {}
  for (const [areaTitle, detail] of Object.entries(siteContent.areaDetails)) {
    const count = detail.categories.reduce((sum, category) => sum + category.items.length, 0)
    if (count > 0) counts[areaTitle] = count
  }
  const total = Object.values(counts).reduce((sum, count) => sum + count, 0) || 1
  return Object.entries(counts)
    .sort((a, b) => b[1] - a[1])
    .map(([name, count]) => ({ name, count, percent: Math.round((count / total) * 100) }))
})
const tickerWords = ['学习', '项目', '成就', '写作', '探索', '生活', '记录']

/* 滚动进度：封面淡出 + 顶部细进度条 */
const scrollProgress = ref(0)
const pageProgress = ref(0)
const updateScrollProgress = () => {
  scrollProgress.value = Math.min(window.scrollY / (window.innerHeight * 0.72), 1)
  const total = document.documentElement.scrollHeight - window.innerHeight
  pageProgress.value = total > 0 ? Math.min(window.scrollY / total, 1) : 0
}
const scrollToHome = () => {
  document.getElementById('home-content')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

/* 指针：封面视差 + 自定义光标 */
const heroX = ref(0)
const heroY = ref(0)
const cursorDot = ref<HTMLElement | null>(null)
const cursorRing = ref<HTMLElement | null>(null)
const cursorVisible = ref(false)
const cursorActive = ref(false)
const pointer = { x: 0, y: 0 }
const ring = { x: 0, y: 0, scale: 1 }
let rafId = 0
const handlePointerMove = (event: PointerEvent) => {
  pointer.x = event.clientX
  pointer.y = event.clientY
  if (!cursorVisible.value) cursorVisible.value = true
  heroX.value = (event.clientX / window.innerWidth - 0.5) * 2
  heroY.value = (event.clientY / window.innerHeight - 0.5) * 2
  const target = event.target as Element | null
  const interactive = Boolean(target?.closest?.('a, button, input, [role="button"], .magnetic, .tilt-card'))
  if (interactive !== cursorActive.value) cursorActive.value = interactive
}
const handlePointerLeave = () => { cursorVisible.value = false }
const cursorTick = () => {
  ring.x += (pointer.x - ring.x) * 0.16
  ring.y += (pointer.y - ring.y) * 0.16
  const targetScale = cursorActive.value ? 1.55 : 1
  ring.scale += (targetScale - ring.scale) * 0.14
  if (cursorDot.value) cursorDot.value.style.transform = `translate3d(${pointer.x}px, ${pointer.y}px, 0) scale(${cursorActive.value ? 0.4 : 1})`
  if (cursorRing.value) cursorRing.value.style.transform = `translate3d(${ring.x}px, ${ring.y}px, 0) scale(${ring.scale})`
  rafId = requestAnimationFrame(cursorTick)
}

/* 磁吸按钮 */
const handleMagneticMove = (event: MouseEvent) => {
  const el = event.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  const offsetX = event.clientX - rect.left - rect.width / 2
  const offsetY = event.clientY - rect.top - rect.height / 2
  el.style.setProperty('--tx', `${Math.max(-8, Math.min(8, offsetX * 0.18))}px`)
  el.style.setProperty('--ty', `${Math.max(-6, Math.min(6, offsetY * 0.22))}px`)
}
const handleMagneticLeave = (event: MouseEvent) => {
  const el = event.currentTarget as HTMLElement
  el.style.setProperty('--tx', '0px')
  el.style.setProperty('--ty', '0px')
}

/* 卡片微倾斜 + 指针高光 */
const handleTilt = (event: MouseEvent) => {
  const el = event.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  const px = (event.clientX - rect.left) / rect.width
  const py = (event.clientY - rect.top) / rect.height
  el.style.setProperty('--rx', `${(0.5 - py) * 4}deg`)
  el.style.setProperty('--ry', `${(px - 0.5) * 5}deg`)
  el.style.setProperty('--mx', `${px * 100}%`)
  el.style.setProperty('--my', `${py * 100}%`)
}
const resetTilt = (event: MouseEvent) => {
  const el = event.currentTarget as HTMLElement
  el.style.setProperty('--rx', '0deg')
  el.style.setProperty('--ry', '0deg')
}

/* 访客留言与浏览量 */
const PV_SESSION_KEY = 'mei-blog-pv-counted'
const pageViews = ref(siteContent.stats.pageViews)
const guestbookPageSize = 3
const guestbookNotes = ref<VisitorNote[]>(siteContent.visitorNotes.slice(0, guestbookPageSize))
const guestbookTotal = ref(siteContent.stats.guestbookCount || siteContent.visitorNotes.length)
const guestbookPage = ref(1)
const guestbookLoading = ref(false)
const guestbookPageCount = computed(() => Math.max(1, Math.ceil(guestbookTotal.value / guestbookPageSize)))
const loadGuestbook = async (page = guestbookPage.value) => {
  guestbookLoading.value = true
  try {
    const result = await fetchGuestbook(page, guestbookPageSize)
    guestbookNotes.value = result.list.map((note) => ({
      id: note.id,
      name: note.name,
      date: note.date,
      message: note.message,
    }))
    guestbookTotal.value = result.total
    guestbookPage.value = result.page
  } catch {
    // 接口异常时保留首页聚合里的初始留言
  } finally {
    guestbookLoading.value = false
  }
}
const changeGuestbookPage = (page: number) => {
  if (guestbookLoading.value || page < 1 || page > guestbookPageCount.value || page === guestbookPage.value) return
  void loadGuestbook(page)
}
const guestbookDialogVisible = ref(false)
const isSubmittingGuestbook = ref(false)
const guestbookForm = reactive({ name: '', message: '' })
const openGuestbookDialog = () => { guestbookDialogVisible.value = true }
const submitGuestbook = async () => {
  const name = guestbookForm.name.trim()
  const message = guestbookForm.message.trim()
  if (!name || !message) {
    ElMessage.warning('请填写昵称和留言内容')
    return
  }
  isSubmittingGuestbook.value = true
  try {
    await createGuestbook(name, message)
    guestbookDialogVisible.value = false
    guestbookForm.name = ''
    guestbookForm.message = ''
    ElMessage.success('留言已发布')
    await loadGuestbook(1)
  } catch (error) {
    ElMessage.error(error instanceof ApiError ? error.message : '留言失败，请稍后重试')
  } finally {
    isSubmittingGuestbook.value = false
  }
}

/* 实时时钟 */
const now = ref(new Date())
const clockLabel = computed(() => {
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${pad(now.value.getHours())}:${pad(now.value.getMinutes())}:${pad(now.value.getSeconds())}`
})

/* 音乐播放器 */
const musicTracks = [
  { title: 'Jazz After Hours', artist: 'Jazz · 夜色氛围', src: jazzTrackUrl },
  { title: 'The Mountain', artist: 'Calm · 静心时刻', src: calmTrackUrl },
]
const musicAudio = ref<HTMLAudioElement | null>(null)
const activeTrackIndex = ref(0)
const isMusicPlaying = ref(false)
const musicCurrentTime = ref(0)
const musicDuration = ref(0)
const activeMusicTrack = computed(() => musicTracks[activeTrackIndex.value])
const musicProgress = computed(() => musicDuration.value ? (musicCurrentTime.value / musicDuration.value) * 100 : 0)
const formatMusicTime = (seconds: number) => {
  if (!Number.isFinite(seconds)) return '00:00'
  const minutes = Math.floor(seconds / 60).toString().padStart(2, '0')
  const remainingSeconds = Math.floor(seconds % 60).toString().padStart(2, '0')
  return `${minutes}:${remainingSeconds}`
}
const toggleMusic = async () => {
  const audio = musicAudio.value
  if (!audio) return
  if (audio.paused) {
    try {
      await audio.play()
      isMusicPlaying.value = true
    } catch {
      isMusicPlaying.value = false
      ElMessage.error('音乐播放失败，请确认音频文件可用')
    }
  } else {
    audio.pause()
    isMusicPlaying.value = false
  }
}
const selectMusicTrack = async (index: number) => {
  if (index === activeTrackIndex.value) {
    await toggleMusic()
    return
  }
  activeTrackIndex.value = index
  musicCurrentTime.value = 0
  musicDuration.value = 0
  await nextTick()
  if (musicAudio.value) {
    musicAudio.value.load()
    try {
      await musicAudio.value.play()
      isMusicPlaying.value = true
    } catch {
      isMusicPlaying.value = false
      ElMessage.error('音乐切换失败，请确认音频文件可用')
    }
  }
}
const seekMusic = (event: Event) => {
  const audio = musicAudio.value
  if (!audio || !musicDuration.value) return
  const progress = Number((event.target as HTMLInputElement).value)
  audio.currentTime = (progress / 100) * musicDuration.value
  musicCurrentTime.value = audio.currentTime
}
const playNextTrack = () => selectMusicTrack((activeTrackIndex.value + 1) % musicTracks.length)
const handleTimeUpdate = (event: Event) => {
  const audio = event.target as HTMLAudioElement | null
  if (audio) musicCurrentTime.value = audio.currentTime
}
const handleLoadedMetadata = (event: Event) => {
  const audio = event.target as HTMLAudioElement | null
  if (audio) musicDuration.value = audio.duration
}

/* 封面视频：先显示静态封面图，视频可播放后再淡入切换 */
const heroVideo = ref<HTMLVideoElement | null>(null)
const videoReady = ref(false)

/* 滚动显现 */
let revealObserver: IntersectionObserver | null = null
let clockTimer: number | undefined
onMounted(() => {
  if (heroVideo.value && heroVideo.value.readyState >= 3) videoReady.value = true
  updateScrollProgress()
  window.addEventListener('scroll', updateScrollProgress, { passive: true })
  window.addEventListener('pointermove', handlePointerMove, { passive: true })
  document.documentElement.addEventListener('mouseleave', handlePointerLeave)
  rafId = requestAnimationFrame(cursorTick)
  clockTimer = window.setInterval(() => { now.value = new Date() }, 1000)
  revealObserver = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (!entry.isIntersecting) return
      entry.target.classList.add('is-visible')
      revealObserver?.unobserve(entry.target)
    })
  }, { threshold: 0.08, rootMargin: '0px 0px -30px 0px' })
  document.querySelectorAll('[data-reveal]').forEach((el) => revealObserver?.observe(el))
  // 浏览量：每个会话只记录一次，站内跳转返回首页不重复计数
  if (!sessionStorage.getItem(PV_SESSION_KEY)) {
    sessionStorage.setItem(PV_SESSION_KEY, '1')
    recordPageView()
      .then((res) => {
        pageViews.value = res.pageViews
        siteContent.stats.pageViews = res.pageViews
      })
      .catch(() => { sessionStorage.removeItem(PV_SESSION_KEY) })
  }
  void loadGuestbook(1)
})

onUnmounted(() => {
  window.removeEventListener('scroll', updateScrollProgress)
  window.removeEventListener('pointermove', handlePointerMove)
  document.documentElement.removeEventListener('mouseleave', handlePointerLeave)
  cancelAnimationFrame(rafId)
  if (clockTimer) window.clearInterval(clockTimer)
  revealObserver?.disconnect()
})
</script>

<template>
  <div id="top" class="home-page">
    <div class="scroll-progress" aria-hidden="true"><span :style="{ transform: `scaleX(${pageProgress})` }"></span></div>
    <div ref="cursorDot" class="cursor-dot" :class="{ 'is-visible': cursorVisible, 'is-active': cursorActive }" aria-hidden="true"></div>
    <div ref="cursorRing" class="cursor-ring" :class="{ 'is-visible': cursorVisible, 'is-active': cursorActive }" aria-hidden="true"></div>

    <section class="welcome-cover" :style="{ '--cover-progress': scrollProgress, '--mx': heroX, '--my': heroY }" aria-label="个人博客欢迎页面">
      <img class="welcome-poster" src="https://meihanwen20.oss-cn-chengdu.aliyuncs.com/jingt.png" alt="" aria-hidden="true" />
      <video ref="heroVideo" class="welcome-video" :class="{ 'is-ready': videoReady }" src="/media/hero-video.mp4" autoplay muted loop playsinline preload="auto" aria-hidden="true" @canplay="videoReady = true"></video>
      <div class="cover-tint" aria-hidden="true"></div>
      <div class="cover-spot" aria-hidden="true"></div>
      <div class="cover-grain" aria-hidden="true"></div>

      <div class="cover-frame">
        <div class="cover-copy">
          <p class="cover-eyebrow w-rise" style="--delay: .05s"><span class="eyebrow-dot"></span>PORTFOLIO · {{ siteContent.profile.major }}</p>
          <h1 class="cover-title">
            <span class="title-mask"><span class="w-rise" style="--delay: .15s">你好，我是 <em>{{ siteContent.profile.name }}</em>。</span></span>
          </h1>
          <p class="cover-subtitle w-rise" style="--delay: .3s">认真学习，也认真生活。</p>
          <p class="cover-desc w-rise" style="--delay: .42s">计算机专业在读，把学习、项目和日常认真记录下来。喜欢清晰的计划，也给意外留一点空间。</p>
          <div class="cover-actions w-rise" style="--delay: .55s">
            <button type="button" class="btn-ink magnetic" @mousemove="handleMagneticMove" @mouseleave="handleMagneticLeave" @click="scrollToHome">
              <span>进入主页</span><i aria-hidden="true">→</i>
            </button>
            <div class="cover-meta">
              <span class="meta-label">LOCAL TIME</span><span class="meta-value">{{ clockLabel }}</span>
              <span class="meta-sep" aria-hidden="true"></span>
              <span class="meta-label">{{ siteContent.profile.location }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="cover-orb" aria-hidden="true">
        <svg viewBox="0 0 120 120">
          <defs><path id="orb-circle" d="M60,60 m-43,0 a43,43 0 1,1 86,0 a43,43 0 1,1 -86,0" /></defs>
          <text><textPath href="#orb-circle">OPEN TO LEARNING · STAY CURIOUS · </textPath></text>
        </svg>
        <span>✦</span>
      </div>

      <a class="scroll-cue" href="#home-content" aria-label="向下滚动进入主页" @click.prevent="scrollToHome">
        <span class="scroll-line" aria-hidden="true"></span><span>SCROLL</span>
      </a>
    </section>

    <div id="home-content" class="home-content">
      <SiteHeader />
      <main class="page-width">
        <section class="hero section-block" aria-label="个人信息与访客留言">
          <el-card class="profile-card tilt-card" shadow="never" data-reveal @mousemove="handleTilt" @mouseleave="resetTilt">
            <div class="profile-banner">
              <img :src="getContentImageUrl(siteContent.profile.banner)" alt="" aria-hidden="true" />
              <div class="banner-veil" aria-hidden="true"></div>
              <span class="banner-label">PROFILE — 001</span>
            </div>
            <div class="profile-body">
              <div class="profile-head">
                <img class="profile-avatar" :src="getContentImageUrl(siteContent.profile.avatar)" :alt="`${siteContent.profile.name} 的头像`" />
                <div class="profile-name">
                  <p class="card-kicker">ABOUT ME</p>
                  <h2>{{ siteContent.profile.name }} <span>/ {{ siteContent.profile.personality }}</span></h2>
                  <p class="profile-motto">{{ siteContent.profile.motto }}</p>
                </div>
              </div>
              <p class="profile-introduction">{{ siteContent.profile.introduction }}</p>
              <dl class="profile-facts">
                <div><dt>身份</dt><dd>{{ siteContent.profile.major }}</dd></div>
                <div><dt>所在地</dt><dd>{{ siteContent.profile.location }}</dd></div>
                <div><dt>当前状态</dt><dd>{{ siteContent.profile.status }}</dd></div>
              </dl>
            </div>
          </el-card>

          <aside class="guestbook-panel" aria-labelledby="hero-title" data-reveal style="--d: 120ms">
            <div class="guestbook-cover">
              <img src="/media/guestbook-cover.jpg" alt="" aria-hidden="true" />
              <div class="banner-veil" aria-hidden="true"></div>
            </div>
            <div class="guestbook-head">
              <div><p class="card-kicker">GUESTBOOK</p><h2 id="hero-title">路过的人说</h2></div>
              <div class="guestbook-stats">
                <span class="guestbook-count">{{ guestbookTotal }} 条留言</span>
                <span class="guestbook-pv">
                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>
                  {{ pageViews.toLocaleString() }} 次浏览
                </span>
              </div>
            </div>
            <p class="guestbook-description">路过的人留下的话，会直接保存在博客里。</p>
            <div class="visitor-list" :class="{ 'is-loading': guestbookLoading }">
              <article v-for="(note, index) in guestbookNotes" :key="note.id ?? index" class="visitor-note">
                <span class="visitor-avatar" aria-hidden="true">{{ note.name.slice(0, 1) }}</span>
                <div class="visitor-content">
                  <div class="visitor-meta"><strong>{{ note.name }}</strong><time>{{ note.date }}</time></div>
                  <p>{{ note.message }}</p>
                </div>
              </article>
              <p v-if="!guestbookNotes.length" class="visitor-empty">还没有留言，来做第一个留下的话吧。</p>
            </div>
            <div v-if="guestbookPageCount > 1" class="guestbook-pager" aria-label="留言分页">
              <button type="button" :disabled="guestbookLoading || guestbookPage <= 1" @click="changeGuestbookPage(guestbookPage - 1)">← 上一页</button>
              <span>{{ guestbookPage }} / {{ guestbookPageCount }}</span>
              <button type="button" :disabled="guestbookLoading || guestbookPage >= guestbookPageCount" @click="changeGuestbookPage(guestbookPage + 1)">下一页 →</button>
            </div>
            <el-button class="guestbook-button" round @click="openGuestbookDialog">留下你的话 <span aria-hidden="true">→</span></el-button>
          </aside>
        </section>

        <section id="recent" class="section-block recent-section" aria-labelledby="recent-title">
          <div class="recent-panel">
            <div class="recent-head">
              <div class="recent-heading">
                <p class="card-kicker">LATEST UPDATES</p>
                <h2 id="recent-title">最近更新</h2>
              </div>
              <p class="recent-desc">最近留下来的学习、项目与生活片段</p>
            </div>
            <div class="post-grid" role="list">
              <router-link v-for="(post, index) in siteContent.recentPosts" :key="post.id ?? index" :to="`/update/${encodeURIComponent(post.category)}/${post.id}`" class="post-row" role="listitem" data-reveal :style="{ '--d': `${index * 50}ms` }">
                <time>{{ post.date }}</time><h3>{{ post.title }}</h3><el-tag size="small" effect="plain">{{ post.category }}</el-tag><span class="post-arrow" aria-hidden="true"><el-icon><ArrowRight /></el-icon></span>
              </router-link>
            </div>
          </div>
        </section>

        <div class="ticker-band" aria-hidden="true" data-reveal>
          <div class="ticker-track">
            <span v-for="n in 2" :key="n" class="ticker-group">
              <template v-for="word in tickerWords" :key="`${n}-${word}`"><b>{{ word }}</b><i>·</i></template>
            </span>
          </div>
        </div>

        <section id="daily-tools" class="section-block daily-tools-section" aria-labelledby="daily-tools-title">
          <SectionHeading id="daily-tools-title" index="01" title="日常记录" description="把每天的计划、标签和声音放在一起" data-reveal />
          <div class="daily-tools-grid">
            <el-card class="calendar-widget" shadow="never" data-reveal>
              <div class="widget-heading">
                <div><p class="widget-kicker">CALENDAR</p><h3>{{ monthLabel }}</h3></div>
                <div class="widget-actions">
                  <button type="button" class="icon-button" aria-label="上个月" @click="shiftMonth(-1)"><el-icon><ArrowLeft /></el-icon></button>
                  <button type="button" class="icon-button" aria-label="下个月" @click="shiftMonth(1)"><el-icon><ArrowRight /></el-icon></button>
                </div>
              </div>
              <div class="calendar-week"><span v-for="day in ['一','二','三','四','五','六','日']" :key="day">{{ day }}</span></div>
              <div class="calendar-grid">
                <button v-for="day in calendarDays" :key="day.key" type="button" :class="['calendar-day', { 'is-other-month': !day.inMonth, 'is-today': day.isToday, 'has-record': recordDates.includes(day.key), 'is-selected': toDateKey(selectedDate) === day.key }]" @click="selectedDate = new Date(`${day.key}T12:00:00`)"><span class="cd-num">{{ day.day }}</span><span v-if="recordDates.includes(day.key)" class="cd-dot"></span></button>
              </div>
              <div class="calendar-footer"><span>{{ selectedDateLabel }} · {{ selectedDayRecords.length }} 条记录</span><span class="record-dot"></span></div>
            </el-card>

            <el-card class="music-widget" shadow="never" data-reveal style="--d: 100ms">
              <img class="music-cover" src="/media/music-cover.png" alt="" aria-hidden="true" />
              <audio ref="musicAudio" :src="activeMusicTrack.src" preload="metadata" @timeupdate="handleTimeUpdate" @loadedmetadata="handleLoadedMetadata" @play="isMusicPlaying = true" @pause="isMusicPlaying = false" @ended="playNextTrack"></audio>
              <div class="music-disc" :class="{ 'is-playing': isMusicPlaying }" aria-hidden="true"></div>
              <div class="music-info">
                <p class="widget-kicker">NOW PLAYING</p>
                <h3>{{ activeMusicTrack.title }}</h3>
                <p class="music-desc">{{ activeMusicTrack.artist }}</p>
                <div class="music-row">
                  <div class="music-switcher" aria-label="选择音乐"><button v-for="(track, index) in musicTracks" :key="track.src" type="button" :class="{ active: activeTrackIndex === index }" :aria-label="`播放 ${track.title}`" @click="selectMusicTrack(index)">{{ index + 1 }}</button><span>{{ activeMusicTrack.title }}</span></div>
                  <div class="music-eq" :class="{ 'is-playing': isMusicPlaying }" aria-hidden="true"><span v-for="n in 4" :key="n"></span></div>
                </div>
                <div class="music-progress"><input type="range" min="0" max="100" step="0.1" :value="musicProgress" aria-label="音乐播放进度" @input="seekMusic" /><span :style="{ width: `${musicProgress}%` }"></span></div>
                <div class="music-time"><span>{{ formatMusicTime(musicCurrentTime) }}</span><span>{{ formatMusicTime(musicDuration) }}</span></div>
              </div>
              <button type="button" class="play-button" :aria-label="isMusicPlaying ? '暂停音乐' : '播放音乐'" @click="toggleMusic"><el-icon><VideoPause v-if="isMusicPlaying" /><VideoPlay v-else /></el-icon></button>
            </el-card>

            <el-card class="tag-widget" shadow="never" data-reveal style="--d: 200ms">
              <div class="widget-heading"><div><p class="widget-kicker">TAG INDEX</p><h3>标签统计</h3></div><el-icon class="widget-icon"><Connection /></el-icon></div>
              <div class="tag-stat-list"><div v-for="tag in tagStats" :key="tag.name" class="tag-stat-row"><div class="tag-stat-head"><span># {{ tag.name }}</span><strong>{{ tag.count }}</strong></div><div class="tag-track"><span :style="{ width: `${tag.percent}%` }"></span></div></div></div>
              <p class="widget-caption">按模块统计真实的更新记录数量。</p>
            </el-card>
          </div>
        </section>

        <section id="tech-stack" class="section-block" aria-labelledby="tech-title">
          <SectionHeading id="tech-title" index="02" title="我的技术栈" description="正在使用和学习的工具" data-reveal />
          <div class="tech-layout">
            <div class="tech-intro" data-reveal>
              <p class="eyebrow">技术栈 · 持续更新</p>
              <h3>把知识变成<br />能运行的东西。</h3>
              <p>技术栈会随着项目和学习持续更新。</p>
              <span class="tech-intro-mark" aria-hidden="true">✦</span>
            </div>
            <div class="tech-groups">
              <el-card v-for="(group, groupIndex) in siteContent.techGroups" :key="groupIndex" class="tech-card" shadow="never" data-reveal :style="{ '--d': `${groupIndex * 80}ms` }">
                <h3>{{ group.title }}</h3>
                <div class="skill-tags"><a v-for="skill in group.skills" :key="skill.name" class="skill-link" :href="skill.url" target="_blank" rel="noopener noreferrer" :aria-label="`在菜鸟教程中学习 ${skill.name}`"><el-tag effect="light">{{ skill.name }}</el-tag></a></div>
              </el-card>
            </div>
          </div>
        </section>

        <section id="areas" class="section-block" aria-labelledby="areas-title">
          <SectionHeading id="areas-title" index="03" title="我正在做的事" description="学习、项目和成就，各有自己的位置" data-reveal />
          <div class="topic-stream">
            <div v-for="(area, index) in siteContent.areas" :key="area.number" class="topic-row" data-reveal :style="{ '--d': `${index * 50}ms` }">
              <el-card :class="['area-card', 'topic-card', `area-${area.tone}`]" shadow="never" :style="areaCardStyle(area)">
                <div class="area-meta"><span>{{ area.category }}</span><span class="area-icon"><el-icon><component :is="topicIcons[index % topicIcons.length]" /></el-icon></span></div>
                <h3>{{ area.title }}</h3><p>{{ area.description }}</p>
                <span class="area-watermark" aria-hidden="true">{{ area.number }}</span>
              </el-card>
              <div class="topic-update">
                <div class="update-line"><span>LATEST UPDATES</span><span class="update-count">{{ areaPreviewItems[area.title]?.length ?? 0 }} 条 · {{ areaCategoryCount[area.title] ?? 0 }} 个分类</span></div>
                <ul class="update-list">
                  <li v-for="(u, i) in areaPreviewItems[area.title]" :key="i" class="update-item">
                    <div class="update-item-head"><span class="update-type">{{ u.type }}</span><time>{{ u.time }}</time></div>
                    <router-link :to="`/update/${encodeURIComponent(area.title)}/${u.id ?? i}`" class="update-item-title">{{ u.title }}</router-link>
                  </li>
                </ul>
                <router-link :to="`/area/${encodeURIComponent(area.title)}`" class="area-more-link">查看更多分类 <span class="link-arrow" aria-hidden="true"><el-icon><ArrowRight /></el-icon></span></router-link>
              </div>
            </div>
          </div>
        </section>

        <section id="life" class="section-block" aria-labelledby="life-title">
          <SectionHeading id="life-title" index="04" title="生活模块" description="和学习分开，慢慢记录日常" data-reveal />
          <div class="life-layout">
            <div class="life-note" data-reveal>
              <div class="life-note-banner">
                <img src="/media/life-note.jpg" alt="" aria-hidden="true" />
              </div>
              <div class="life-note-body">
                <el-icon><ChatDotRound /></el-icon><h3>也要记得，认真生活。</h3><p>以后可以按旅行、日常、兴趣等主题慢慢细分。照片是可选的，先从愿意分享的片段开始。</p>
                <router-link class="life-note-link" to="/life">浏览生活影集 <span aria-hidden="true">→</span></router-link>
              </div>
            </div>
            <div class="life-photo-grid" aria-label="生活照片主题">
              <router-link v-for="(collection, index) in siteContent.lifeCollections" :key="collection.slug" :to="`/life/${collection.slug}`" :class="['life-photo', `life-photo--${index + 1}`]" data-reveal :style="{ '--d': `${index * 80}ms` }">
                <span class="life-photo-media" :style="{ backgroundImage: `url('${getContentImageUrl(collection.image)}')` }" aria-hidden="true"></span>
                <span class="life-photo-index">{{ collection.index }} / {{ String(siteContent.lifeCollections.length).padStart(2, '0') }}</span>
                <span class="life-photo-title">{{ collection.title }}</span>
                <span class="life-photo-caption">打开影集 <i aria-hidden="true">→</i></span>
              </router-link>
            </div>
          </div>
        </section>

      </main>
      <footer class="site-footer page-width"><span>© 2026 {{ siteContent.profile.name }}'s Space</span><span>保持清醒，也保持好奇。</span></footer>
    </div>

    <el-dialog v-model="guestbookDialogVisible" title="留下你的话" width="min(460px, 92vw)" append-to-body class="guestbook-dialog">
      <div class="guestbook-form">
        <p class="guestbook-form-note">写下一句话，它会出现在首页的留言墙上。</p>
        <label class="guestbook-field"><span>昵称</span><input v-model="guestbookForm.name" maxlength="30" placeholder="怎么称呼你" /></label>
        <label class="guestbook-field"><span>留言</span><textarea v-model="guestbookForm.message" maxlength="500" rows="4" placeholder="想说的话"></textarea></label>
        <p class="guestbook-form-count">{{ guestbookForm.message.length }} / 500</p>
      </div>
      <template #footer>
        <div class="guestbook-dialog-actions">
          <button type="button" class="guestbook-cancel" @click="guestbookDialogVisible = false">取消</button>
          <button type="button" class="guestbook-submit" :disabled="isSubmittingGuestbook" @click="submitGuestbook">{{ isSubmittingGuestbook ? '发布中…' : '发布留言' }}</button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
/* ============ Tokens ============ */
.home-page {
  --paper: #f6f3ed;
  --paper-2: #efebe3;
  --card: #fffdf9;
  --ink: #171614;
  --ink-soft: #48423b;
  --muted: #8c8378;
  --line: rgba(23, 22, 20, .11);
  --accent: #d9512c;
  --accent-deep: #b83f1f;
  --accent-soft: rgba(217, 81, 44, .08);
  --tone-1: #efe5d5;
  --tone-2: #e4e9dd;
  --tone-3: #f0dfd5;
  --serif: 'Noto Serif SC', 'Instrument Serif', 'Songti SC', 'STSong', Georgia, serif;
  --latin-serif: 'Instrument Serif', 'Noto Serif SC', Georgia, serif;
  --sans: 'Manrope', 'DM Sans', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  --mono: 'JetBrains Mono', 'Menlo', 'Courier New', monospace;
  --bg-start: #f6f3ed;
  --bg-end: #efebe3;
  --card-bg: #fffdf9;
  --card-border: rgba(23, 22, 20, .11);
  --pale: #efebe3;
  --accent-glow: rgba(217, 81, 44, .08);
  position: relative; isolation: isolate; min-height: 100vh; overflow-x: clip;
  background: var(--paper); color: var(--ink); font-family: var(--sans);
}
html.theme-dark .home-page {
  --paper: #0f0e0d;
  --paper-2: #171513;
  --card: #171513;
  --ink: #f3eee5;
  --ink-soft: #cbc2b5;
  --muted: #91887c;
  --line: rgba(243, 238, 229, .13);
  --accent: #f0714a;
  --accent-deep: #ff8a63;
  --accent-soft: rgba(240, 113, 74, .12);
  --tone-1: #2a2621;
  --tone-2: #232a23;
  --tone-3: #2e221d;
  --bg-start: #0f0e0d;
  --bg-end: #171513;
  --card-bg: #171513;
  --card-border: rgba(243, 238, 229, .13);
  --pale: #171513;
  --accent-glow: rgba(240, 113, 74, .12);
}

/* ============ Custom cursor ============ */
.cursor-dot, .cursor-ring { position: fixed; top: 0; left: 0; z-index: 999; pointer-events: none; opacity: 0; }
.cursor-dot { width: 6px; height: 6px; margin: -3px 0 0 -3px; border-radius: 50%; background: var(--accent); transition: opacity .3s ease, background .3s ease; }
.cursor-ring { width: 34px; height: 34px; margin: -17px 0 0 -17px; border: 1px solid color-mix(in srgb, var(--ink) 42%, transparent); border-radius: 50%; transition: opacity .3s ease, border-color .3s ease, background .3s ease; }
.cursor-dot.is-visible, .cursor-ring.is-visible { opacity: 1; }
.cursor-ring.is-active { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 8%, transparent); }
@media (hover: hover) and (pointer: fine) {
  .home-page, .home-page :deep(*) { cursor: none !important; }
}
@media (hover: none), (pointer: coarse) {
  .cursor-dot, .cursor-ring { display: none; }
}

/* ============ Background decoration ============ */
.home-page::before {
  content: ''; position: fixed; inset: 0; z-index: -2; pointer-events: none;
  background-image: radial-gradient(circle, color-mix(in srgb, var(--ink) 16%, transparent) 1px, transparent 1px);
  background-size: 30px 30px;
  mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, .7) 0%, transparent 78%);
  -webkit-mask-image: radial-gradient(ellipse at center, rgba(0, 0, 0, .7) 0%, transparent 78%);
}
.home-page::after {
  content: ''; position: fixed; inset: 0; z-index: -2; pointer-events: none;
  background:
    radial-gradient(520px 520px at 6% 82%, color-mix(in srgb, var(--accent) 10%, transparent), transparent 70%),
    radial-gradient(460px 460px at 94% 12%, rgba(120, 140, 180, .09), transparent 70%);
  animation: aura-drift 28s ease-in-out infinite alternate;
}
@keyframes aura-drift {
  0% { transform: translate3d(0, 0, 0) scale(1); }
  50% { transform: translate3d(-14px, 18px, 0) scale(1.04); }
  100% { transform: translate3d(10px, -10px, 0) scale(1.02); }
}
.scroll-progress { position: fixed; top: 0; left: 0; right: 0; z-index: 80; height: 2px; pointer-events: none; }
.scroll-progress span { display: block; height: 100%; transform-origin: left center; background: var(--accent); }

/* ============ Cover ============ */
.welcome-cover {
  position: relative; display: flex; align-items: center; overflow: hidden; isolation: isolate;
  min-height: 100vh; min-height: 100svh; padding: 112px 0 104px; background: #14110f; color: #fffdf9;
}
.welcome-poster, .welcome-video {
  position: absolute; inset: 0; z-index: -3; width: 100%; height: 100%; object-fit: cover; object-position: center;
  filter: saturate(1.2) contrast(1.03) brightness(.92);
  transform: scale(1.04);
}
.welcome-video { opacity: 0; transition: opacity .8s ease; }
.welcome-video.is-ready { opacity: 1; }
.cover-tint {
  position: absolute; inset: 0; z-index: -2; pointer-events: none;
  background:
    linear-gradient(100deg, rgba(10, 9, 8, .88) 0%, rgba(10, 9, 8, .68) 40%, rgba(10, 9, 8, .24) 72%, rgba(10, 9, 8, .34) 100%),
    linear-gradient(0deg, rgba(10, 9, 8, .68) 0%, transparent 44%),
    linear-gradient(180deg, rgba(10, 9, 8, .42) 0%, transparent 26%);
}
.cover-spot {
  position: absolute; inset: 0; z-index: -1; pointer-events: none;
  background: radial-gradient(560px circle at calc(50% + var(--mx, 0) * 22%) calc(50% + var(--my, 0) * 20%), rgba(255, 255, 255, .13), transparent 65%);
}
.cover-grain {
  position: absolute; inset: 0; z-index: -1; pointer-events: none; opacity: .2; mix-blend-mode: overlay;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='180' height='180'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' opacity='0.35'/%3E%3C/svg%3E");
}
.cover-frame {
  position: relative; z-index: 1; width: min(1280px, calc(100% - 48px)); margin-inline: auto;
  opacity: calc(1 - var(--cover-progress, 0) * .9);
  transform: translateY(calc(var(--cover-progress, 0) * -26px));
  transition: opacity .1s linear, transform .1s linear;
}
.cover-copy {
  max-width: 700px;
  transform: translate3d(calc(var(--mx, 0) * -10px), calc(var(--my, 0) * -8px), 0);
  transition: transform .5s ease-out;
}
.cover-eyebrow {
  display: inline-flex; align-items: center; gap: 10px; margin: 0 0 26px;
  color: rgba(255, 253, 249, .74); font: 500 10px var(--mono); letter-spacing: .22em; text-transform: uppercase;
}
.eyebrow-dot { width: 6px; height: 6px; border-radius: 50%; background: #ff9a70; box-shadow: 0 0 0 4px rgba(255, 154, 112, .18); }
.cover-title { margin: 0; font-family: var(--serif); font-weight: 500; font-size: clamp(44px, 6.4vw, 92px); line-height: 1.16; letter-spacing: .01em; color: #fffdf9; text-shadow: 0 8px 40px rgba(0, 0, 0, .35); }
.cover-title em { font-family: var(--latin-serif); font-style: italic; font-weight: 400; color: #ff9a70; letter-spacing: 0; padding-right: .04em; text-shadow: 0 8px 34px rgba(255, 122, 77, .28); }
.title-mask { display: block; overflow: hidden; padding-bottom: .1em; margin-bottom: -.08em; }
.w-rise { display: inline-block; opacity: 0; transform: translateY(110%); animation: rise 1.15s cubic-bezier(.16, 1, .3, 1) forwards; animation-delay: var(--delay, 0s); }
@keyframes rise { to { opacity: 1; transform: translateY(0); } }
.cover-subtitle { display: block; margin: 22px 0 0; font-family: var(--serif); font-weight: 400; font-size: clamp(20px, 2.1vw, 28px); letter-spacing: .04em; color: rgba(255, 253, 249, .94); text-shadow: 0 2px 18px rgba(0, 0, 0, .45); }
.cover-desc { display: block; max-width: 440px; margin: 18px 0 0; color: rgba(255, 253, 249, .82); font-size: 14px; line-height: 1.9; text-shadow: 0 1px 14px rgba(0, 0, 0, .55); }
.cover-actions { display: flex; align-items: center; flex-wrap: wrap; gap: 26px; margin-top: 38px; }
.btn-ink {
  display: inline-flex; align-items: center; gap: 10px; padding: 15px 26px;
  border: 1px solid transparent; border-radius: 999px; background: #fffdf9; color: #171614;
  font-size: 13px; font-weight: 600; letter-spacing: .04em;
  box-shadow: 0 18px 40px -18px rgba(0, 0, 0, .6);
  transition: background .35s ease, color .35s ease, border-color .35s ease, box-shadow .35s ease, transform .35s cubic-bezier(.16, 1, .3, 1);
}
.btn-ink i { font-style: normal; transition: transform .35s cubic-bezier(.16, 1, .3, 1); }
.btn-ink:hover { background: var(--accent); border-color: var(--accent); color: #fff; box-shadow: 0 20px 42px -16px rgba(217, 81, 44, .65); }
.btn-ink:hover i { transform: translateX(4px); }
.magnetic { transform: translate3d(var(--tx, 0px), var(--ty, 0px), 0); }
.cover-meta { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; }
.meta-label { color: rgba(255, 253, 249, .55); font: 500 9px var(--mono); letter-spacing: .18em; text-transform: uppercase; }
.meta-value { color: rgba(255, 253, 249, .88); font: 500 12px var(--mono); font-variant-numeric: tabular-nums; letter-spacing: .04em; }
.meta-sep { width: 1px; height: 12px; background: rgba(255, 253, 249, .28); }
.cover-orb {
  position: absolute; right: 6vw; bottom: 15vh; z-index: 1; width: 116px; height: 116px; display: grid; place-items: center;
  border: 1px solid rgba(255, 253, 249, .32); border-radius: 50%;
  background: rgba(20, 17, 15, .28); backdrop-filter: blur(12px);
  transform: translate3d(calc(var(--mx, 0) * 12px), calc(var(--my, 0) * 12px), 0);
  transition: transform .5s ease-out;
}
.cover-orb svg { position: absolute; inset: 0; width: 100%; height: 100%; animation: orb-spin 22s linear infinite; }
.cover-orb text { fill: rgba(255, 253, 249, .82); font: 500 8.5px var(--mono); letter-spacing: .18em; }
.cover-orb > span { font-family: var(--latin-serif); font-size: 26px; color: #ff9a70; }
@keyframes orb-spin { to { transform: rotate(360deg); } }
.scroll-cue {
  position: absolute; left: 50%; bottom: 26px; z-index: 2; display: grid; justify-items: center; gap: 10px;
  color: rgba(255, 253, 249, .62); font: 500 9px var(--mono); letter-spacing: .24em;
  transform: translateX(-50%); opacity: 0; animation: fade-in .9s 1.5s ease forwards;
}
@keyframes fade-in { to { opacity: 1; } }
.scroll-line { position: relative; width: 1px; height: 42px; overflow: hidden; background: rgba(255, 253, 249, .24); }
.scroll-line::after { content: ''; position: absolute; left: 0; top: 0; width: 100%; height: 45%; background: #ff9a70; animation: scroll-line-move 2s cubic-bezier(.65, 0, .35, 1) infinite; }
@keyframes scroll-line-move { 0% { transform: translateY(-110%); } 100% { transform: translateY(240%); } }

/* ============ Layout ============ */
.home-content { position: relative; z-index: 1; }
.section-block { padding-block: 86px; border-top: 1px solid var(--line); }
.hero { display: grid; grid-template-columns: 1.12fr .88fr; gap: 22px; align-items: stretch; padding-block: 52px 68px; border-top: 0; }
.card-kicker { margin: 0 0 8px; color: var(--muted); font: 500 9px var(--mono); letter-spacing: .2em; }
.eyebrow { margin: 0 0 14px; color: var(--accent); font: 500 10px var(--mono); letter-spacing: .18em; text-transform: uppercase; }

/* Header overrides (SiteHeader child) */
.home-page :deep(.site-header) {
  position: sticky; top: 0; z-index: 45;
  width: min(1280px, calc(100% - 40px)); margin-inline: auto; padding-inline: 0;
  min-height: 68px; border: 0; background: transparent; box-shadow: none;
  backdrop-filter: none; -webkit-backdrop-filter: none;
}
.home-page :deep(.site-header::before) {
  content: ''; position: absolute; inset: 0 calc(50% - 50vw); z-index: -1;
  background: color-mix(in srgb, var(--paper) 82%, transparent);
  backdrop-filter: blur(18px) saturate(1.15); -webkit-backdrop-filter: blur(18px) saturate(1.15);
  border-bottom: 1px solid var(--line);
}
.home-page :deep(.brand) { font-family: var(--sans); font-size: 12px; font-weight: 700; letter-spacing: .12em; color: var(--ink); }
.home-page :deep(.brand-mark) { width: 28px; border-radius: 8px; background: var(--ink); color: var(--paper); font-family: var(--latin-serif); font-size: 15px; font-weight: 400; }
.home-page :deep(.main-nav) { gap: 30px; font-size: 13px; font-weight: 500; color: var(--muted); }
.home-page :deep(.nav-link) { flex: none; white-space: nowrap; }
.home-page :deep(.nav-link::after) { bottom: -5px; height: 1px; background: var(--accent); }
.home-page :deep(.nav-link:hover) { color: var(--ink); }
.home-page :deep(.contact-button.el-button) {
  min-height: 36px; padding-inline: 18px; border-radius: 999px !important;
  border: 1px solid var(--ink) !important; background: var(--ink) !important; color: var(--paper) !important;
  font-size: 12px; font-weight: 600; letter-spacing: .03em; box-shadow: none;
  transition: background .3s ease, border-color .3s ease, color .3s ease, transform .3s ease !important;
}
.home-page :deep(.contact-button.el-button:hover) { background: var(--accent) !important; border-color: var(--accent) !important; color: #fff !important; transform: translateY(-1px); }
.home-page :deep(.theme-toggle) { width: 34px; height: 34px; border: 1px solid var(--line); border-radius: 50%; background: transparent; color: var(--ink-soft); }
.home-page :deep(.theme-toggle:hover) { border-color: var(--accent); background: var(--accent-soft); color: var(--accent); }

/* Section heading overrides */
.home-page :deep(.section-heading) { align-items: flex-end; margin-bottom: 36px; gap: 20px; }
.home-page :deep(.section-heading-title) { align-items: baseline; gap: 16px; }
.home-page :deep(.section-index) { color: var(--accent); font: 500 11px var(--mono); letter-spacing: .16em; }
.home-page :deep(.section-heading h2) { color: var(--ink); font-family: var(--serif); font-weight: 500; font-size: clamp(28px, 3.2vw, 42px); line-height: 1.2; letter-spacing: .02em; }
.home-page :deep(.section-heading p) { color: var(--muted); font-size: 13px; letter-spacing: .01em; }

/* Reveal */
[data-reveal] { opacity: 0; translate: 0 28px; transition: opacity 1s cubic-bezier(.16, 1, .3, 1) var(--d, 0ms), translate 1s cubic-bezier(.16, 1, .3, 1) var(--d, 0ms); }
[data-reveal].is-visible { opacity: 1; translate: 0 0; }

/* ============ Hero cards ============ */
.profile-card.el-card, .guestbook-panel {
  border: 1px solid var(--line); border-radius: 26px; background: var(--card); color: var(--ink);
  box-shadow: 0 1px 2px rgba(23, 22, 20, .03), 0 24px 60px -46px rgba(23, 22, 20, .38);
  transition: transform .5s cubic-bezier(.16, 1, .3, 1), box-shadow .5s ease, border-color .4s ease;
}
.profile-card.el-card { position: relative; overflow: hidden; }
.profile-card.el-card:hover, .guestbook-panel:hover {
  border-color: color-mix(in srgb, var(--accent) 28%, var(--line));
  box-shadow: 0 2px 4px rgba(23, 22, 20, .03), 0 34px 70px -40px rgba(23, 22, 20, .42);
}
.profile-card.tilt-card { transform: perspective(1100px) rotateX(var(--rx, 0deg)) rotateY(var(--ry, 0deg)); }
.profile-card.tilt-card::after {
  content: ''; position: absolute; inset: 0; z-index: 2; pointer-events: none; border-radius: inherit;
  background: radial-gradient(520px circle at var(--mx, 50%) var(--my, 50%), color-mix(in srgb, var(--accent) 12%, transparent), transparent 58%);
  opacity: 0; transition: opacity .45s ease;
}
.profile-card.tilt-card:hover::after { opacity: 1; }
.profile-card :deep(.el-card__body) { display: flex; flex-direction: column; height: 100%; padding: 0; }
.profile-banner { position: relative; height: 228px; overflow: hidden; }
.profile-banner img { display: block; width: 100%; height: 100%; object-fit: cover; object-position: center; filter: saturate(1.12) contrast(1.02); transition: transform 1.2s cubic-bezier(.16, 1, .3, 1); }
.profile-card:hover .profile-banner img { transform: scale(1.045); }
.banner-veil { position: absolute; inset: 0; background: linear-gradient(180deg, rgba(18, 16, 14, .04) 0%, rgba(18, 16, 14, .18) 55%, rgba(18, 16, 14, .58) 100%); }
.banner-label { position: absolute; left: 22px; top: 20px; color: rgba(255, 255, 255, .9); font: 500 9px var(--mono); letter-spacing: .22em; }
.profile-body { display: flex; flex-direction: column; flex: 1; padding: 0 28px 28px; }
.profile-head { display: flex; align-items: flex-end; gap: 16px; }
.profile-avatar { flex: none; width: 78px; height: 78px; margin-top: -42px; border-radius: 50%; object-fit: cover; border: 4px solid var(--card); box-shadow: 0 12px 26px -16px rgba(23, 22, 20, .5); position: relative; z-index: 1; }
.profile-name { min-width: 0; padding-top: 14px; }
.profile-name h2 { margin: 0 0 5px; font-family: var(--serif); font-weight: 500; font-size: 24px; line-height: 1.2; letter-spacing: .02em; color: var(--ink); }
.profile-name h2 span { font-family: var(--sans); font-weight: 500; font-size: 12px; letter-spacing: .06em; color: var(--muted); }
.profile-motto { margin: 0; color: var(--muted); font-size: 12px; line-height: 1.6; }
.profile-introduction { margin: 20px 0 24px; color: var(--ink-soft); font-size: 14px; line-height: 1.9; }
.profile-facts { display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; margin: auto 0 0; padding-top: 20px; border-top: 1px solid var(--line); }
.profile-facts dt { color: var(--muted); font: 500 9px var(--mono); letter-spacing: .16em; text-transform: uppercase; }
.profile-facts dd { margin: 7px 0 0; color: var(--ink); font-size: 13px; font-weight: 600; line-height: 1.45; transition: color .3s ease; }
.profile-facts > div:hover dd { color: var(--accent); }

.guestbook-panel { display: flex; flex-direction: column; overflow: hidden; padding: 22px 24px 24px; }
.guestbook-cover { position: relative; height: 138px; border-radius: 18px; overflow: hidden; margin-bottom: 20px; }
.guestbook-cover img { display: block; width: 100%; height: 100%; object-fit: cover; object-position: center; filter: saturate(1.1); transition: transform 1.2s cubic-bezier(.16, 1, .3, 1); }
.guestbook-panel:hover .guestbook-cover img { transform: scale(1.045); }
.guestbook-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 14px; }
.guestbook-head h2 { margin: 0; color: var(--ink); font-family: var(--serif); font-weight: 500; font-size: 26px; line-height: 1.25; letter-spacing: .02em; }
.guestbook-stats { display: flex; flex-direction: column; align-items: flex-end; gap: 6px; padding-top: 2px; }
.guestbook-count { color: var(--muted); font-size: 11px; white-space: nowrap; }
.guestbook-pv { display: inline-flex; align-items: center; gap: 5px; color: var(--muted); font: 500 10px var(--mono); white-space: nowrap; letter-spacing: .02em; }
.guestbook-description { margin: 12px 0 6px; color: var(--muted); font-size: 12px; line-height: 1.7; }
.visitor-list { display: grid; align-content: start; min-height: 246px; transition: opacity .2s ease; }
.visitor-list.is-loading { opacity: .55; }
.visitor-empty { margin: 18px 0; color: var(--muted); font-size: 12px; }
.guestbook-pager { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: 10px; padding-top: 12px; border-top: 1px solid var(--line); color: var(--muted); font: 10px var(--mono); }
.guestbook-pager button { padding: 6px 12px; border: 1px solid var(--line); border-radius: 999px; background: transparent; color: var(--ink-soft); font: inherit; font-size: 10px; cursor: pointer; transition: border-color .2s ease, color .2s ease; }
.guestbook-pager button:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }
.guestbook-pager button:disabled { opacity: .4; cursor: default; }
.visitor-note { display: flex; align-items: flex-start; gap: 12px; padding: 14px 10px; margin-inline: -10px; border-radius: 14px; transition: background .3s ease; }
.visitor-note + .visitor-note { border-top: 1px solid var(--line); }
.visitor-note:hover { background: var(--accent-soft); }
.visitor-avatar { flex: none; display: grid; place-items: center; width: 34px; height: 34px; border-radius: 50%; background: var(--tone-1); color: var(--ink-soft); font-family: var(--serif); font-size: 14px; }
.visitor-note:nth-child(2) .visitor-avatar { background: var(--tone-2); }
.visitor-note:nth-child(3) .visitor-avatar { background: var(--tone-3); }
.visitor-content { min-width: 0; flex: 1; }
.visitor-meta { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.visitor-meta strong { color: var(--ink); font-size: 13px; font-weight: 600; }
.visitor-meta time { color: var(--muted); font: 500 10px var(--mono); }
.visitor-note p { margin: 5px 0 0; color: var(--ink-soft); font-size: 13px; line-height: 1.6; }
.guestbook-button.el-button {
  margin-top: 14px; align-self: flex-start; height: 40px; padding-inline: 20px; border-radius: 999px !important;
  border: 1px solid var(--ink) !important; background: transparent !important; color: var(--ink) !important;
  font-size: 12px; font-weight: 600; letter-spacing: .03em;
  transition: background .3s ease, color .3s ease, border-color .3s ease, transform .3s ease !important;
}
.guestbook-button.el-button:hover { background: var(--ink) !important; border-color: var(--ink) !important; color: var(--paper) !important; transform: translateY(-1px); }
.guestbook-button.el-button span { transition: transform .3s ease; }
.guestbook-button.el-button:hover span { transform: translateX(3px); }

/* ============ Ticker ============ */
.ticker-band { overflow: hidden; border-block: 1px solid var(--line); height: 46px; display: flex; align-items: center; }
.ticker-track { display: flex; width: max-content; animation: ticker 38s linear infinite; }
.ticker-group { display: flex; align-items: center; gap: 34px; padding-right: 34px; }
.ticker-group b { color: var(--muted); font: 500 10px var(--mono); letter-spacing: .24em; text-transform: uppercase; white-space: nowrap; }
.ticker-group i { color: var(--accent); font-style: normal; font-size: 12px; }
@keyframes ticker { to { transform: translateX(-50%); } }

/* ============ Daily tools ============ */
.daily-tools-section { border-top: 0; padding-top: 20px; }
.daily-tools-grid { display: grid; grid-template-columns: 1.1fr 1.12fr .9fr; gap: 20px; align-items: stretch; }
.calendar-widget.el-card, .music-widget.el-card, .tag-widget.el-card {
  min-width: 0; border: 1px solid var(--line); border-radius: 24px; overflow: hidden; color: var(--ink);
  background: var(--card);
  box-shadow: 0 1px 2px rgba(23, 22, 20, .03), 0 20px 46px -40px rgba(23, 22, 20, .32);
  transition: transform .5s cubic-bezier(.16, 1, .3, 1), box-shadow .5s ease, border-color .4s ease;
}
.calendar-widget.el-card:hover, .music-widget.el-card:hover, .tag-widget.el-card:hover {
  transform: translateY(-4px); border-color: color-mix(in srgb, var(--accent) 24%, var(--line));
  box-shadow: 0 2px 4px rgba(23, 22, 20, .03), 0 30px 60px -36px rgba(23, 22, 20, .4);
}
.calendar-widget :deep(.el-card__body), .tag-widget :deep(.el-card__body) { height: 100%; padding: 22px; }
.widget-heading { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; }
.widget-kicker { margin: 0 0 6px; color: var(--muted); font: 500 9px var(--mono); letter-spacing: .18em; text-transform: uppercase; }
.widget-heading h3 { margin: 0; color: var(--ink); font-family: var(--serif); font-weight: 500; font-size: 22px; line-height: 1.2; letter-spacing: .02em; }
.widget-actions { display: flex; gap: 6px; }
.icon-button { width: 30px; height: 30px; display: grid; place-items: center; border: 1px solid var(--line); border-radius: 50%; background: transparent; color: var(--muted); transition: color .3s ease, border-color .3s ease, background .3s ease, transform .3s ease; }
.icon-button:hover { color: var(--accent); border-color: var(--accent); background: var(--accent-soft); transform: translateY(-1px); }
.calendar-week, .calendar-grid { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); gap: 4px; }
.calendar-week { margin-top: 18px; color: var(--muted); font: 500 10px var(--mono); text-align: center; }
.calendar-grid { margin-top: 8px; }
.calendar-day {
  position: relative; display: flex; flex-direction: column; align-items: center; justify-content: center;
  height: 34px; min-height: 34px; padding: 0; border: 0; border-radius: 50%; background: transparent;
  color: var(--ink-soft); font-size: 12px; font-weight: 500; line-height: 1;
  transition: background .25s ease, color .25s ease, transform .25s ease, box-shadow .25s ease;
}
.calendar-day:hover { background: var(--accent-soft); color: var(--accent); transform: scale(1.08); }
.calendar-day.is-other-month { color: var(--muted); opacity: .38; }
.calendar-day.is-today { box-shadow: inset 0 0 0 1px var(--accent); color: var(--accent); font-weight: 600; }
.calendar-day.has-record { background: var(--accent-soft); color: var(--accent); }
.calendar-day.is-selected { background: var(--ink); color: var(--paper); box-shadow: none; font-weight: 600; }
.calendar-day.is-selected:hover { background: var(--ink); color: var(--paper); }
.cd-dot { position: absolute; bottom: 3px; width: 3px; height: 3px; border-radius: 50%; background: var(--accent); }
.calendar-day.is-selected .cd-dot { background: var(--paper); }
.calendar-footer { display: flex; align-items: center; justify-content: space-between; margin-top: 12px; padding-top: 12px; border-top: 1px solid var(--line); color: var(--muted); font: 500 10px var(--mono); }
.record-dot { width: 5px; height: 5px; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 4px var(--accent-soft); }

/* Tag widget */
.widget-icon { color: var(--muted); font-size: 18px; }
.tag-stat-list { display: grid; gap: 15px; margin-top: 20px; }
.tag-stat-row { transition: transform .35s cubic-bezier(.16, 1, .3, 1); }
.tag-stat-row:hover { transform: translateX(4px); }
.tag-stat-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; color: var(--ink-soft); font-size: 12px; font-weight: 500; }
.tag-stat-head strong { color: var(--ink); font: 500 11px var(--mono); }
.tag-track { height: 2px; margin-top: 8px; overflow: hidden; border-radius: 2px; background: var(--line); }
.tag-track span { display: block; height: 100%; border-radius: inherit; background: var(--accent); transition: width .8s cubic-bezier(.16, 1, .3, 1); }
.widget-caption { margin: 18px 0 0; color: var(--muted); font-size: 11px; line-height: 1.7; }

/* Music widget — dark, always */
.music-widget.el-card { background: #161412 !important; border-color: rgba(255, 255, 255, .08); color: #fff; }
.music-widget.el-card:hover { border-color: rgba(255, 255, 255, .16); }
.music-widget :deep(.el-card__body) {
  position: relative; isolation: isolate; display: grid; grid-template-columns: 54px minmax(0, 1fr) 44px;
  grid-template-rows: 1fr; align-items: center; gap: 14px; height: 100%; padding: 22px; overflow: hidden;
}
.music-cover { position: absolute; inset: 0; z-index: -2; width: 100%; height: 100%; object-fit: cover; object-position: center 43%; filter: saturate(.7) brightness(.4) blur(2px); transform: scale(1.05); }
.music-widget :deep(.el-card__body)::before { position: absolute; inset: 0; z-index: -1; content: ''; pointer-events: none; background: linear-gradient(135deg, rgba(22, 20, 18, .88), rgba(22, 20, 18, .68) 55%, rgba(22, 20, 18, .9)); }
.music-disc { width: 54px; height: 54px; border-radius: 50%; display: grid; place-items: center; border: 1px solid rgba(255, 255, 255, .18); background: repeating-radial-gradient(circle at center, #2b2825 0 2px, #1b1917 2px 4px); animation: disc-spin 9s linear infinite; animation-play-state: paused; }
.music-disc.is-playing { animation-play-state: running; }
.music-disc::before { content: ''; width: 18px; height: 18px; border-radius: 50%; background: var(--accent); }
.music-disc::after { content: ''; position: absolute; width: 5px; height: 5px; border-radius: 50%; background: #161412; }
@keyframes disc-spin { to { transform: rotate(360deg); } }
.music-info { display: grid; gap: 4px; min-width: 0; }
.music-info .widget-kicker { margin: 0; color: rgba(255, 255, 255, .5); }
.music-info h3 { margin: 0; color: #fff; font-family: var(--latin-serif); font-weight: 400; font-size: 22px; line-height: 1.15; letter-spacing: .01em; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.music-desc { margin: 0; color: rgba(255, 255, 255, .58); font-size: 11px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.music-row { display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-top: 3px; }
.music-switcher { display: flex; align-items: center; gap: 5px; min-width: 0; }
.music-switcher button { flex: none; display: grid; width: 18px; height: 18px; place-items: center; padding: 0; border: 1px solid rgba(255, 255, 255, .3); border-radius: 50%; background: transparent; color: rgba(255, 255, 255, .7); font: 500 8px var(--mono); transition: background .25s ease, color .25s ease, border-color .25s ease; }
.music-switcher button.active, .music-switcher button:hover { border-color: var(--accent); background: var(--accent); color: #fff; }
.music-switcher > span { overflow: hidden; margin-left: 3px; color: rgba(255, 255, 255, .5); font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.music-eq { display: flex; align-items: flex-end; gap: 2px; height: 12px; flex: none; }
.music-eq span { width: 2px; height: 100%; border-radius: 2px; background: var(--accent); transform-origin: bottom; transform: scaleY(.3); }
.music-eq.is-playing span { animation: eq-bounce .85s ease-in-out infinite alternate; }
.music-eq.is-playing span:nth-child(2) { animation-delay: -.3s; }
.music-eq.is-playing span:nth-child(3) { animation-delay: -.55s; }
.music-eq.is-playing span:nth-child(4) { animation-delay: -.15s; }
@keyframes eq-bounce { from { transform: scaleY(.25); } to { transform: scaleY(1); } }
.music-progress { position: relative; height: 2px; margin-top: 6px; border-radius: 2px; background: rgba(255, 255, 255, .18); }
.music-progress span { display: block; height: 100%; border-radius: inherit; background: var(--accent); pointer-events: none; }
.music-progress input { position: absolute; inset: -8px 0; z-index: 2; width: 100%; height: 18px; margin: 0; appearance: none; background: transparent; }
.music-progress input::-webkit-slider-thumb { width: 9px; height: 9px; appearance: none; border: 2px solid #fff; border-radius: 50%; background: var(--accent); }
.music-progress input::-moz-range-thumb { width: 7px; height: 7px; border: 2px solid #fff; border-radius: 50%; background: var(--accent); }
.music-time { display: flex; justify-content: space-between; margin-top: 6px; color: rgba(255, 255, 255, .5); font: 500 9px var(--mono); }
.music-widget audio { display: none; }
.play-button { width: 44px; height: 44px; display: grid; place-items: center; border: 0; border-radius: 50%; background: #fff; color: #161412; font-size: 18px; transition: transform .35s cubic-bezier(.16, 1, .3, 1), background .3s ease, color .3s ease; }
.play-button:hover { transform: scale(1.07); background: var(--accent); color: #fff; }
.play-button:active { transform: scale(.95); }

/* ============ Tech stack ============ */
.tech-layout { display: grid; grid-template-columns: minmax(220px, .32fr) 1fr; gap: 20px; align-items: stretch; }
.tech-intro {
  position: relative; overflow: hidden; min-height: 200px; padding: 28px;
  border: 1px solid var(--line); border-radius: 24px; background: var(--paper-2); color: var(--ink);
  box-shadow: 0 1px 2px rgba(23, 22, 20, .03), 0 24px 50px -44px rgba(23, 22, 20, .3);
  transition: transform .5s cubic-bezier(.16, 1, .3, 1), box-shadow .5s ease, border-color .4s ease;
}
.tech-intro:hover { transform: translateY(-4px); border-color: color-mix(in srgb, var(--accent) 24%, var(--line)); box-shadow: 0 30px 60px -40px rgba(23, 22, 20, .38); }
.tech-intro .eyebrow { margin-bottom: 20px; }
.tech-intro h3 { margin: 0 0 12px; font-family: var(--serif); font-weight: 500; font-size: 29px; line-height: 1.3; letter-spacing: .02em; color: var(--ink); }
.tech-intro > p:last-of-type { margin: 0; color: var(--muted); font-size: 12px; line-height: 1.7; }
.tech-intro-mark { position: absolute; right: 18px; bottom: -26px; font-family: var(--latin-serif); font-size: 128px; line-height: 1; color: var(--accent); opacity: .14; pointer-events: none; }
.tech-groups { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.tech-card.el-card {
  background: var(--card); border: 1px solid var(--line); border-radius: 20px; color: var(--ink);
  box-shadow: 0 1px 2px rgba(23, 22, 20, .03), 0 20px 44px -40px rgba(23, 22, 20, .3);
  transition: transform .5s cubic-bezier(.16, 1, .3, 1), box-shadow .5s ease, border-color .4s ease;
}
.tech-card.el-card:hover { transform: translateY(-4px); border-color: color-mix(in srgb, var(--accent) 24%, var(--line)); box-shadow: 0 28px 54px -38px rgba(23, 22, 20, .36); }
.tech-card :deep(.el-card__body) { padding: 20px 22px 22px; }
.tech-card h3 { margin: 0 0 14px; color: var(--muted); font: 500 10px var(--mono); letter-spacing: .18em; text-transform: uppercase; }
.skill-tags { display: flex; flex-wrap: wrap; gap: 8px; }
.skill-tags :deep(.el-tag) {
  min-height: 30px; padding-inline: 13px; border: 1px solid var(--line); border-radius: 999px;
  background: transparent; color: var(--ink-soft); font-size: 12px; font-weight: 500;
  transition: background .3s ease, color .3s ease, border-color .3s ease, transform .3s ease;
}
.skill-link:hover :deep(.el-tag) { border-color: var(--accent); background: var(--accent-soft); color: var(--accent); transform: translateY(-2px); }

/* ============ Areas ============ */
.topic-stream { display: grid; }
.topic-row {
  display: grid; grid-template-columns: minmax(0, .56fr) minmax(0, 1.44fr);
  gap: clamp(24px, 4vw, 56px); align-items: center; padding-block: 30px;
}
.topic-row:first-child { padding-top: 4px; }
.topic-row:last-child { padding-bottom: 4px; }
.topic-row + .topic-row { border-top: 1px solid var(--line); }
.topic-row:nth-child(even) { grid-template-columns: minmax(0, 1.44fr) minmax(0, .56fr); }
.topic-row:nth-child(even) .topic-card { order: 2; }
.topic-row:nth-child(even) .topic-update { order: 1; }
.topic-card { min-width: 0; }
.area-card.el-card {
  position: relative; isolation: isolate; overflow: hidden; border: 1px solid var(--line); border-radius: 24px;
  background-size: cover; background-position: center; color: #fff;
  box-shadow: 0 24px 50px -40px rgba(23, 22, 20, .55);
  transition: transform .55s cubic-bezier(.16, 1, .3, 1), box-shadow .55s ease;
}
.area-card.el-card:hover { transform: translateY(-5px); box-shadow: 0 36px 64px -34px rgba(23, 22, 20, .55); }
.area-card.el-card::before {
  content: ''; position: absolute; inset: 0; z-index: 0; pointer-events: none;
  background: linear-gradient(150deg, rgba(22, 20, 18, .84) 0%, rgba(22, 20, 18, .52) 55%, rgba(22, 20, 18, .3) 100%);
  transition: opacity .45s ease;
}
.area-card.area-blue::before { background: linear-gradient(150deg, rgba(22, 28, 48, .86) 0%, rgba(22, 28, 48, .54) 55%, rgba(22, 28, 48, .3) 100%); }
.area-card.area-warm::before { background: linear-gradient(150deg, rgba(50, 28, 18, .86) 0%, rgba(50, 28, 18, .54) 55%, rgba(50, 28, 18, .3) 100%); }
.area-card.el-card:hover::before { opacity: .86; }
.area-card :deep(.el-card__body) { position: relative; z-index: 1; display: flex; flex-direction: column; min-height: 222px; padding: 22px 24px; }
.area-meta { display: flex; align-items: center; justify-content: space-between; gap: 10px; color: rgba(255, 255, 255, .74); font: 500 9px var(--mono); letter-spacing: .16em; text-transform: uppercase; }
.area-icon { display: inline-grid; place-items: center; width: 34px; height: 34px; border: 1px solid rgba(255, 255, 255, .28); border-radius: 50%; background: rgba(255, 255, 255, .1); color: #fff; font-size: 15px; backdrop-filter: blur(8px); transition: transform .45s cubic-bezier(.16, 1, .3, 1), background .35s ease; }
.area-card:hover .area-icon { transform: translateY(-2px); background: rgba(255, 255, 255, .2); }
.area-card h3 { margin: 26px 0 8px; color: #fff; font-family: var(--serif); font-weight: 500; font-size: clamp(28px, 3vw, 36px); line-height: 1.15; letter-spacing: .04em; }
.area-card p { margin: 0; max-width: 250px; color: rgba(255, 255, 255, .82); font-size: 12px; line-height: 1.7; }
.area-watermark { position: absolute; right: 16px; bottom: -18px; font-family: var(--latin-serif); font-style: italic; font-size: 104px; line-height: 1; color: rgba(255, 255, 255, .16); pointer-events: none; }

.topic-update { min-width: 0; }
.update-line { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 6px; color: var(--muted); font: 500 9px var(--mono); letter-spacing: .18em; }
.update-count { color: var(--muted); letter-spacing: .06em; }
.update-list { list-style: none; padding: 0; margin: 0; }
.update-item { position: relative; padding: 14px 0; border-bottom: 1px solid var(--line); transition: padding-left .4s cubic-bezier(.16, 1, .3, 1); }
.update-item::before { content: ''; position: absolute; left: 0; top: 27px; width: 4px; height: 4px; border-radius: 50%; background: var(--accent); opacity: 0; transition: opacity .3s ease; }
.update-item:hover { padding-left: 12px; }
.update-item:hover::before { opacity: 1; }
.update-item-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 5px; }
.update-type { color: var(--accent); font: 500 9px var(--mono); letter-spacing: .14em; text-transform: uppercase; }
.update-item-head time { color: var(--muted); font: 500 10px var(--mono); }
.update-item-title { display: inline-block; color: var(--ink); font-size: 15px; font-weight: 600; line-height: 1.5; transition: color .3s ease; }
.update-item-title:hover { color: var(--accent); }
.area-more-link { display: inline-flex; align-items: center; gap: 10px; margin-top: 18px; color: var(--ink); font-size: 12px; font-weight: 600; letter-spacing: .02em; transition: color .3s ease; }
.link-arrow { display: inline-grid; place-items: center; width: 28px; height: 28px; border: 1px solid var(--line); border-radius: 50%; color: var(--ink); font-size: 12px; transition: background .35s ease, color .35s ease, border-color .35s ease, transform .35s cubic-bezier(.16, 1, .3, 1); }
.area-more-link:hover { color: var(--accent); }
.area-more-link:hover .link-arrow { background: var(--accent); border-color: var(--accent); color: #fff; transform: translateX(3px); }

/* ============ Life ============ */
.life-layout { display: grid; grid-template-columns: .4fr 1.6fr; gap: 20px; align-items: stretch; }
.life-note {
  display: flex; flex-direction: column; overflow: hidden;
  border: 1px solid var(--line); border-radius: 24px; background: var(--card);
  box-shadow: 0 1px 2px rgba(23, 22, 20, .03), 0 24px 54px -44px rgba(23, 22, 20, .34);
  transition: transform .5s cubic-bezier(.16, 1, .3, 1), box-shadow .5s ease, border-color .4s ease;
}
.life-note:hover { transform: translateY(-4px); border-color: color-mix(in srgb, var(--accent) 24%, var(--line)); box-shadow: 0 30px 60px -40px rgba(23, 22, 20, .4); }
.life-note-banner { height: 190px; overflow: hidden; }
.life-note-banner img { display: block; width: 100%; height: 100%; object-fit: cover; object-position: center; filter: saturate(1.08); transition: transform 1.2s cubic-bezier(.16, 1, .3, 1); }
.life-note:hover .life-note-banner img { transform: scale(1.05); }
.life-note-body { padding: 20px 22px 22px; display: flex; flex-direction: column; flex: 1; }
.life-note-body > .el-icon { color: var(--accent); font-size: 18px; }
.life-note h3 { margin: 12px 0 8px; font-family: var(--serif); font-weight: 500; font-size: 23px; line-height: 1.3; letter-spacing: .02em; color: var(--ink); }
.life-note p { margin: 0 0 18px; color: var(--muted); font-size: 12px; line-height: 1.75; }
.life-note-link { display: inline-flex; align-items: center; align-self: flex-start; gap: 8px; margin-top: auto; padding: 10px 18px; border: 1px solid var(--ink); border-radius: 999px; color: var(--ink); font-size: 12px; font-weight: 600; letter-spacing: .02em; transition: background .3s ease, color .3s ease, border-color .3s ease, gap .3s ease; }
.life-note-link:hover { background: var(--ink); color: var(--paper); gap: 11px; }
.life-photo-grid { display: grid; grid-template: 1fr 1fr / 1.22fr .88fr; gap: 16px; min-height: 430px; }
.life-photo {
  position: relative; display: flex; flex-direction: column; align-items: flex-start; justify-content: flex-end; gap: 8px;
  min-width: 0; min-height: 0; padding: 18px; overflow: hidden;
  border: 1px solid var(--line); border-radius: 24px; color: #fff; background: var(--paper-2);
  box-shadow: 0 24px 50px -42px rgba(23, 22, 20, .55);
  transition: transform .55s cubic-bezier(.16, 1, .3, 1), box-shadow .55s ease;
}
.life-photo--1 { grid-row: span 2; }
.life-photo .life-photo-media { position: absolute; inset: 0; z-index: 0; display: block; background-position: center; background-size: cover; filter: saturate(1.1); transition: transform 1.1s cubic-bezier(.16, 1, .3, 1), filter .6s ease; }
.life-photo::after { position: absolute; inset: 0; z-index: 0; content: ''; background: linear-gradient(180deg, rgba(18, 16, 14, 0) 36%, rgba(18, 16, 14, .68) 100%); }
.life-photo span { position: relative; z-index: 1; }
.life-photo:hover, .life-photo:focus-visible { transform: translateY(-5px); box-shadow: 0 34px 60px -34px rgba(23, 22, 20, .55); }
.life-photo:hover .life-photo-media { transform: scale(1.06); filter: saturate(1.2); }
.life-photo:active { transform: scale(.99); }
.life-photo-index { padding: 5px 11px; border: 1px solid rgba(255, 255, 255, .26); border-radius: 999px; background: rgba(255, 255, 255, .12); backdrop-filter: blur(10px); color: rgba(255, 255, 255, .92); font: 500 9px var(--mono); letter-spacing: .1em; }
.life-photo-title { font-family: var(--serif); font-weight: 500; font-size: 22px; line-height: 1.25; letter-spacing: .03em; }
.life-photo-caption { display: inline-flex; align-items: center; gap: 6px; color: rgba(255, 255, 255, .8); font-size: 11px; letter-spacing: .02em; transition: gap .35s ease, color .3s ease; }
.life-photo-caption i { font-style: normal; }
.life-photo:hover .life-photo-caption { gap: 10px; color: #fff; }

/* ============ Recent posts ============ */
.recent-section { padding-block: 0 86px; border-top: 0; }
.recent-panel {
  padding: 26px 32px 6px;
  border: 1px solid var(--line); border-radius: 26px; background: var(--card);
  box-shadow: 0 1px 2px rgba(23, 22, 20, .03), 0 24px 60px -46px rgba(23, 22, 20, .38);
  transition: border-color .4s ease, box-shadow .5s ease;
}
.recent-panel:hover {
  border-color: color-mix(in srgb, var(--accent) 28%, var(--line));
  box-shadow: 0 2px 4px rgba(23, 22, 20, .03), 0 34px 70px -40px rgba(23, 22, 20, .42);
}
.recent-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 20px; padding-bottom: 16px; }
.recent-head .card-kicker { margin-bottom: 6px; }
.recent-heading h2 { margin: 0; color: var(--ink); font-family: var(--serif); font-weight: 500; font-size: clamp(24px, 2.4vw, 32px); line-height: 1.2; letter-spacing: .02em; }
.recent-desc { margin: 0; color: var(--muted); font-size: 12px; letter-spacing: .01em; }
.post-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 0 44px; border-top: 1px solid var(--line); }
.post-row {
  display: grid; grid-template-columns: 48px minmax(0, 1fr) auto 30px; align-items: center; gap: 12px;
  min-height: 66px; padding: 0 4px; border-bottom: 1px solid var(--line); color: var(--ink);
  text-decoration: none;
  transition: padding-left .45s cubic-bezier(.16, 1, .3, 1);
}
.post-row:hover { padding-left: 12px; }
.post-row time { color: var(--muted); font: 500 10px var(--mono); transition: color .3s ease; }
.post-row h3 { margin: 0; font-family: var(--serif); font-weight: 500; font-size: 18px; line-height: 1.4; letter-spacing: .02em; transition: color .3s ease; }
.post-row :deep(.el-tag) { height: 24px; padding-inline: 10px; border: 1px solid var(--line); border-radius: 999px; background: transparent; color: var(--muted); font-size: 10px; font-weight: 500; transition: border-color .3s ease, color .3s ease; }
.post-arrow { display: grid; place-items: center; width: 28px; height: 28px; border: 1px solid var(--line); border-radius: 50%; color: var(--muted); font-size: 12px; transition: background .35s ease, color .35s ease, border-color .35s ease, transform .35s cubic-bezier(.16, 1, .3, 1); }
.post-arrow .el-icon { color: inherit; font-size: 12px; }
.post-row:hover h3 { color: var(--accent); }
.post-row:hover time { color: var(--accent); }
.post-row:hover :deep(.el-tag) { border-color: color-mix(in srgb, var(--accent) 40%, var(--line)); color: var(--accent); }
.post-row:hover .post-arrow { background: var(--accent); border-color: var(--accent); color: #fff; transform: translateX(3px); }

/* ============ Footer ============ */
.site-footer {
  display: flex; justify-content: space-between; gap: 12px;
  padding-block: 26px 38px; margin-top: 16px;
  border-top: 1px solid var(--line); color: var(--muted);
  font: 500 10px var(--mono); letter-spacing: .12em;
}

/* ============ Responsive ============ */
@media (max-width: 1080px) {
  .cover-orb { width: 96px; height: 96px; right: 5vw; bottom: 13vh; }
  .daily-tools-grid { grid-template-columns: 1fr 1fr; }
  .calendar-widget.el-card { grid-column: 1 / -1; }
  .tech-layout { grid-template-columns: 1fr; }
  .life-layout { grid-template-columns: 1fr; }
  .life-photo-grid { min-height: 360px; }
}
@media (max-width: 860px) {
  .home-page :deep(.main-nav) { gap: 18px; font-size: 12px; }
  .welcome-cover { padding: 92px 0 84px; }
  .cover-orb { display: none; }
  .hero { grid-template-columns: 1fr; gap: 20px; padding-block: 40px 56px; }
  .profile-banner { height: 210px; }
  .topic-row, .topic-row:nth-child(even) { grid-template-columns: 1fr; gap: 16px; align-items: start; }
  .topic-row:nth-child(even) .topic-card, .topic-row:nth-child(even) .topic-update { order: 0; }
  .area-card :deep(.el-card__body) { min-height: 190px; }
  .post-grid { grid-template-columns: 1fr; }
  .section-block { padding-block: 64px; }
  .recent-section { padding-block: 0 64px; }
}
@media (max-width: 640px) {
  .home-page :deep(.site-header) { width: calc(100% - 32px); gap: 8px; }
  .home-page :deep(.brand) { flex: none; font-size: 0; gap: 0; }
  .home-page :deep(.brand-mark) { font-size: 15px; }
  .home-page :deep(.main-nav) { gap: 13px; font-size: 12px; }
  .cover-frame { width: calc(100% - 36px); }
  .cover-tint {
    background:
      linear-gradient(180deg, rgba(10, 9, 8, .72) 0%, rgba(10, 9, 8, .52) 40%, rgba(10, 9, 8, .78) 100%),
      linear-gradient(90deg, rgba(10, 9, 8, .55) 0%, rgba(10, 9, 8, .28) 70%, rgba(10, 9, 8, .45) 100%);
  }
  .cover-title { font-size: clamp(40px, 11.5vw, 56px); }
  .cover-subtitle { font-size: 20px; }
  .cover-desc { font-size: 13px; }
  .cover-actions { gap: 18px; margin-top: 30px; }
  .scroll-cue { display: none; }
  .profile-body { padding: 0 20px 22px; }
  .profile-head { gap: 12px; }
  .profile-avatar { width: 66px; height: 66px; margin-top: -34px; border-width: 3px; }
  .profile-name { padding-top: 12px; }
  .profile-name h2 { font-size: 21px; }
  .profile-introduction { font-size: 13px; margin: 16px 0 20px; }
  .profile-facts { grid-template-columns: 1fr; gap: 14px; }
  .guestbook-panel { padding: 18px; }
  .guestbook-cover { height: 112px; margin-bottom: 16px; }
  .guestbook-head h2 { font-size: 23px; }
  .daily-tools-grid { grid-template-columns: 1fr; }
  .calendar-widget.el-card { grid-column: auto; }
  .tech-groups { grid-template-columns: 1fr; }
  .life-note-banner { height: 170px; }
  .life-photo-grid { grid-template-columns: 1fr; grid-template-rows: 1.3fr 1fr 1fr; min-height: 440px; gap: 12px; }
  .life-photo--1 { grid-row: auto; }
  .post-row { grid-template-columns: 42px minmax(0, 1fr) auto 28px; gap: 9px; }
  .post-row h3 { font-size: 16px; }
  .recent-panel { padding: 20px 18px 4px; border-radius: 22px; }
  .recent-head { flex-direction: column; align-items: flex-start; gap: 6px; padding-bottom: 14px; }
  .recent-heading h2 { font-size: 22px; }
  .site-footer { flex-direction: column; gap: 6px; }
  .section-block { padding-block: 54px; }
  .recent-section { padding-block: 0 54px; }
  .home-page :deep(.section-heading) { margin-bottom: 26px; }
  .update-line { font-size: 8px; }
}
@media (hover: none) {
  .home-page :deep(*) { cursor: auto !important; }
}
</style>
