import { reactive, ref } from 'vue'
import { fetchHome, saveAllContent, type HomeData } from '../api/blog'
import { uploadImage } from '../api/http'

export interface UpdateBlock {
  id: string
  type: 'text' | 'image'
  text?: string
  image?: string | Blob
}

export interface UpdateContentSegment {
  type: 'text' | 'image'
  text?: string
  image?: string | Blob
  imageNumber?: number
}

export interface UpdateItem {
  id?: number
  title: string
  type: string
  time: string
  content?: string
  images?: (string | Blob)[]
  createdAt?: string
  blocks?: UpdateBlock[]
}

const IMAGE_TOKEN_PATTERN = /\[\[img:(\d+)\]\]/g

// 把正文拆成文字段与图片段：content 中用 [[img:N]] 引用 images 数组第 N 张图（从 1 开始），
// 未被引用的图片追加在末尾，兼容没有占位符的旧记录。
export const parseUpdateContent = (content: string, images: (string | Blob)[]): UpdateContentSegment[] => {
  const segments: UpdateContentSegment[] = []
  const used = new Set<number>()
  let imageNumber = 0
  let lastIndex = 0
  let match: RegExpExecArray | null
  IMAGE_TOKEN_PATTERN.lastIndex = 0
  while ((match = IMAGE_TOKEN_PATTERN.exec(content)) !== null) {
    const before = content.slice(lastIndex, match.index).replace(/^\n+|\n+$/g, '')
    if (before.trim()) segments.push({ type: 'text', text: before })
    const imageIndex = Number(match[1]) - 1
    if (imageIndex >= 0 && imageIndex < images.length && !used.has(imageIndex)) {
      used.add(imageIndex)
      imageNumber += 1
      segments.push({ type: 'image', image: images[imageIndex], imageNumber })
    }
    lastIndex = match.index + match[0].length
  }
  const rest = content.slice(lastIndex).replace(/^\n+|\n+$/g, '')
  if (rest.trim()) segments.push({ type: 'text', text: rest })
  images.forEach((image, index) => {
    if (used.has(index)) return
    imageNumber += 1
    segments.push({ type: 'image', image, imageNumber })
  })
  return segments
}

const createBlockId = () => `block-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`

const buildBlocksFromContent = (content: string, images: (string | Blob)[]): UpdateBlock[] => {
  return parseUpdateContent(content, images).map((segment) => (
    segment.type === 'text'
      ? { id: createBlockId(), type: 'text', text: segment.text ?? '' }
      : { id: createBlockId(), type: 'image', image: segment.image ?? '' }
  ))
}

export interface AreaCategory {
  id?: number
  name: string
  description: string
  items: UpdateItem[]
}

export interface AreaDetail {
  title: string
  description: string
  categories: AreaCategory[]
}

export interface AreaSummary {
  id?: number
  coreKey?: string
  number: string
  category: string
  title: string
  description: string
  tone: string
  image: string | Blob
  isCore?: boolean
}

export interface TechGroup {
  id?: number
  title: string
  skills: { id?: number; name: string; url: string }[]
}

export interface RecentPost {
  id?: number
  date: string
  title: string
  category: string
  summary?: string
}

export interface VisitorNote {
  id?: number
  name: string
  date: string
  message: string
  status?: string
}

export interface LifeGalleryImage {
  id?: number | string
  image: string | Blob
  alt: string
  caption: string
  description: string
}

export interface LifeCollection {
  id?: number
  slug: string
  title: string
  index: string
  image: string | Blob
  imageAlt: string
  intro: string
  caption: string
  note: string
  images?: LifeGalleryImage[]
}

const imageUrlCache = new WeakMap<Blob, string>()

export const siteContent = reactive({
  profile: {
    name: '',
    personality: '',
    major: '',
    location: '',
    status: '',
    motto: '',
    introduction: '',
    avatar: '' as string | Blob,
    banner: '' as string | Blob,
  },
  areas: [] as AreaSummary[],
  areaDetails: {} as Record<string, AreaDetail>,
  techGroups: [] as TechGroup[],
  recentPosts: [] as RecentPost[],
  visitorNotes: [] as VisitorNote[],
  lifeCollections: [] as LifeCollection[],
  stats: {
    guestbookCount: 0,
    pageViews: 0,
  },
})

export const contentReady = ref(false)

const applyHome = (data: HomeData) => {
  siteContent.profile = {
    name: data.profile?.name ?? '',
    personality: data.profile?.personality ?? '',
    major: data.profile?.major ?? '',
    location: data.profile?.location ?? '',
    status: data.profile?.status ?? '',
    motto: data.profile?.motto ?? '',
    introduction: data.profile?.introduction ?? '',
    avatar: data.profile?.avatar ?? '',
    banner: data.profile?.banner ?? '',
  }
  siteContent.areas = (data.areas ?? []).map((area) => ({
    id: area.id,
    coreKey: area.coreKey || undefined,
    number: area.number,
    category: area.category,
    title: area.title,
    description: area.description,
    tone: area.tone,
    image: area.image ?? '',
    isCore: area.isCore,
  }))
  const details: Record<string, AreaDetail> = {}
  for (const [title, detail] of Object.entries(data.areaDetails ?? {})) {
    details[title] = {
      title: detail.title,
      description: detail.description,
      categories: (detail.categories ?? []).map((category) => ({
        id: category.id,
        name: category.name,
        description: category.description,
        items: (category.items ?? []).map((item) => ({
          id: item.id,
          title: item.title,
          type: item.type,
          time: item.time,
          content: item.content ?? '',
          images: [...(item.images ?? [])],
          createdAt: item.createdAt ?? '',
          blocks: buildBlocksFromContent(item.content ?? '', item.images ?? []),
        })),
      })),
    }
  }
  siteContent.areaDetails = details
  siteContent.techGroups = (data.techGroups ?? []).map((group) => ({
    id: group.id,
    title: group.title,
    skills: (group.skills ?? []).map((skill) => ({ id: skill.id, name: skill.name, url: skill.url })),
  }))
  siteContent.recentPosts = (data.recentPosts ?? []).map((post) => ({
    id: post.id,
    date: post.date,
    title: post.title,
    category: post.category,
    summary: post.summary,
  }))
  siteContent.visitorNotes = (data.visitorNotes ?? []).map((note) => ({
    id: note.id,
    name: note.name,
    date: note.date,
    message: note.message,
    status: note.status,
  }))
  siteContent.lifeCollections = (data.lifeCollections ?? []).map((collection) => ({
    id: collection.id,
    slug: collection.slug,
    title: collection.title,
    index: collection.index,
    image: collection.image ?? '',
    imageAlt: collection.imageAlt ?? '',
    intro: collection.intro ?? '',
    caption: collection.caption ?? '',
    note: collection.note ?? '',
    images: (collection.images ?? []).map((image) => ({
      id: image.id,
      image: image.image,
      alt: image.alt ?? '',
      caption: image.caption ?? '',
      description: image.description ?? '',
    })),
  }))
  siteContent.stats = {
    guestbookCount: data.stats?.guestbookCount ?? 0,
    pageViews: data.stats?.pageViews ?? 0,
  }
}

let initialization: Promise<void> | null = null

export const initializeManagedContent = () => {
  if (contentReady.value) return Promise.resolve()
  if (initialization) return initialization
  initialization = fetchHome()
    .then((data) => {
      applyHome(data)
      contentReady.value = true
    })
    .catch((error) => {
      initialization = null
      console.error('[content] 首页数据加载失败', error)
      throw error
    })
  return initialization
}

export const refreshManagedContent = async () => {
  const data = await fetchHome()
  applyHome(data)
  contentReady.value = true
}

const uploadIfBlob = async (value: string | Blob | null | undefined, dir: string): Promise<string> => {
  if (!value) return ''
  if (typeof value === 'string') return value
  return uploadImage(value, dir)
}

export const saveManagedContent = async () => {
  const profile = {
    name: siteContent.profile.name,
    personality: siteContent.profile.personality,
    major: siteContent.profile.major,
    location: siteContent.profile.location,
    status: siteContent.profile.status,
    motto: siteContent.profile.motto,
    introduction: siteContent.profile.introduction,
    avatar: await uploadIfBlob(siteContent.profile.avatar, 'avatar'),
    banner: await uploadIfBlob(siteContent.profile.banner, 'banner'),
  }

  const areas = []
  for (const area of siteContent.areas) {
    const detail = siteContent.areaDetails[area.title]
    if (!detail) {
      throw new Error(`模块「${area.title}」缺少分类数据，请刷新页面后重试`)
    }
    const categories = []
    for (const category of detail?.categories ?? []) {
      const items = []
      for (const item of category.items) {
        const images: string[] = []
        let content = item.content ?? ''
        if (item.blocks && item.blocks.length) {
          // 按块顺序生成正文：文字原样保留，图片上传后在正文中写入 [[img:N]] 占位符
          const parts: string[] = []
          for (const block of item.blocks) {
            if (block.type === 'text') {
              const text = (block.text ?? '').trim()
              if (text) parts.push(text)
              continue
            }
            const url = await uploadIfBlob(block.image, 'updates')
            if (!url) continue
            images.push(url)
            parts.push(`[[img:${images.length}]]`)
          }
          content = parts.join('\n')
        } else if (item.blocks) {
          content = ''
        } else {
          for (const image of item.images ?? []) {
            const url = await uploadIfBlob(image, 'updates')
            if (url) images.push(url)
          }
        }
        items.push({
          title: item.title,
          type: item.type,
          time: item.time,
          content,
          images,
          createdAt: item.createdAt ?? '',
        })
      }
      categories.push({ name: category.name, description: category.description ?? '', items })
    }
    areas.push({
      coreKey: area.coreKey ?? '',
      number: area.number,
      category: area.category,
      title: area.title,
      description: area.description,
      tone: area.tone,
      image: await uploadIfBlob(area.image, 'areas'),
      categories,
    })
  }

  const techGroups = siteContent.techGroups.map((group) => ({
    title: group.title,
    skills: group.skills.map((skill) => ({ name: skill.name, url: skill.url })),
  }))

  const lifeCollections = []
  for (const collection of siteContent.lifeCollections) {
    const images = []
    for (const image of collection.images ?? []) {
      const url = await uploadIfBlob(image.image, 'life')
      if (!url) continue
      images.push({
        image: url,
        alt: image.alt ?? '',
        caption: image.caption ?? '',
        description: image.description ?? '',
      })
    }
    lifeCollections.push({
      slug: collection.slug,
      title: collection.title,
      index: collection.index,
      image: await uploadIfBlob(collection.image, 'life'),
      imageAlt: collection.imageAlt,
      intro: collection.intro,
      caption: collection.caption,
      note: collection.note,
      images,
    })
  }

  await saveAllContent({ profile, areas, techGroups, lifeCollections })
  await refreshManagedContent()
}

export const getContentImageUrl = (image: string | Blob | null | undefined) => {
  if (!image) return ''
  if (typeof image === 'string') return image
  const cached = imageUrlCache.get(image)
  if (cached) return cached
  const url = URL.createObjectURL(image)
  imageUrlCache.set(image, url)
  return url
}
