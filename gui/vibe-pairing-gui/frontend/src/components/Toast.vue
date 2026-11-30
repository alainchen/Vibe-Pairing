<script setup lang="ts">
import { useToast } from '../store/toast'

const { toasts, dismiss } = useToast()

const icons: Record<string, string> = {
  success: '✓',
  error: '✕',
  warn: '!',
  info: 'i',
}
</script>

<template>
  <div class="toast-stack" aria-live="polite">
    <TransitionGroup name="toast">
      <div
        v-for="item in toasts"
        :key="item.id"
        :class="['toast-item', item.type]"
        @click="dismiss(item.id)"
      >
        <span class="toast-icon">{{ icons[item.type] }}</span>
        <span class="toast-msg">{{ item.message }}</span>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.toast-stack {
  position: fixed;
  right: 20px;
  bottom: 44px;
  z-index: 999;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: none;
}

.toast-item {
  pointer-events: auto;
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 240px;
  max-width: 420px;
  padding: 10px 14px;
  border-radius: var(--radius-md);
  background: var(--bg-surface);
  border: 1px solid var(--border-strong);
  box-shadow: var(--shadow-md);
  color: var(--text-primary);
  font-size: 12.5px;
  cursor: pointer;
}

.toast-item.success { border-left: 3px solid var(--success); }
.toast-item.error { border-left: 3px solid var(--danger); }
.toast-item.warn { border-left: 3px solid var(--warning); }
.toast-item.info { border-left: 3px solid var(--accent); }

.toast-icon {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 700;
  flex-shrink: 0;
}

.toast-item.success .toast-icon { background: var(--success-glow); color: var(--success); }
.toast-item.error .toast-icon { background: var(--danger-glow); color: var(--danger); }
.toast-item.warn .toast-icon { background: var(--warning-glow); color: var(--warning); }
.toast-item.info .toast-icon { background: var(--accent-glow); color: var(--accent); }

.toast-msg {
  line-height: 1.4;
  word-break: break-word;
}

.toast-enter-active,
.toast-leave-active {
  transition: all 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
</style>
