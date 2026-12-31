import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './styles/main.css'
import App from './App.vue'
import router from './router'
import { initializeManagedContent } from './composables/useManagedContent'

const app = createApp(App).use(ElementPlus).use(router)

initializeManagedContent()
  .catch(() => undefined)
  .finally(() => app.mount('#app'))
