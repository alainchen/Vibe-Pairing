<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { Events } from '@wailsio/runtime'

interface TrafficPoint {
  time: string
  up: number   // bytes/sec
  down: number // bytes/sec
}

const history = ref<TrafficPoint[]>([])
const maxPoints = 60 // 60 seconds of history

const currentUp = computed(() => history.value.length > 0 ? history.value[history.value.length - 1].up : 0)
const currentDown = computed(() => history.value.length > 0 ? history.value[history.value.length - 1].down : 0)
const totalUp = ref(0)
const totalDown = ref(0)

function formatBytes(bytes: number): string {
  if (bytes < 1024) return bytes + ' B/s'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB/s'
  return (bytes / 1024 / 1024).toFixed(2) + ' MB/s'
}

function formatTotal(bytes: number): string {
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  if (bytes < 1024 * 1024 * 1024) return (bytes / 1024 / 1024).toFixed(1) + ' MB'
  return (bytes / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

// SVG path for sparkline chart
const chartPath = computed(() => {
  if (history.value.length < 2) return ''
  const points = history.value
  const maxVal = Math.max(...points.map(p => Math.max(p.up, p.down)), 1)
  const w = 100
  const h = 40
  const stepX = w / (maxPoints - 1)

  // Down traffic path
  const downPoints = points.map((p, i) => {
    const x = (i / (maxPoints - 1)) * w
    const y = h - (p.down / maxVal) * h
    return `${x},${y}`
  })

  return `M ${downPoints.join(' L ')}`
})

const chartPathUp = computed(() => {
  if (history.value.length < 2) return ''
  const points = history.value
  const maxVal = Math.max(...points.map(p => Math.max(p.up, p.down)), 1)
  const w = 100
  const h = 40

  const upPoints = points.map((p, i) => {
    const x = (i / (maxPoints - 1)) * w
    const y = h - (p.up / maxVal) * h
    return `${x},${y}`
  })

  return `M ${upPoints.join(' L ')}`
})

let unlistener: (() => void) | null = null

onMounted(() => {
  unlistener = Events.On("traffic_stats", (event: any) => {
    const data = event.data[0]
    history.value.push({
      time: new Date().toLocaleTimeString('en-GB'),
      up: data.up || 0,
      down: data.down || 0,
    })
    totalUp.value += data.up || 0
    totalDown.value += data.down || 0
    if (history.value.length > maxPoints) {
      history.value = history.value.slice(-maxPoints)
    }
  })
})

onUnmounted(() => {
  if (unlistener) unlistener()
})
</script>

<template>
  <div class="traffic-card card">
    <div class="card-title">Traffic</div>

    <!-- Sparkline Chart -->
    <div class="chart-container">
      <svg viewBox="0 0 100 40" preserveAspectRatio="none" class="chart-svg">
        <path v-if="chartPath" :d="chartPath" class="chart-line-down" />
        <path v-if="chartPathUp" :d="chartPathUp" class="chart-line-up" />
      </svg>
      <div v-if="history.length === 0" class="chart-empty">
        No traffic data
      </div>
    </div>

    <!-- Stats -->
    <div class="traffic-stats">
      <div class="stat-item">
        <span class="stat-label">↑ Upload</span>
        <span class="stat-value up">{{ formatBytes(currentUp) }}</span>
      </div>
      <div class="stat-item">
        <span class="stat-label">↓ Download</span>
        <span class="stat-value down">{{ formatBytes(currentDown) }}</span>
      </div>
      <div class="stat-item">
        <span class="stat-label">Total ↑</span>
        <span class="stat-value">{{ formatTotal(totalUp) }}</span>
      </div>
      <div class="stat-item">
        <span class="stat-label">Total ↓</span>
        <span class="stat-value">{{ formatTotal(totalDown) }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chart-container {
  position: relative;
  height: 60px;
  margin: 12px 0;
  background: rgba(255, 255, 255, 0.02);
  border-radius: 8px;
  overflow: hidden;
}

.chart-svg {
  width: 100%;
  height: 100%;
}

.chart-line-down {
  fill: none;
  stroke: var(--accent);
  stroke-width: 0.6;
  opacity: 0.8;
}

.chart-line-up {
  fill: none;
  stroke: var(--success);
  stroke-width: 0.6;
  opacity: 0.6;
}

.chart-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 11px;
  color: var(--text-muted);
}

.traffic-stats {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.stat-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 0;
}

.stat-label {
  font-size: 11px;
  color: var(--text-muted);
}

.stat-value {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-secondary);
  font-family: 'JetBrains Mono', monospace;
}

.stat-value.up { color: var(--success); }
.stat-value.down { color: var(--accent); }
</style>
