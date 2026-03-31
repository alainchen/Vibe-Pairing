<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'

export interface Toast {
  id: number
  type: 'success' | 'error' | 'warning' | 'info'
  title: string
  message: string
}

const toasts = ref<Toast[]>([])
let nextId = 0
let unlistener: (() => void) | null = null

function addToast(type: Toast['type'], title: string, message: string, duration = 4000) {
  const id = nextId++
  toasts.value.push({ id, type, title, message })
  if (duration > 0) {
    setTimeout(() => removeToast(id), duration)
  }
}

function removeToast(id: number) {
  toasts.value = toasts.value.filter(t => t.id !== id)
}

// Expose for parent components
defineExpose({ addToast })

const typeStyles: Record<string, { bg: string; icon: string }> = {
  success: { bg: 'rgba(16, 185, 129, 0.15)', icon: '✅' },
  error: { bg: 'rgba(239, 68, 68, 0.15)', icon: '❌' },
  warning: { bg: 'rgba(245, 158, 11, 0.15)', icon: '⚠️' },
  info: { bg: 'rgba(59, 130, 246, 0.15)', icon: 'ℹ️' },
}

onMounted(() => {
  // Listen for toast events from Go backend
  unlistener = Events.On("toast", (event: any) => {
    const data = event.data[0]
    addToast(data.type || 'info', data.title || '', data.message || '')
  })
})

onUnmounted(() => {
  if (unlistener) unlistener()
})
</script>

<template>
  <div class="toast-container">
    <TransitionGroup name="toast">
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="toast-item"
        :style="{ background: typeStyles[toast.type].bg }"
        @click="removeToast(toast.id)"
      >
        <span class="toast-icon">{{ typeStyles[toast.type].icon }}</span>
        <div class="toast-content">
          <div class="toast-title" v-if="toast.title">{{ toast.title }}</div>
          <div class="toast-message">{{ toast.message }}</div>
        </div>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-container {
  position: fixed;
  top: 16px;
  right: 16px;
  z-index: 9999;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-width: 360px;
}

.toast-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 16px;
  border-radius: 10px;
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.08);
  cursor: pointer;
  transition: all 0.2s ease;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
}

.toast-item:hover {
  transform: translateX(-4px);
  border-color: rgba(255, 255, 255, 0.15);
}

.toast-icon {
  font-size: 16px;
  flex-shrink: 0;
  margin-top: 1px;
}

.toast-content {
  flex: 1;
  min-width: 0;
}

.toast-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 2px;
}

.toast-message {
  font-size: 12px;
  color: var(--text-secondary);
  line-height: 1.4;
}

/* Animations */
.toast-enter-active {
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}
.toast-leave-active {
  transition: all 0.2s ease-in;
}
.toast-enter-from {
  opacity: 0;
  transform: translateX(100px);
}
.toast-leave-to {
  opacity: 0;
  transform: translateX(60px) scale(0.95);
}
</style>
