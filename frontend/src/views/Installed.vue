<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { GetInstalledPackages, GetUpdatablePackages, UninstallPackage, UpdatePackage, UpdateAll } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { useRouter } from 'vue-router'

interface InstalledPackage {
  name: string
  version: string
  source: string
}

const router = useRouter()
const packages = ref<InstalledPackage[]>([])
const updatable = ref<InstalledPackage[]>([])
const loading = ref(true)
const searchQuery = ref('')
const sortBy = ref<'name' | 'source'>('name')
const updating = ref<Set<string>>(new Set())

// Pagination
const currentPage = ref(1)
const pageSize = ref(20)

let cleanupFn: (() => void) | null = null

const filteredPackages = computed(() => {
  let list = packages.value
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    list = list.filter(p => p.name.toLowerCase().includes(q))
  }
  return [...list].sort((a, b) => {
    if (sortBy.value === 'name') return a.name.localeCompare(b.name)
    return a.source.localeCompare(b.source)
  })
})

const totalPages = computed(() => Math.ceil(filteredPackages.value.length / pageSize.value))
const paginatedPackages = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredPackages.value.slice(start, start + pageSize.value)
})

const pageNumbers = computed(() => {
  const pages: number[] = []
  const total = totalPages.value
  const current = currentPage.value
  const maxVisible = 5

  let start = Math.max(1, current - Math.floor(maxVisible / 2))
  let end = Math.min(total, start + maxVisible - 1)

  if (end - start + 1 < maxVisible) {
    start = Math.max(1, end - maxVisible + 1)
  }

  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  return pages
})

function goToPage(page: number) {
  if (page < 1 || page > totalPages.value) return
  currentPage.value = page
}

// Reset page when filter changes
watch([searchQuery, sortBy], () => {
  currentPage.value = 1
})

function isUpdatable(name: string): boolean {
  return updatable.value.some(u => u.name === name)
}

async function loadData() {
  try {
    const [inst, upd] = await Promise.all([
      GetInstalledPackages(),
      GetUpdatablePackages(),
    ])
    packages.value = inst || []
    updatable.value = upd || []
  } catch (e) {
    console.error('Failed to load packages:', e)
  }
  loading.value = false
}

onMounted(async () => {
  await loadData()

  // Listen for background refresh events
  cleanupFn = EventsOn('cache-refreshed', () => {
    loadData()
  })
})

onUnmounted(() => {
  if (cleanupFn) cleanupFn()
})

function goToDetail(name: string) {
  router.push(`/package/${name}`)
}

async function handleUninstall(name: string) {
  if (!confirm(`确定要卸载 ${name} 吗？`)) return
  updating.value.add(name)
  try {
    await UninstallPackage(name)
    packages.value = packages.value.filter(p => p.name !== name)
    updatable.value = updatable.value.filter(u => u.name !== name)
  } catch (e) {
    alert(`卸载失败: ${e}`)
  }
  updating.value.delete(name)
}

async function handleUpdate(name: string) {
  updating.value.add(name)
  try {
    await UpdatePackage(name)
    updatable.value = updatable.value.filter(u => u.name !== name)
  } catch (e) {
    alert(`更新失败: ${e}`)
  }
  updating.value.delete(name)
}

async function handleUpdateAll() {
  for (const u of updatable.value) {
    updating.value.add(u.name)
  }
  try {
    await UpdateAll()
    updatable.value = []
  } catch (e) {
    alert(`更新失败: ${e}`)
  }
  updating.value.clear()
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h2 class="text-2xl font-bold text-gray-800">已安装软件</h2>
      <button
        v-if="updatable.length > 0"
        @click="handleUpdateAll"
        class="btn-primary flex items-center gap-2"
      >
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
        </svg>
        全部更新 ({{ updatable.length }})
      </button>
    </div>

    <!-- Search & Filter -->
    <div class="glass-card p-4 mb-4">
      <div class="flex gap-3">
        <input
          v-model="searchQuery"
          type="text"
          placeholder="搜索已安装的软件..."
          class="input-field flex-1"
        />
        <select v-model="sortBy" class="input-field w-32">
          <option value="name">按名称</option>
          <option value="source">按来源</option>
        </select>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="space-y-2">
      <div v-for="i in 8" :key="i" class="glass-card p-4 animate-pulse">
        <div class="flex items-center justify-between">
          <div class="space-y-2">
            <div class="h-4 bg-gray-200/50 rounded w-28"></div>
            <div class="h-3 bg-gray-200/50 rounded w-20"></div>
          </div>
          <div class="flex gap-2">
            <div class="h-8 bg-gray-200/50 rounded w-16"></div>
            <div class="h-8 bg-gray-200/50 rounded w-16"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Package List -->
    <div v-else-if="filteredPackages.length > 0" class="space-y-2">
      <div class="flex items-center justify-between mb-2">
        <p class="text-sm text-gray-500">共 {{ filteredPackages.length }} 个软件包</p>
        <p class="text-xs text-gray-400">第 {{ currentPage }} / {{ totalPages }} 页</p>
      </div>

      <div
        v-for="pkg in paginatedPackages"
        :key="pkg.name"
        class="glass-card p-4 hover:shadow-glass transition-all duration-200"
      >
        <div class="flex items-center justify-between">
          <div
            class="flex-1 min-w-0 cursor-pointer"
            @click="goToDetail(pkg.name)"
          >
            <div class="flex items-center gap-2 mb-1">
              <h3 class="text-sm font-semibold text-gray-800 hover:text-primary-600 transition-colors">
                {{ pkg.name }}
              </h3>
              <span class="text-xs text-gray-400 font-mono">{{ pkg.version }}</span>
              <span v-if="pkg.source" class="badge badge-not-installed text-[10px]">{{ pkg.source }}</span>
              <span v-if="isUpdatable(pkg.name)" class="badge badge-updatable text-[10px]">可更新</span>
            </div>
          </div>
          <div class="flex items-center gap-2 ml-4">
            <button
              v-if="isUpdatable(pkg.name)"
              @click.stop="handleUpdate(pkg.name)"
              :disabled="updating.has(pkg.name)"
              class="btn-primary text-xs px-3 py-1.5"
            >
              <span v-if="updating.has(pkg.name)" class="flex items-center gap-1">
                <div class="w-3 h-3 border-2 border-white border-t-transparent rounded-full spinner"></div>
                更新中
              </span>
              <span v-else>更新</span>
            </button>
            <button
              @click.stop="handleUninstall(pkg.name)"
              :disabled="updating.has(pkg.name)"
              class="btn-ghost text-xs text-red-500 hover:text-red-600 hover:bg-red-50/50 px-3 py-1.5"
            >
              卸载
            </button>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="flex items-center justify-center gap-1 pt-4">
        <button
          @click="goToPage(currentPage - 1)"
          :disabled="currentPage <= 1"
          class="btn-ghost text-xs px-2 py-1"
        >
          <
        </button>
        <button
          v-for="page in pageNumbers"
          :key="page"
          @click="goToPage(page)"
          :class="[
            'px-3 py-1 rounded-lg text-xs font-medium transition-all',
            page === currentPage
              ? 'bg-primary-500 text-white shadow-sm'
              : 'text-gray-600 hover:bg-white/50'
          ]"
        >
          {{ page }}
        </button>
        <button
          @click="goToPage(currentPage + 1)"
          :disabled="currentPage >= totalPages"
          class="btn-ghost text-xs px-2 py-1"
        >
          >
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="glass-card p-16 text-center">
      <svg class="w-16 h-16 mx-auto mb-4 text-gray-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
      </svg>
      <p class="text-gray-500">{{ searchQuery ? '未找到匹配的软件' : '暂无已安装的软件' }}</p>
    </div>
  </div>
</template>
