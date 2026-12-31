<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { getContentImageUrl, siteContent } from '../composables/useManagedContent'

const route = useRoute()
const router = useRouter()
const collection = computed(() => siteContent.lifeCollections.find((item) => item.slug === route.params.slug) ?? siteContent.lifeCollections[0])
const galleryImages = computed(() => {
  const images = collection.value?.images?.filter((image) => image.image) ?? []
  if (images.length) return images
  if (!collection.value?.image) return []
  return [{
    id: `${collection.value.slug}-cover`,
    image: collection.value.image,
    alt: collection.value.imageAlt,
    caption: collection.value.caption,
    description: collection.value.note,
  }]
})
const activeImageIndex = ref<number | null>(null)
const activeImage = computed(() => activeImageIndex.value === null ? null : galleryImages.value[activeImageIndex.value])

const returnHome = () => {
  if (window.history.length > 1) router.back()
  else router.push('/')
}

const showPreviousImage = () => {
  if (activeImageIndex.value === null || !galleryImages.value.length) return
  activeImageIndex.value = (activeImageIndex.value - 1 + galleryImages.value.length) % galleryImages.value.length
}

const showNextImage = () => {
  if (activeImageIndex.value === null || !galleryImages.value.length) return
  activeImageIndex.value = (activeImageIndex.value + 1) % galleryImages.value.length
}
</script>

<template>
  <main class="life-gallery-page">
    <header class="gallery-nav page-width">
      <RouterLink class="gallery-home" to="/life" aria-label="返回生活模块">生活影集</RouterLink>
      <nav class="gallery-tabs" aria-label="生活影集分类">
        <RouterLink v-for="item in siteContent.lifeCollections" :key="item.slug" :to="`/life/${item.slug}`" :class="['gallery-tab', { 'is-active': item.slug === collection.slug }]">
          {{ item.title }}
        </RouterLink>
      </nav>
      <button class="gallery-back" type="button" @click="returnHome">回到首页</button>
    </header>

    <section class="gallery-intro page-width">
      <p class="gallery-kicker">PERSONAL EXHIBITION · {{ collection.index }}</p>
      <h1>{{ collection.title }}</h1>
      <p>{{ collection.intro }} <span class="gallery-count">· {{ galleryImages.length }} 张作品</span></p>
    </section>

    <section class="gallery-wall page-width" :aria-label="`${collection.title}图片展`">
      <button v-for="(image, index) in galleryImages" :key="image.id" type="button" :class="['gallery-tile', `gallery-tile--${index % 5}`]" @click="activeImageIndex = index">
        <img :src="getContentImageUrl(image.image)" :alt="image.alt || image.caption || collection.title" />
        <span class="tile-caption"><strong>{{ image.caption || collection.caption }}</strong><small>{{ String(index + 1).padStart(2, '0') }} / {{ String(galleryImages.length).padStart(2, '0') }}</small></span>
      </button>
      <p v-if="!galleryImages.length" class="gallery-empty">这个影集还没有图片。</p>
    </section>

    <footer class="gallery-footer page-width"><span>一段生活，慢慢收藏。</span><button type="button" @click="returnHome">回到生活模块 <span aria-hidden="true">↗</span></button></footer>

    <div v-if="activeImage" class="image-lightbox" role="dialog" aria-modal="true" :aria-label="activeImage.caption || collection.title" @click.self="activeImageIndex = null">
      <button class="lightbox-close" type="button" aria-label="关闭图片" @click="activeImageIndex = null">×</button>
      <div class="lightbox-layout">
        <div class="lightbox-stage">
          <button v-if="galleryImages.length > 1" class="lightbox-arrow lightbox-previous" type="button" aria-label="上一张" @click="showPreviousImage">‹</button>
          <img :src="getContentImageUrl(activeImage.image)" :alt="activeImage.alt || activeImage.caption || collection.title" />
          <button v-if="galleryImages.length > 1" class="lightbox-arrow lightbox-next" type="button" aria-label="下一张" @click="showNextImage">›</button>
        </div>
        <aside class="lightbox-note">
          <p class="note-label">{{ collection.title }} · {{ String((activeImageIndex ?? 0) + 1).padStart(2, '0') }}</p>
          <h2>{{ activeImage.caption || collection.caption }}</h2>
          <p class="lightbox-description">{{ activeImage.description || collection.note }}</p>
          <div class="note-rule"></div>
          <p class="note-foot">{{ collection.intro }}</p>
        </aside>
      </div>
    </div>
  </main>
</template>

<style scoped>
.life-gallery-page { min-height: 100vh; padding-bottom: 28px; background: linear-gradient(165deg, var(--bg-start), var(--bg-end)); color: var(--ink); }
.gallery-nav { position: sticky; top: 0; z-index: 20; display: grid; grid-template-columns: 1fr auto 1fr; align-items: center; min-height: 66px; border-bottom: 1px solid var(--line); background: color-mix(in srgb, var(--bg-start) 90%, transparent); backdrop-filter: blur(16px); }
.gallery-home { color: var(--ink); font-size: 12px; font-weight: 700; letter-spacing: .08em; }
.gallery-tabs { display: flex; align-items: center; gap: clamp(14px, 3vw, 34px); }
.gallery-tab { position: relative; padding: 23px 0 21px; color: var(--muted); font-size: 13px; transition: color 180ms ease; }
.gallery-tab::after { position: absolute; right: 0; bottom: 13px; left: 0; height: 1px; background: var(--accent); content: ''; transform: scaleX(0); transition: transform 180ms ease; }
.gallery-tab:hover, .gallery-tab.is-active { color: var(--accent); }
.gallery-tab.is-active::after { transform: scaleX(1); }
.gallery-back { justify-self: end; border: 0; background: transparent; color: var(--muted); font: inherit; font-size: 12px; cursor: pointer; transition: color 180ms ease; }
.gallery-back:hover, .gallery-footer button:hover { color: var(--accent); }
.gallery-intro { padding-block: clamp(44px, 8vw, 90px) 32px; }
.gallery-kicker { margin: 0 0 12px; color: var(--accent); font: 10px var(--mono); letter-spacing: .16em; }
.gallery-intro h1 { margin: 0; font: 400 clamp(38px, 6vw, 68px)/1.1 Georgia, 'Songti SC', serif; }
.gallery-intro > p:last-child { max-width: 560px; margin: 16px 0 0; color: var(--muted); font-size: 14px; line-height: 1.8; }
.gallery-count { color: var(--accent); font: 10px var(--mono); }
.gallery-wall { columns: 3 240px; column-gap: 16px; padding-bottom: 12px; }
.gallery-tile { position: relative; display: block; width: 100%; margin: 0 0 16px; padding: 0; overflow: hidden; break-inside: avoid; border: 1px solid var(--line); background: var(--card-bg); text-align: left; cursor: zoom-in; box-shadow: 0 3px 12px rgba(0,0,0,.07); transition: transform 180ms ease, box-shadow 180ms ease; }
.gallery-tile:hover { transform: translateY(-2px); box-shadow: 0 7px 20px rgba(0,0,0,.12); }
.gallery-tile img { display: block; width: 100%; height: auto; max-height: 530px; object-fit: cover; }
.gallery-tile--1 img, .gallery-tile--4 img { max-height: 300px; }
.tile-caption { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 11px 12px; color: var(--ink); }
.tile-caption strong { overflow: hidden; font: 400 15px Georgia, 'Songti SC', serif; text-overflow: ellipsis; white-space: nowrap; }
.tile-caption small { flex: none; color: var(--muted); font: 9px var(--mono); }
.gallery-empty { padding: 40px 0; color: var(--muted); font-size: 13px; }
.image-lightbox { position: fixed; inset: 0; z-index: 100; display: grid; place-items: center; padding: clamp(18px, 4vw, 58px); background: rgba(8,7,6,.92); backdrop-filter: blur(12px); }
.lightbox-close { position: absolute; top: 18px; right: 22px; z-index: 2; width: 40px; height: 40px; border: 1px solid rgba(255,255,255,.3); border-radius: 50%; background: rgba(255,255,255,.08); color: #fff; font-size: 25px; cursor: pointer; }
.lightbox-layout { --lightbox-height: min(82vh, 860px, calc(100vh - 120px)); display: grid; grid-template-columns: minmax(0, 1fr) minmax(250px, 320px); gap: clamp(18px, 4vw, 56px); align-items: center; width: min(1320px, 100%); max-height: 100%; }
.lightbox-stage { position: relative; display: grid; min-width: 0; min-height: 0; height: var(--lightbox-height); place-items: center; }
.lightbox-stage img { display: block; width: auto; height: auto; max-width: 100%; max-height: var(--lightbox-height); object-fit: contain; box-shadow: 0 12px 50px rgba(0,0,0,.4); }
.lightbox-arrow { position: absolute; top: 50%; z-index: 1; display: grid; width: 42px; height: 42px; place-items: center; border: 1px solid rgba(255,255,255,.3); border-radius: 50%; background: rgba(0,0,0,.3); color: white; font: 30px/1 Georgia, serif; transform: translateY(-50%); cursor: pointer; }
.lightbox-previous { left: 12px; }
.lightbox-next { right: 12px; }
.lightbox-note { align-self: center; max-height: var(--lightbox-height); overflow-y: auto; color: #f2eee8; }
.note-label { position: relative; margin: 0 0 12px; color: var(--accent); font: 10px var(--mono); letter-spacing: .12em; }
.lightbox-note h2 { margin: 0; font: 400 28px/1.25 Georgia, 'Songti SC', serif; }
.lightbox-description { margin: 18px 0; color: rgba(242,238,232,.86); font-size: 14px; line-height: 1.9; white-space: pre-wrap; }
.note-rule { width: 44px; height: 1px; margin: 22px 0; background: var(--accent); }
.note-foot { max-width: 340px; margin: 0; color: rgba(242,238,232,.58); font-size: 12px; line-height: 1.8; }
.gallery-footer { display: flex; justify-content: space-between; gap: 14px; margin-top: clamp(34px, 6vw, 72px); padding-top: 16px; border-top: 1px solid var(--line); color: var(--muted); font-size: 11px; }
.gallery-footer button { padding: 0; border: 0; background: transparent; color: inherit; font: inherit; cursor: pointer; transition: color 180ms ease; }
@media (max-width: 680px) {
  .gallery-nav { grid-template-columns: 1fr auto; gap: 4px 16px; padding-block: 10px; }
  .gallery-tabs { grid-column: 1 / -1; grid-row: 2; justify-content: space-between; gap: 10px; }
  .gallery-tab { padding: 11px 0 9px; font-size: 12px; }
  .gallery-tab::after { bottom: 4px; }
  .gallery-back { grid-column: 2; grid-row: 1; }
  .gallery-wall { columns: 2 145px; column-gap: 9px; }
  .gallery-tile { margin-bottom: 9px; }
  .tile-caption { align-items: flex-start; flex-direction: column; gap: 5px; padding: 9px; }
  .lightbox-layout { --lightbox-height: min(63vh, 680px); grid-template-columns: 1fr; grid-template-rows: minmax(0, 1fr) auto; gap: 12px; }
  .lightbox-note { max-height: 26vh; overflow-y: auto; padding-inline: 4px; }
  .lightbox-note h2 { font-size: 21px; }
  .lightbox-description { margin: 9px 0; font-size: 12px; }
  .note-rule { margin: 12px 0; }
  .note-foot { font-size: 10px; }
}
</style>
