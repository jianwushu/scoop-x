<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { CheckScoopInstalled, GetConfig, RefreshAll } from '../wailsjs/go/main/App'
import { EventsOn } from '../wailsjs/runtime/runtime'
import Sidebar from './components/layout/Sidebar.vue'
import TitleBar from './components/layout/TitleBar.vue'

const route = useRoute()
const ready = ref(false)
const scoopInstalled = ref(false)
const refreshing = ref(false)

function applyTheme(theme: string) {
  const root = document.documentElement
  root.classList.remove('dark')

  if (theme === 'dark') {
    root.classList.add('dark')
  } else if (theme === 'system') {
    if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
      root.classList.add('dark')
    }
  }
}

onMounted(async () => {
  try {
    scoopInstalled.value = await CheckScoopInstalled()
  } catch (e) {
    console.error('Failed to check scoop:', e)
  }

  // Restore theme from config
  try {
    const config = await GetConfig()
    if (config?.theme) {
      applyTheme(config.theme)
      localStorage.setItem('scoop-x-theme', config.theme)
    }
  } catch (e) {
    console.error('Failed to load config for theme:', e)
  }

  ready.value = true

  // Trigger background refresh of all cached data
  if (scoopInstalled.value) {
    refreshInBackground()
  }
})

async function refreshInBackground() {
  refreshing.value = true
  try {
    await RefreshAll()
  } catch (e) {
    console.error('Background refresh failed:', e)
  }
  refreshing.value = false
}

// Listen for cache refresh events from Go backend
EventsOn('cache-refreshed', () => {
  // The event just signals that data has been updated
  // Individual views will pick up new data on next navigation or explicit reload
})
</script>

<template>
  <div class="flex flex-col h-screen w-screen overflow-hidden">
    <!-- Title Bar -->
    <TitleBar />

    <!-- Main Content -->
    <div class="flex flex-1 overflow-hidden">
      <!-- Sidebar -->
      <Sidebar :current-route="route.path" />

      <!-- Content Area -->
      <main class="flex-1 overflow-y-auto p-6">
        <div v-if="!ready" class="flex items-center justify-center h-full">
          <div class="text-center">
            <div class="w-8 h-8 border-2 border-primary-500 border-t-transparent rounded-full spinner mx-auto mb-3"></div>
            <p class="text-gray-500">正在加载...</p>
          </div>
        </div>

        <div v-else-if="!scoopInstalled" class="flex items-center justify-center h-full">
          <div class="glass-panel p-8 max-w-md text-center">
            <div class="w-16 h-16 bg-amber-100 rounded-2xl flex items-center justify-center mx-auto mb-4">
              <svg class="w-8 h-8 text-amber-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.082 16.5c-.77.833.192 2.5 1.732 2.5z" />
              </svg>
            </div>
            <h2 class="text-xl font-semibold text-gray-800 mb-2">未检测到 Scoop</h2>
            <p class="text-gray-500 mb-6">
              请先安装 Scoop 包管理器后再使用本工具。
            </p>
            <a href="https://scoop.sh/" target="_blank" class="btn-primary inline-block">
              了解如何安装 Scoop
            </a>
          </div>
        </div>

        <router-view v-else v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>
