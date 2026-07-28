<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { GetInstalledPackages, ListBuckets, GetUpdatablePackages } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'

interface InstalledPackage {
  name: string
  version: string
  source: string
}

interface Bucket {
  name: string
  source: string
}

const installedCount = ref(0)
const bucketCount = ref(0)
const updatableCount = ref(0)
const loading = ref(true)
const usingCache = ref(false)

let cleanupFn: (() => void) | null = null

async function loadData() {
  const [installed, buckets, updatable] = await Promise.all([
    GetInstalledPackages().catch(() => [] as InstalledPackage[]),
    ListBuckets().catch(() => [] as Bucket[]),
    GetUpdatablePackages().catch(() => [] as InstalledPackage[]),
  ])
  installedCount.value = installed?.length || 0
  bucketCount.value = buckets?.length || 0
  updatableCount.value = updatable?.length || 0
  loading.value = false
  usingCache.value = false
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
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h2 class="text-2xl font-bold text-gray-800">首页</h2>
      <span v-if="usingCache" class="text-xs text-amber-500 bg-amber-50 px-2 py-1 rounded-full">
        使用缓存数据
      </span>
    </div>

    <div v-if="loading" class="space-y-6">
      <div class="grid grid-cols-3 gap-4">
        <div v-for="i in 3" :key="i" class="glass-card p-5 h-28 animate-pulse">
          <div class="h-4 bg-gray-200/50 rounded w-16 mb-3"></div>
          <div class="h-8 bg-gray-200/50 rounded w-12"></div>
        </div>
      </div>
    </div>

    <div v-else class="space-y-6">
      <!-- Stats Cards -->
      <div class="grid grid-cols-3 gap-4">
        <div class="glass-card p-5 hover:shadow-glass transition-shadow duration-300">
          <div class="flex items-center justify-between mb-3">
            <span class="text-sm text-gray-500">已安装</span>
            <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-blue-400 to-blue-600 flex items-center justify-center">
              <svg class="w-4 h-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
              </svg>
            </div>
          </div>
          <p class="text-3xl font-bold text-gray-800">{{ installedCount }}</p>
        </div>

        <div class="glass-card p-5 hover:shadow-glass transition-shadow duration-300">
          <div class="flex items-center justify-between mb-3">
            <span class="text-sm text-gray-500">Buckets</span>
            <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-purple-400 to-purple-600 flex items-center justify-center">
              <svg class="w-4 h-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
              </svg>
            </div>
          </div>
          <p class="text-3xl font-bold text-gray-800">{{ bucketCount }}</p>
        </div>

        <div class="glass-card p-5 hover:shadow-glass transition-shadow duration-300">
          <div class="flex items-center justify-between mb-3">
            <span class="text-sm text-gray-500">可更新</span>
            <div class="w-8 h-8 rounded-lg bg-gradient-to-br from-amber-400 to-amber-600 flex items-center justify-center">
              <svg class="w-4 h-4 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
            </div>
          </div>
          <p class="text-3xl font-bold text-gray-800">{{ updatableCount }}</p>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="glass-card p-5">
        <h3 class="text-sm font-semibold text-gray-600 mb-4">快捷操作</h3>
        <div class="flex gap-3">
          <router-link to="/explore" class="btn-primary flex items-center gap-2">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
            搜索软件
          </router-link>
          <router-link to="/installed" class="btn-secondary flex items-center gap-2">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4" />
            </svg>
            管理已安装
          </router-link>
          <router-link to="/buckets" class="btn-secondary flex items-center gap-2">
            <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
            </svg>
            Bucket 管理
          </router-link>
        </div>
      </div>

      <!-- About & Version Info -->
      <div class="glass-card p-5">
        <h3 class="text-sm font-semibold text-gray-600 mb-3">关于</h3>
        <div class="space-y-2 text-sm text-gray-500">
          <p class="font-medium text-gray-700">Scoop-X — Scoop 可视化桌面工具</p>
          <p>技术栈: Go + Wails v2 + Vue 3 + Tailwind CSS</p>
          <a href="https://scoop.sh/" target="_blank" class="text-primary-500 hover:text-primary-600 inline-flex items-center gap-1">
            Scoop 官网
            <svg class="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
            </svg>
          </a>
        </div>
      </div>
    </div>
  </div>
</template>
