<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Events } from '@wailsio/runtime'

const { t } = useI18n()

interface LogEntry {
  time: string
  category: string
  message: string
}

const filter = ref('all')
const searchQuery = ref('')
const autoScroll = ref(true)

const logs = ref<LogEntry[]>([
  { time: new Date().toLocaleTimeString('en-GB'), category: 'SYSTEM', message: 'Vibe-Pairing GUI initialized' },
])

const categories = ['all', 'TUNNEL', 'AUDIT', 'RUNTIME', 'HEALTH', 'CONFIG', 'SYSTEM']

const categoryColors: Record<string, string> = {
  TUNNEL: 'var(--accent)',
  AUDIT: 'var(--success)',
  RUNTIME: '#8b5cf6',
  HEALTH: 'var(--warning)',
  CONFIG: 'var(--text-secondary)',
  SYSTEM: 'var(--text-muted)',
}

const filteredLogs = computed(() => {
  let result = logs.value
  if (filter.value !== 'all') {
    result = result.filter(l => l.category === filter.value)
  }
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(l => l.message.toLowerCase().includes(q))
  }
  return result
})

function clearLogs() {
  logs.value = []
}

function categorize(line: string): string {
  const lower = line.toLowerCase()
  if (lower.includes('tunnel') || lower.includes('sing-box') || lower.includes('tun')) return 'TUNNEL'
  if (lower.includes('audit') || lower.includes('check')) return 'AUDIT'
  if (lower.includes('health') || lower.includes('rtt')) return 'HEALTH'
  if (lower.includes('config') || lower.includes('loaded')) return 'CONFIG'
  return 'RUNTIME'
}

let unlistener: (() => void) | null = null

onMounted(() => {
  // Subscribe to real-time tunnel logs from Go backend
  unlistener = Events.On("tunnel_log", (event: any) => {
    const logLine = event.data[0] as string
    const lines = logLine.trim().split('\n')
    for (const line of lines) {
      if (line) {
        logs.value.push({
          time: new Date().toLocaleTimeString('en-GB'),
          category: categorize(line),
          message: line,
        })
      }
    }
    // Cap at 500 entries
    if (logs.value.length > 500) {
      logs.value = logs.value.slice(-500)
    }
  })
})

onUnmounted(() => {
  if (unlistener) unlistener()
})
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">{{ t('logs.title', 'Logs') }}</h1>
      <div style="display: flex; gap: 10px; align-items: center;">
        <input v-model="searchQuery" class="input-field" :placeholder="t('logs.filter', 'Filter...')" style="width: 160px; height: 32px; font-size: 12px;" />
        <select v-model="filter" class="input-field" style="width: 100px; height: 32px; font-size: 12px;">
          <option v-for="cat in categories" :key="cat" :value="cat">{{ cat === 'all' ? t('logs.all', 'All') : cat }}</option>
        </select>
        <button class="btn-secondary" style="height: 32px; padding: 0 12px; font-size: 12px;" @click="clearLogs">{{ t('logs.clear', 'Clear') }}</button>
      </div>
    </div>

    <div class="card" style="font-family: 'JetBrains Mono', 'Consolas', monospace; font-size: 12px; padding: 12px 16px; max-height: calc(100vh - 200px); overflow-y: auto;">
      <div
        v-for="(log, i) in filteredLogs"
        :key="i"
        style="display: flex; gap: 12px; padding: 6px 0; border-bottom: 1px solid var(--border);"
      >
        <span style="color: var(--text-muted); flex-shrink: 0;">{{ log.time }}</span>
        <span
          style="flex-shrink: 0; min-width: 64px; font-weight: 500;"
          :style="{ color: categoryColors[log.category] || 'var(--text-muted)' }"
        >
          [{{ log.category }}]
        </span>
        <span style="color: var(--text-secondary);">{{ log.message }}</span>
      </div>
      <div v-if="filteredLogs.length === 0" style="text-align: center; color: var(--text-muted); padding: 24px;">
        {{ t('logs.no_logs', 'No logs to display') }}
      </div>
    </div>
  </div>
</template>
