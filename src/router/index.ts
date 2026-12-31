import { createRouter, createWebHashHistory } from 'vue-router'
import HomePage from '../pages/HomePage.vue'
import UpdateDetail from '../pages/UpdateDetail.vue'
import AreaPage from '../pages/AreaPage.vue'
import LifeGallery from '../pages/LifeGallery.vue'
import AdminPage from '../pages/AdminPage.vue'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', name: 'home', component: HomePage },
    { path: '/area/:title', name: 'area', component: AreaPage, props: true },
    { path: '/update/:area/:id', name: 'update-detail', component: UpdateDetail, props: true },
    { path: '/life', redirect: '/life/city-walk' },
    { path: '/life/:slug', name: 'life-gallery', component: LifeGallery },
    { path: '/manage/content', name: 'admin-content', component: AdminPage },
  ],
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      if (to.path === '/' && from.path !== '/') {
        return { left: 0, top: homeScrollPosition, behavior: 'instant' }
      }
      return savedPosition
    }
    if (to.hash) return { el: to.hash, behavior: 'smooth' }
    if (to.path === '/' && from.path !== '/') return { left: 0, top: homeScrollPosition, behavior: 'instant' }
    if (to.path.startsWith('/update') && from.path.startsWith('/update')) return false
    return { top: 0, behavior: 'instant' }
  },
})

let homeScrollPosition = 0
if ('scrollRestoration' in window.history) window.history.scrollRestoration = 'manual'
router.beforeEach((_, from) => {
  if (from.path === '/') homeScrollPosition = window.scrollY
})

export default router
