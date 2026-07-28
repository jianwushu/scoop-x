<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { GetHistory } from '../../wailsjs/go/main/App'

interface HistoryEntry {
  id: string
  action: string
  target: string
  version?: string
  timestamp: string
  success: boolean
}

interface HistoryPage {
  entries: HistoryEntry[]
  total: number
  page: number
  pageSize: number
  totalPages: number
}

const history = ref<HistoryPage>({
  entries: [],
  total: 0,
  page: 1,
  pageSize: 20,
  totalPages: 1,
})
const loading = ref(true)
const currentPage = ref(1)

async function loadHistory(page: number = 1) {
  loading.value = true
  try {
    history.value = await GetHistory(page, 20)
    currentPage.value = page
  } catch (e) {
    console.error('Failed to load history:', e)
  }
  loading.value = false
}

onMounted(() => loadHistory())

function getActionLabel(action: string): string {
  const map: Record<string, string> = {
    install: '安装',
    uninstall: '卸载',
    update: '更新',
    bucket_add: '添加 Bucket',
    bucket_remove: '移除 Bucket',
  }
  return map[action] || action
}

function getActionIcon(action: string): string {
  const map: Record<string, string> = {
    install: 'text-green-600 bg-green-100',
    uninstall: 'text-red-500 bg-red-100',
    update: 'text-blue-600 bg-blue-100',
    bucket_add: 'text-purple-600 bg-purple-100',
    bucket_remove: 'text-orange-500 bg-orange-100',
  }
  return map[action] || 'text-gray-600 bg-gray-100'
}

function formatTime(ts: string): string {
  try {
    const date = new Date(ts)
    return date.toLocaleString('zh-CN', {
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return ts
  }
}
</script>

<template>
  <div>
    <h2 class="text-2xl font-bold text-gray-800 mb-6">操作历史</h2>

    <!-- Loading -->
    <div v-if="loading" class="space-y-2">
      <div v-for="i in 10" :key="i" class="glass-card p-4 animate-pulse">
        <div class="flex items-center gap-3">
          <div class="w-8 h-8 bg-gray-200/50 rounded-lg"></div>
          <div class="space-y-1 flex-1">
            <div class="h-4 bg-gray-200/50 rounded w-48"></div>
            <div class="h-3 bg-gray-200/50 rounded w-24"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- History List -->
    <div v-else-if="history.entries.length > 0">
      <p class="text-sm text-gray-500 mb-3">共 {{ history.total }} 条记录</p>
      <div class="space-y-2">
        <div
          v-for="entry in history.entries"
          :key="entry.id"
          class="glass-card p-4 hover:shadow-glass transition-all duration-200"
        >
          <div class="flex items-center gap-3">
            <div :class="['w-8 h-8 rounded-lg flex items-center justify-center text-xs font-semibold', getActionIcon(entry.action)]">
              {{ getActionLabel(entry.action).charAt(0) }}
            </div>
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-2">
                <span class="text-sm font-medium text-gray-700">{{ getActionLabel(entry.action) }}</span>
                <span class="text-sm text-gray-800 font-mono">{{ entry.target }}</span>
                <span v-if="entry.version" class="text-xs text-gray-400">v{{ entry.version }}</span>
              </div>
              <div class="flex items-center gap-2 mt-0.5">
                <span :class="['text-xs', entry.success ? 'text-green-500' : 'text-red-500']">
                  {{ entry.success ? '成功' : '失败' }}
                </span>
                <span class="text-xs text-gray-400">{{ formatTime(entry.timestamp) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="history.totalPages > 1" class="flex justify-center gap-2 mt-6">
        <button
          v-for="page in history.totalPages"
          :key="page"
          @click="loadHistory(page)"
          :class="[
            'w-8 h-8 rounded-lg text-sm font-medium transition-all',
            page === currentPage
              ? 'bg-primary-500 text-white shadow-sm'
              : 'bg-white/50 text-gray-600 hover:bg-white/70'
          ]"
        >
          {{ page }}
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="glass-card p-16 text-center">
      <svg class="w-16 h-16 mx-auto mb-4 text-gray-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <p class="text-gray-500">暂无操作记录</p>
      <p class="text-sm text-gray-400 mt-1">安装、卸载或更新软件后会自动记录</p>
    </div>
  </div>
</template>
