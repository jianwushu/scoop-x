<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { GetConfig, SaveConfig } from '../../wailsjs/go/main/App'

interface AppConfig {
  scoopPath: string
  proxy: string
  autoUpdateCheck: boolean
  theme: string
}

const config = ref<AppConfig>({
  scoopPath: '',
  proxy: '',
  autoUpdateCheck: true,
  theme: 'light',
})
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)

function applyTheme(theme: string) {
  const root = document.documentElement
  root.classList.remove('dark')

  if (theme === 'dark') {
    root.classList.add('dark')
  } else if (theme === 'system') {
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    if (prefersDark) {
      root.classList.add('dark')
    }
  }
  // 'light' - no class needed
}

// Watch for theme changes and apply immediately
watch(() => config.value.theme, (newTheme) => {
  if (!loading.value) {
    applyTheme(newTheme)
  }
})

// Listen for system theme changes when using 'system' theme
let mediaQuery: MediaQueryList | null = null
function setupSystemThemeListener() {
  if (mediaQuery) {
    mediaQuery.removeEventListener('change', onSystemThemeChange)
  }
  if (config.value.theme === 'system') {
    mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQuery.addEventListener('change', onSystemThemeChange)
  }
}

function onSystemThemeChange(e: MediaQueryListEvent) {
  if (config.value.theme === 'system') {
    const root = document.documentElement
    if (e.matches) {
      root.classList.add('dark')
    } else {
      root.classList.remove('dark')
    }
  }
}

onMounted(async () => {
  try {
    config.value = await GetConfig()
    applyTheme(config.value.theme)
    setupSystemThemeListener()
  } catch (e) {
    console.error('Failed to load config:', e)
  }
  loading.value = false
})

async function handleSave() {
  saving.value = true
  saved.value = false
  try {
    await SaveConfig(config.value)
    applyTheme(config.value.theme)
    setupSystemThemeListener()
    // Store theme preference locally for immediate restore on next load
    localStorage.setItem('scoop-x-theme', config.value.theme)
    saved.value = true
    setTimeout(() => { saved.value = false }, 2000)
  } catch (e) {
    alert(`保存失败: ${e}`)
  }
  saving.value = false
}
</script>

<template>
  <div>
    <h2 class="text-2xl font-bold text-gray-800 mb-6">设置</h2>

    <div v-if="loading" class="space-y-4">
      <div v-for="i in 3" :key="i" class="glass-card p-5 animate-pulse">
        <div class="h-4 bg-gray-200/50 rounded w-24 mb-3"></div>
        <div class="h-10 bg-gray-200/50 rounded"></div>
      </div>
    </div>

    <div v-else class="space-y-4">
      <!-- Scoop Path -->
      <div class="glass-card p-5">
        <label class="text-sm font-medium text-gray-700 mb-2 block">Scoop 安装路径</label>
        <input
          v-model="config.scoopPath"
          type="text"
          class="input-field"
          placeholder="C:\Users\username\scoop"
        />
        <p class="text-xs text-gray-400 mt-1.5">Scoop 的根目录路径</p>
      </div>

      <!-- Proxy -->
      <div class="glass-card p-5">
        <label class="text-sm font-medium text-gray-700 mb-2 block">代理设置</label>
        <input
          v-model="config.proxy"
          type="text"
          class="input-field"
          placeholder="http://127.0.0.1:7890 (留空表示不使用代理)"
        />
        <p class="text-xs text-gray-400 mt-1.5">设置 HTTP 代理地址</p>
      </div>

      <!-- Auto Update -->
      <div class="glass-card p-5">
        <div class="flex items-center justify-between">
          <div>
            <label class="text-sm font-medium text-gray-700 block">自动检查更新</label>
            <p class="text-xs text-gray-400 mt-0.5">启动时自动检查软件更新</p>
          </div>
          <button
            @click="config.autoUpdateCheck = !config.autoUpdateCheck"
            :class="[
              'relative w-11 h-6 rounded-full transition-colors duration-200',
              config.autoUpdateCheck ? 'bg-primary-500' : 'bg-gray-300'
            ]"
          >
            <div
              :class="[
                'absolute top-0.5 w-5 h-5 bg-white rounded-full shadow transition-transform duration-200',
                config.autoUpdateCheck ? 'translate-x-[22px]' : 'translate-x-0.5'
              ]"
            ></div>
          </button>
        </div>
      </div>

      <!-- Theme -->
      <div class="glass-card p-5">
        <label class="text-sm font-medium text-gray-700 mb-3 block">主题</label>
        <div class="flex gap-3">
          <button
            v-for="theme in ['light', 'dark', 'system']"
            :key="theme"
            @click="config.theme = theme"
            :class="[
              'px-4 py-2 rounded-xl text-sm font-medium transition-all',
              config.theme === theme
                ? 'bg-primary-500 text-white shadow-sm'
                : 'bg-white/50 text-gray-600 hover:bg-white/70'
            ]"
          >
            {{ theme === 'light' ? '浅色' : theme === 'dark' ? '深色' : '跟随系统' }}
          </button>
        </div>
        <p class="text-xs text-gray-400 mt-2">切换后点击「保存设置」生效</p>
      </div>

      <!-- Save Button -->
      <div class="flex items-center gap-3">
        <button @click="handleSave" :disabled="saving" class="btn-primary">
          {{ saving ? '保存中...' : '保存设置' }}
        </button>
        <transition name="fade">
          <span v-if="saved" class="text-sm text-green-600 flex items-center gap-1">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
            已保存
          </span>
        </transition>
      </div>
    </div>
  </div>
</template>
