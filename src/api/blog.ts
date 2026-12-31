import { request } from './http'

export interface ProfileData {
  name: string
  personality: string
  major: string
  location: string
  status: string
  motto: string
  introduction: string
  avatar: string
  banner: string
}

export interface AreaData {
  id?: number
  coreKey?: string
  number: string
  category: string
  title: string
  description: string
  tone: string
  image: string
  isCore?: boolean
  sortOrder?: number
}

export interface UpdateBriefData {
  id: number
  title: string
  type: string
  time: string
  content?: string
  images?: string[]
  createdAt?: string
}

export interface AreaCategoryData {
  id?: number
  name: string
  description: string
  items: UpdateBriefData[]
}

export interface AreaDetailData {
  title: string
  description: string
  categories: AreaCategoryData[]
}

export interface TechSkillData {
  id?: number
  name: string
  url: string
}

export interface TechGroupData {
  id?: number
  title: string
  skills: TechSkillData[]
}

export interface LifeImageData {
  id?: number
  image: string
  alt: string
  caption: string
  description: string
}

export interface LifeCollectionData {
  id?: number
  slug: string
  title: string
  index: string
  image: string
  imageAlt: string
  intro: string
  caption: string
  note: string
  images?: LifeImageData[]
}

export interface RecentPostData {
  id?: number
  date: string
  title: string
  category: string
  summary?: string
}

export interface VisitorNoteData {
  id?: number
  name: string
  date: string
  message: string
  status?: string
  createdAt?: string
}

export interface HomeData {
  profile: ProfileData
  areas: AreaData[]
  areaDetails: Record<string, AreaDetailData>
  techGroups: TechGroupData[]
  recentPosts: RecentPostData[]
  lifeCollections: LifeCollectionData[]
  visitorNotes: VisitorNoteData[]
  stats: {
    guestbookCount: number
    pageViews: number
  }
}

export interface UpdateDetailData {
  id: number
  title: string
  type: string
  time: string
  content: string
  viewCount?: number
  images?: { id?: number; image: string; alt?: string }[]
}

export interface AdminUser {
  id: number
  username: string
  nickname: string
  avatar: string
}

export const loginAdmin = (username: string, password: string) =>
  request<{ token: string; user: AdminUser }>('/admin/login', {
    method: 'POST',
    body: { username, password },
  })

export const fetchAdminMe = () => request<AdminUser>('/admin/me')

export const fetchHome = () => request<HomeData>('/home')

export const fetchUpdate = (id: number) => request<UpdateDetailData>(`/updates/${id}`)

export interface GuestbookPageData {
  list: VisitorNoteData[]
  total: number
  page: number
  pageSize: number
}

export const fetchGuestbook = (page = 1, pageSize = 3) =>
  request<GuestbookPageData>(`/guestbook?page=${page}&pageSize=${pageSize}`)

export const createGuestbook = (name: string, message: string) =>
  request<VisitorNoteData>('/guestbook', {
    method: 'POST',
    body: { name, message },
  })

export const recordPageView = () => request<{ pageViews: number }>('/stats/view', { method: 'POST' })

export const deleteGuestbookMessage = (id: number) =>
  request<{ id: number }>(`/admin/guestbook/${id}`, { method: 'DELETE' })

export const saveAllContent = (payload: unknown) =>
  request<{ saved: boolean }>('/admin/content', { method: 'PUT', body: payload })
