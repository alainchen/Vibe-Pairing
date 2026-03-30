<script setup lang="ts">
import { ref, computed } from 'vue'

interface LogEntry {
  time: string
  category: string
  message: string
}

const filter = ref('all')
const searchQuery = ref('')

const logs = ref<LogEntry[]>([
  { time: '00:00:00', category: 'SYSTEM', message: 'Vibe-Pairing GUI initialized' },
  { time: '00:00:01', category: 'RUNTIME', message: 'sing-box binary: ready (v1.11)' },
  { time: '00:00:02', category: 'CONFIG', message: 'Loaded default profile' },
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
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">Logs</h1>
      <div style="display: flex; gap: 10px; align-items: center;">
        <input v-model="searchQuery" class="input-field" placeholder="Filter..." style="width: 160px; height: 32px; font-size: 12px;" />
        <select v-model="filter" class="input-field" style="width: 100px; height: 32px; font-size: 12px;">
          <option v-for="cat in categories" :key="cat" :value="cat">{{ cat === 'all' ? 'All' : cat }}</option>
        </select>
        <button class="btn-secondary" style="height: 32px; padding: 0 12px; font-size: 12px;" @click="clearLogs">Clear</button>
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
        No logs to display
      </div>
    </div>
  </div>
</template>
