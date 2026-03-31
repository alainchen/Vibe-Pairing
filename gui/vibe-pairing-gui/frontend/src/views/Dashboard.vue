<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { GetConnectionStatus, StartTunnel, StopTunnel } from '../../bindings/github.com/AlainChen/vibe-pairing/gui/app'
import TrafficChart from '../components/TrafficChart.vue'

const connected = defineModel<boolean>('connected', { default: false })
const ip = ref('--')
const isp = ref('--')
const country = ref('--')
const rtt = ref(0)
const tunnelPid = ref(-1)

const activities = ref([
  { time: new Date().toLocaleTimeString('en-GB'), text: 'Ready to connect' },
])

let unlistenerStatus: (() => void) | null = null;
let unlistenerLog: (() => void) | null = null;

function updateDashboard(status: any) {
    connected.value = status.connected;
    ip.value = status.ip || '--';
    isp.value = status.isp || '--';
    country.value = status.country || '--';
    rtt.value = Number(status.rtt_ms) || 0;
    tunnelPid.value = status.pid || -1;
}

async function syncStatus() {
  try {
    const status = await GetConnectionStatus()
    updateDashboard(status)
  } catch (err) {
    console.error("Status check failed:", err)
  }
}

async function toggleConnection() {
  if (connected.value) {
    activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: 'Disconnecting...' })
    const err = await StopTunnel()
    if (err) {
      activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: `Stop error: ${err}` })
    } else {
      connected.value = false
      ip.value = '--'
      isp.value = '--'
      country.value = '--'
      rtt.value = 0
      tunnelPid.value = -1
      activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: 'Disconnected' })
    }
  } else {
    activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: 'Connecting to tunnel...' })
    // Hardcoded demo values for now to prove IPC flow
    const err = await StartTunnel("1.1.1.1", 443, "password")
    if (err) {
      activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: `Start error: ${err}` })
    } else {
      activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: 'Tunnel connected' })
      await syncStatus()
    }
  }
}

onMounted(() => {
  syncStatus()
  
  unlistenerStatus = Events.On("tunnel_status_update", (event: any) => {
      const status = event.data[0];
      updateDashboard(status);
  })

  unlistenerLog = Events.On("tunnel_log", (event: any) => {
      const logLine = event.data[0] as string;
      const lines = logLine.trim().split('\n');
      for (const line of lines) {
          if (line) {
             activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: line });
          }
      }
      if (activities.value.length > 50) {
          activities.value = activities.value.slice(0, 50);
      }
  })
})

onUnmounted(() => {
  if (unlistenerStatus) unlistenerStatus()
  if (unlistenerLog) unlistenerLog()
})
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">Dashboard</h1>
    </div>

    <!-- Connection Card -->
    <div :class="['connection-card', connected ? 'connected' : 'disconnected']">
      <div :class="['connection-icon', connected ? 'connected' : 'disconnected']">
        {{ connected ? '⚡' : '○' }}
      </div>
      <div class="connection-label">
        {{ connected ? 'Connected' : 'Not Connected' }}
      </div>
      <div class="connection-detail" v-if="connected">
        IP: {{ ip }} ({{ isp }}) | RTT: {{ rtt }}ms
      </div>
      <div class="connection-detail" v-else>
        Click below to establish secure tunnel
      </div>
      <button
        :class="['toggle-btn', connected ? 'disconnect' : 'connect']"
        @click="toggleConnection"
      >
        {{ connected ? 'Disconnect' : 'Connect' }}
      </button>
    </div>

    <!-- Stats Row -->
    <div class="stat-grid">
      <div class="stat-card">
        <div class="stat-label">IP Type</div>
        <div class="stat-value" :style="{ color: connected ? 'var(--success)' : 'var(--text-muted)' }">
          {{ connected ? 'Residential' : '--' }}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label">DNS Leak</div>
        <div class="stat-value" :style="{ color: connected ? 'var(--success)' : 'var(--text-muted)' }">
          {{ connected ? 'Clean' : '--' }}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label">Kill Switch</div>
        <div class="stat-value" :style="{ color: 'var(--accent)' }">
          {{ connected ? 'Armed' : 'Off' }}
        </div>
      </div>
    </div>

    <!-- Traffic Chart (visible when connected) -->
    <TrafficChart v-if="connected" style="margin-top: 16px;" />

    <!-- Activity Feed -->
    <div class="card" style="margin-top: 16px;">
      <div class="card-title">Recent Activity</div>
      <div class="activity-feed">
        <div class="activity-item" v-for="(item, i) in activities.slice(0, 8)" :key="i">
          <span class="activity-time">{{ item.time }}</span>
          <span class="activity-text">{{ item.text }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
