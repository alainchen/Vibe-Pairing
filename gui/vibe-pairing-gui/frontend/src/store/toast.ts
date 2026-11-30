import { ref } from 'vue'

export interface ToastItem {
  id: number
  type: 'success' | 'error' | 'warn' | 'info'
  message: string
}

const toasts = ref<ToastItem[]>([])
let nextId = 1

export function useToast() {
  function push(type: ToastItem['type'], message: string, durationMs = 3200) {
    const id = nextId++
    toasts.value.push({ id, type, message })
    if (toasts.value.length > 4) {
      toasts.value = toasts.value.slice(-4)
    }
    setTimeout(() => {
      dismiss(id)
    }, durationMs)
  }

  function dismiss(id: number) {
    toasts.value = toasts.value.filter(t => t.id !== id)
  }

  return {
    toasts,
    dismiss,
    success: (msg: string) => push('success', msg),
    error: (msg: string) => push('error', msg, 4500),
    warn: (msg: string) => push('warn', msg, 4000),
    info: (msg: string) => push('info', msg),
  }
}
