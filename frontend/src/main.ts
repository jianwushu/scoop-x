import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'
import './style.css'

// Restore theme from localStorage before mounting
const savedTheme = localStorage.getItem('scoop-x-theme')
if (savedTheme) {
  const root = document.documentElement
  root.classList.remove('dark')
  if (savedTheme === 'dark') {
    root.classList.add('dark')
  } else if (savedTheme === 'system') {
    if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
      root.classList.add('dark')
    }
  }
}

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
