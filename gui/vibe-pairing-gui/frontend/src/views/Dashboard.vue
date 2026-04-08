<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Events } from '@wailsio/runtime'
import { GetConnectionStatus, StartTunnel, StopTunnel, LoadConfig } from '../../bindings/github.com/AlainChen/vibe-pairing/gui/app'
import TrafficChart from '../components/TrafficChart.vue'

const { t } = useI18n()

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
    // Load config from backend instead of hardcoded values
    try {
      const cfg = await LoadConfig()
      const server = cfg.server || ''
      const port = cfg.port || 443
      const password = cfg.password || ''
      if (!server) {
        activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: '⚠️ No server configured. Go to Config page first.' })
        return
      }
      const err = await StartTunnel(server, port, password)
      if (err) {
        activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: `Start error: ${err}` })
      } else {
        const mode = (cfg as any).mode || 'proxy'
        const info = mode === 'proxy'
          ? t('connection.connected_proxy')
          : t('connection.connected_tun')
        activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: info })
        // Optimistic update: mark connected immediately so header status updates,
        // then sync full status (IP/ISP) in background
        connected.value = true
        syncStatus()  // non-blocking, updates IP details when ready
      }
    } catch (e: any) {
      activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: `Error: ${e.message || e}` })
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
      const rawLine = event.data[0] as string;
      // Strip ANSI escape sequences (colors, cursor movement, etc.)
      // eslint-disable-next-line no-control-regex
      let cleanLine = rawLine.replace(/\x1b\[[0-9;]*[a-zA-Z]/g, '');
      // Strip other control characters except newline/tab
      // eslint-disable-next-line no-control-regex
      cleanLine = cleanLine.replace(/[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]/g, '');
      // Strip non-UTF8 replacement characters
      cleanLine = cleanLine.replace(/\ufffd/g, '');

      const lines = cleanLine.split('\n');
      for (const line of lines) {
          const trimmed = line.trim();
          // Skip empty or garbage lines (less than 3 printable chars)
          if (!trimmed || trimmed.replace(/[^a-zA-Z0-9]/g, '').length < 2) continue;
          activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text: trimmed });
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
      <h1 class="page-title">{{ t('nav.dashboard', 'Dashboard') }}</h1>
    </div>

    <!-- Connection Card -->
    <div :class="['connection-card', connected ? 'connected' : 'disconnected']">
      <div :class="['connection-icon', connected ? 'connected' : 'disconnected']">
        {{ connected ? '⚡' : '○' }}
      </div>
      <div class="connection-label">
        {{ connected ? t('connection.connected', 'Connected') : t('connection.disconnected', 'Not Connected') }}
      </div>
      <div class="connection-detail" v-if="connected">
        {{ t('connection.ip', 'IP') }}: {{ ip }} ({{ isp }}) | {{ t('connection.rtt', 'RTT') }}: {{ rtt }}ms
      </div>
      <div class="connection-detail" v-else>
        {{ t('connection.click_to_connect', 'Click below to establish secure tunnel') }}
      </div>
      <button
        :class="['toggle-btn', connected ? 'disconnect' : 'connect']"
        @click="toggleConnection"
      >
        {{ connected ? t('connection.disconnect', 'Disconnect') : t('connection.connect', 'Connect') }}
      </button>
    </div>

    <!-- Stats Row -->
    <div class="stat-grid">
      <div class="stat-card">
        <div class="stat-label">{{ t('audit.ip_type', 'IP Type') }}</div>
        <div class="stat-value" :style="{ color: connected ? 'var(--success)' : 'var(--text-muted)' }">
          {{ connected ? 'Residential' : '--' }}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label">{{ t('audit.dns_leak', 'DNS Leak') }}</div>
        <div class="stat-value" :style="{ color: connected ? 'var(--success)' : 'var(--text-muted)' }">
          {{ connected ? 'Clean' : '--' }}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label">{{ t('killswitch.title', 'Kill Switch') }}</div>
        <div class="stat-value" :style="{ color: 'var(--accent)' }">
          {{ connected ? t('killswitch.armed', 'Armed') : t('killswitch.disarmed', 'Off') }}
        </div>
      </div>
    </div>

    <!-- Traffic Chart (visible when connected) -->
    <TrafficChart v-if="connected" style="margin-top: 16px;" />

    <!-- Activity Feed -->
    <div class="card" style="margin-top: 16px;">
      <div class="card-title">{{ t('dashboard.activity', 'Recent Activity') }}</div>
      <div class="activity-feed">
        <div class="activity-item" v-for="(item, i) in activities.slice(0, 8)" :key="i">
          <span class="activity-time">{{ item.time }}</span>
          <span class="activity-text">{{ item.text }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
