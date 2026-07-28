<script setup lang="ts">
import { WindowMinimise, WindowToggleMaximise, Quit } from '../../../wailsjs/runtime/runtime'

function minimize() {
  WindowMinimise()
}

function toggleMaximize() {
  WindowToggleMaximise()
}

function close() {
  Quit()
}
</script>

<template>
  <div
    class="titlebar"
    @dblclick="toggleMaximize"
  >
    <!-- Window Controls -->
    <div data-wails-no-drag class="flex items-center gap-1">
      <button
        @click="minimize"
        class="w-8 h-8 flex items-center justify-center rounded-lg hover:bg-gray-200/50 transition-colors"
      >
        <svg class="w-4 h-4 text-gray-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" />
        </svg>
      </button>
      <button
        @click="toggleMaximize"
        class="w-8 h-8 flex items-center justify-center rounded-lg hover:bg-gray-200/50 transition-colors"
      >
        <svg class="w-4 h-4 text-gray-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4" />
        </svg>
      </button>
      <button
        @click="close"
        class="w-8 h-8 flex items-center justify-center rounded-lg hover:bg-red-500 hover:text-white transition-colors group"
      >
        <svg class="w-4 h-4 text-gray-500 group-hover:text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.titlebar {
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 0 16px;
  background-color: rgba(255, 255, 255, 0.95);
  border-bottom: 1px solid rgba(0, 0, 0, 0.06);
  user-select: none;
  -webkit-user-select: none;
  --wails-draggable: drag;
  cursor: grab;
}
.titlebar:active {
  cursor: grabbing;
}
[data-wails-no-drag] {
  --wails-draggable: initial;
  cursor: default;
}
</style>
