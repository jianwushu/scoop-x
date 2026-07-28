<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { GetPackageInfo, InstallPackage, UninstallPackage, UpdatePackage } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'

interface PackageDetail {
  name: string
  version: string
  description: string
  homepage: string
  license: string
  installed: boolean
  updatable: boolean
  bucket: string
}

const route = useRoute()
const router = useRouter()
const pkg = ref<PackageDetail | null>(null)
const loading = ref(true)
const operating = ref(false)
const progressLines = ref<string[]>([])
const showProgress = ref(false)

const name = route.params.name as string

onMounted(async () => {
  try {
    pkg.value = await GetPackageInfo(name)
  } catch (e) {
    console.error('Failed to load package info:', e)
  }
  loading.value = false
})

// Listen for progress events
EventsOn('install-progress', (data: any) => {
  if (data.package === name) {
    progressLines.value.push(data.line)
  }
})

EventsOn('uninstall-progress', (data: any) => {
  if (data.package === name) {
    progressLines.value.push(data.line)
  }
})

EventsOn('update-progress', (data: any) => {
  if (data.package === name) {
    progressLines.value.push(data.line)
  }
})

async function handleInstall() {
  operating.value = true
  showProgress.value = true
  progressLines.value = []
  try {
    await InstallPackage(name)
    if (pkg.value) {
      pkg.value.installed = true
      pkg.value.updatable = false
    }
  } catch (e) {
    alert(`安装失败: ${e}`)
  }
  operating.value = false
}

async function handleUninstall() {
  if (!confirm(`确定要卸载 ${name} 吗？`)) return
  operating.value = true
  showProgress.value = true
  progressLines.value = []
  try {
    await UninstallPackage(name)
    if (pkg.value) {
      pkg.value.installed = false
    }
  } catch (e) {
    alert(`卸载失败: ${e}`)
  }
  operating.value = false
}

async function handleUpdate() {
  operating.value = true
  showProgress.value = true
  progressLines.value = []
  try {
    await UpdatePackage(name)
    if (pkg.value) {
      pkg.value.updatable = false
    }
  } catch (e) {
    alert(`更新失败: ${e}`)
  }
  operating.value = false
}
</script>

<template>
  <div>
    <!-- Back Button -->
    <button @click="router.back()" class="btn-ghost mb-4 flex items-center gap-1 text-sm">
      <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
      </svg>
      返回
    </button>

    <!-- Loading -->
    <div v-if="loading" class="glass-card p-8 animate-pulse">
      <div class="h-6 bg-gray-200/50 rounded w-48 mb-4"></div>
      <div class="h-4 bg-gray-200/50 rounded w-96 mb-2"></div>
      <div class="h-4 bg-gray-200/50 rounded w-64"></div>
    </div>

    <!-- Package Info -->
    <div v-else-if="pkg" class="space-y-4">
      <div class="glass-card p-6">
        <div class="flex items-start justify-between mb-4">
          <div>
            <h2 class="text-2xl font-bold text-gray-800 mb-1">{{ pkg.name }}</h2>
            <div class="flex items-center gap-2">
              <span class="text-sm text-gray-500 font-mono">v{{ pkg.version }}</span>
              <span v-if="pkg.bucket" class="badge badge-not-installed">{{ pkg.bucket }}</span>
              <span v-if="pkg.installed" class="badge badge-installed">已安装</span>
              <span v-if="pkg.updatable" class="badge badge-updatable">可更新</span>
            </div>
          </div>
          <div class="flex gap-2">
            <button
              v-if="!pkg.installed"
              @click="handleInstall"
              :disabled="operating"
              class="btn-primary"
            >
              {{ operating ? '安装中...' : '安装' }}
            </button>
            <template v-else>
              <button
                v-if="pkg.updatable"
                @click="handleUpdate"
                :disabled="operating"
                class="btn-primary"
              >
                {{ operating ? '更新中...' : '更新' }}
              </button>
              <button
                @click="handleUninstall"
                :disabled="operating"
                class="btn-danger"
              >
                卸载
              </button>
            </template>
          </div>
        </div>

        <p class="text-gray-600 mb-4">{{ pkg.description || '暂无描述' }}</p>

        <div class="grid grid-cols-2 gap-4">
          <div v-if="pkg.homepage">
            <label class="text-xs text-gray-400 mb-1 block">官网</label>
            <a
              :href="pkg.homepage"
              target="_blank"
              class="text-sm text-primary-500 hover:text-primary-600 flex items-center gap-1"
            >
              {{ pkg.homepage }}
              <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
              </svg>
            </a>
          </div>
          <div v-if="pkg.license">
            <label class="text-xs text-gray-400 mb-1 block">许可证</label>
            <span class="text-sm text-gray-600">{{ pkg.license }}</span>
          </div>
        </div>
      </div>

      <!-- Progress -->
      <div v-if="showProgress" class="glass-card p-5">
        <h3 class="text-sm font-semibold text-gray-600 mb-3">操作日志</h3>
        <div class="bg-gray-900 rounded-xl p-4 max-h-60 overflow-y-auto">
          <div v-if="progressLines.length === 0" class="flex items-center gap-2 text-gray-400 text-sm">
            <div class="w-4 h-4 border-2 border-gray-400 border-t-transparent rounded-full spinner"></div>
            等待输出...
          </div>
          <div v-else class="space-y-1">
            <p
              v-for="(line, i) in progressLines"
              :key="i"
              class="text-xs text-green-400 font-mono"
            >
              {{ line }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else class="glass-card p-16 text-center">
      <svg class="w-16 h-16 mx-auto mb-4 text-gray-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <p class="text-gray-500">未找到软件包 "{{ name }}"</p>
    </div>
  </div>
</template>
