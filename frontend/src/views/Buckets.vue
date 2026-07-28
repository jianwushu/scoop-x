<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ListBuckets, AddBucket, RemoveBucket } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'

interface Bucket {
  name: string
  source: string
}

const buckets = ref<Bucket[]>([])
const loading = ref(true)
const showAddDialog = ref(false)
const newBucketName = ref('')
const newBucketRepo = ref('')
const operating = ref(false)

let cleanupFn: (() => void) | null = null

async function loadBuckets() {
  loading.value = true
  try {
    buckets.value = await ListBuckets() || []
  } catch (e) {
    console.error('Failed to load buckets:', e)
  }
  loading.value = false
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

async function handleAdd() {
  if (!newBucketName.value.trim()) return
  operating.value = true
  try {
    await AddBucket(newBucketName.value.trim(), newBucketRepo.value.trim())
    await loadBuckets()
    showAddDialog.value = false
    newBucketName.value = ''
    newBucketRepo.value = ''
  } catch (e) {
    alert(`添加 Bucket 失败: ${e}`)
  }
  operating.value = false
}

async function handleRemove(name: string) {
  if (!confirm(`确定要移除 Bucket "${name}" 吗？`)) return
  operating.value = true
  try {
    await RemoveBucket(name)
    buckets.value = buckets.value.filter(b => b.name !== name)
  } catch (e) {
    alert(`移除 Bucket 失败: ${e}`)
  }
  operating.value = false
}

const knownBuckets = [
  { name: 'main', desc: 'Scoop 官方主仓库' },
  { name: 'extras', desc: '更多软件包' },
  { name: 'versions', desc: '软件历史版本' },
  { name: 'games', desc: '游戏相关' },
  { name: 'nerd-fonts', desc: '编程字体' },
  { name: 'nonportable', desc: '非便携软件' },
  { name: 'java', desc: 'Java 相关工具' },
]
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h2 class="text-2xl font-bold text-gray-800">Bucket 管理</h2>
      <button @click="showAddDialog = true" class="btn-primary flex items-center gap-2">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        添加 Bucket
      </button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="space-y-2">
      <div v-for="i in 3" :key="i" class="glass-card p-4 animate-pulse">
        <div class="flex items-center justify-between">
          <div class="space-y-2">
            <div class="h-4 bg-gray-200/50 rounded w-24"></div>
            <div class="h-3 bg-gray-200/50 rounded w-40"></div>
          </div>
          <div class="h-8 bg-gray-200/50 rounded w-16"></div>
        </div>
      </div>
    </div>

    <!-- Bucket List -->
    <div v-else-if="buckets.length > 0" class="space-y-2">
      <p class="text-sm text-gray-500 mb-3">已添加 {{ buckets.length }} 个 Bucket</p>
      <div
        v-for="bucket in buckets"
        :key="bucket.name"
        class="glass-card p-4 hover:shadow-glass transition-all duration-200"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 bg-gradient-to-br from-purple-400 to-purple-600 rounded-xl flex items-center justify-center">
              <svg class="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
              </svg>
            </div>
            <div>
              <h3 class="text-sm font-semibold text-gray-800">{{ bucket.name }}</h3>
              <p class="text-xs text-gray-400 font-mono truncate max-w-xs">{{ bucket.source || '官方仓库' }}</p>
            </div>
          </div>
          <button
            v-if="bucket.name !== 'main'"
            @click="handleRemove(bucket.name)"
            :disabled="operating"
            class="btn-ghost text-xs text-red-500 hover:text-red-600 hover:bg-red-50/50"
          >
            移除
          </button>
          <span v-else class="text-xs text-gray-400">核心仓库</span>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="glass-card p-16 text-center">
      <svg class="w-16 h-16 mx-auto mb-4 text-gray-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z" />
      </svg>
      <p class="text-gray-500">暂无已添加的 Bucket</p>
    </div>

    <!-- Known Buckets -->
    <div class="mt-8">
      <h3 class="text-sm font-semibold text-gray-600 mb-3">推荐 Bucket</h3>
      <div class="grid grid-cols-2 gap-2">
        <div
          v-for="kb in knownBuckets"
          :key="kb.name"
          class="glass-card p-3 flex items-center justify-between hover:shadow-glass-sm transition-all"
        >
          <div>
            <p class="text-xs font-medium text-gray-700">{{ kb.name }}</p>
            <p class="text-[10px] text-gray-400">{{ kb.desc }}</p>
          </div>
          <button
            v-if="!buckets.some(b => b.name === kb.name)"
            @click="newBucketName = kb.name; showAddDialog = true"
            class="text-xs text-primary-500 hover:text-primary-600 px-2 py-1 rounded-lg hover:bg-primary-50/50 transition-colors"
          >
            添加
          </button>
          <span v-else class="text-xs text-green-500">✓ 已添加</span>
        </div>
      </div>
    </div>

    <!-- Add Dialog -->
    <div v-if="showAddDialog" class="fixed inset-0 bg-black/30 backdrop-blur-sm flex items-center justify-center z-50">
      <div class="glass-panel p-6 w-96 max-w-[90vw]">
        <h3 class="text-lg font-semibold text-gray-800 mb-4">添加 Bucket</h3>
        <div class="space-y-3">
          <div>
            <label class="text-sm text-gray-600 mb-1 block">Bucket 名称</label>
            <input
              v-model="newBucketName"
              type="text"
              placeholder="例如: extras"
              class="input-field"
            />
          </div>
          <div>
            <label class="text-sm text-gray-600 mb-1 block">Git 仓库地址 (可选)</label>
            <input
              v-model="newBucketRepo"
              type="text"
              placeholder="https://github.com/..."
              class="input-field"
            />
          </div>
        </div>
        <div class="flex justify-end gap-2 mt-6">
          <button @click="showAddDialog = false" class="btn-secondary">取消</button>
          <button @click="handleAdd" :disabled="operating" class="btn-primary">
            {{ operating ? '添加中...' : '添加' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
