<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { SearchPackages, SearchPackagesInBucket, ListBucketPackages, ListBuckets } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { useRouter } from 'vue-router'

interface SearchResult {
  name: string
  version: string
  source: string
  description: string
  installed: boolean
}

interface Bucket {
  name: string
  source: string
}

const router = useRouter()
const keyword = ref('')
const results = ref<SearchResult[]>([])
const searching = ref(false)
const searched = ref(false)
const selectedBucket = ref('') // '' means all buckets
const buckets = ref<Bucket[]>([])
const loadingBuckets = ref(true)

let cleanupFn: (() => void) | null = null

// Pagination
const currentPage = ref(1)
const pageSize = ref(20)

const totalPages = computed(() => Math.ceil(results.value.length / pageSize.value))
const paginatedResults = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return results.value.slice(start, start + pageSize.value)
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

async function loadBuckets() {
  try {
    buckets.value = await ListBuckets()
  } catch (e) {
    console.error('Failed to load buckets:', e)
  }
  loadingBuckets.value = false
}

onMounted(async () => {
  await loadBuckets()

  // Listen for background refresh events
  cleanupFn = EventsOn('cache-refreshed', () => {
    loadBuckets()
  })
})

onUnmounted(() => {
  if (cleanupFn) cleanupFn()
})

function goToPage(page: number) {
  if (page < 1 || page > totalPages.value) return
  currentPage.value = page
}

// Reset page when results change
watch(results, () => {
  currentPage.value = 1
})

async function doSearch() {
  const kw = keyword.value.trim()
  if (!kw && !selectedBucket.value) return

  searching.value = true
  searched.value = true
  try {
    if (kw) {
      // Search with keyword
      if (selectedBucket.value) {
        results.value = await SearchPackagesInBucket(kw, selectedBucket.value)
      } else {
        results.value = await SearchPackages(kw)
      }
    } else {
      // List all packages from selected bucket(s)
      results.value = await ListBucketPackages(selectedBucket.value)
    }
  } catch (e) {
    console.error('Search failed:', e)
    results.value = []
  }
  searching.value = false
}

async function listAll() {
  keyword.value = ''
  searching.value = true
  searched.value = true
  try {
    results.value = await ListBucketPackages(selectedBucket.value)
  } catch (e) {
    console.error('List failed:', e)
    results.value = []
  }
  searching.value = false
}

function goToDetail(name: string) {
  router.push(`/package/${name}`)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') doSearch()
}
</script>

<template>
  <div>
    <h2 class="text-2xl font-bold text-gray-800 mb-6">探索软件</h2>

    <!-- Search Bar -->
    <div class="glass-card p-4 mb-6">
      <div class="flex gap-3">
        <div class="relative flex-1">
          <svg class="absolute left-3.5 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
          <input
            v-model="keyword"
            @keydown="onKeydown"
            type="text"
            placeholder="搜索软件包名称..."
            class="input-field pl-11"
          />
        </div>
        <!-- Bucket Selector -->
        <select
          v-model="selectedBucket"
          class="input-field w-40"
          :disabled="loadingBuckets"
        >
          <option value="">全部 Bucket</option>
          <option v-for="b in buckets" :key="b.name" :value="b.name">{{ b.name }}</option>
        </select>
        <button @click="doSearch" :disabled="searching" class="btn-primary min-w-[80px]">
          <span v-if="searching" class="flex items-center gap-2">
            <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full spinner"></div>
            搜索
          </span>
          <span v-else>搜索</span>
        </button>
        <button @click="listAll" :disabled="searching" class="btn-secondary min-w-[80px]">
          全部列出
        </button>
      </div>
    </div>

    <!-- Results -->
    <div v-if="searching" class="space-y-3">
      <div v-for="i in 5" :key="i" class="glass-card p-4 animate-pulse">
        <div class="flex items-center justify-between">
          <div class="space-y-2">
            <div class="h-4 bg-gray-200/50 rounded w-32"></div>
            <div class="h-3 bg-gray-200/50 rounded w-48"></div>
          </div>
          <div class="h-6 bg-gray-200/50 rounded w-16"></div>
        </div>
      </div>
    </div>

    <div v-else-if="searched && results.length === 0" class="glass-card p-12 text-center">
      <svg class="w-16 h-16 mx-auto mb-4 text-gray-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <p class="text-gray-500">未找到匹配的软件包</p>
      <p class="text-sm text-gray-400 mt-1">试试其他关键词</p>
    </div>

    <div v-else-if="results.length > 0" class="space-y-2">
      <div class="flex items-center justify-between mb-3">
        <p class="text-sm text-gray-500">找到 {{ results.length }} 个结果</p>
        <p class="text-xs text-gray-400">第 {{ currentPage }} / {{ totalPages }} 页</p>
      </div>

      <div
        v-for="pkg in paginatedResults"
        :key="pkg.name"
        class="glass-card p-4 hover:shadow-glass transition-all duration-200 cursor-pointer group"
        @click="goToDetail(pkg.name)"
      >
        <div class="flex items-center justify-between">
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 mb-1">
              <h3 class="text-sm font-semibold text-gray-800 group-hover:text-primary-600 transition-colors">
                {{ pkg.name }}
              </h3>
              <span class="text-xs text-gray-400 font-mono">{{ pkg.version }}</span>
              <span v-if="pkg.source" class="badge badge-not-installed text-[10px]">{{ pkg.source }}</span>
            </div>
            <p class="text-xs text-gray-500 truncate">{{ pkg.description || '暂无描述' }}</p>
          </div>
          <div class="flex items-center gap-2 ml-4">
            <span v-if="pkg.installed" class="badge badge-installed">已安装</span>
            <svg class="w-4 h-4 text-gray-400 group-hover:text-primary-500 transition-colors" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
            </svg>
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
      <div class="w-20 h-20 bg-primary-50 rounded-3xl flex items-center justify-center mx-auto mb-5">
        <svg class="w-10 h-10 text-primary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
        </svg>
      </div>
      <h3 class="text-lg font-semibold text-gray-700 mb-2">搜索软件包</h3>
      <p class="text-sm text-gray-400 max-w-sm mx-auto">
        输入软件名称搜索，或选择 Bucket 后点击「全部列出」浏览所有可用包
      </p>
    </div>
  </div>
</template>
