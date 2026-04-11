<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Events } from '@wailsio/runtime'
import { GetConnectionStatus, StartTunnel, StopTunnel, LoadConfig, GetAppInfo, CheckHealth } from '../../bindings/github.com/AlainChen/vibe-pairing/gui/app'
import TrafficChart from '../components/TrafficChart.vue'

const { t } = useI18n()

// --- State ---
const connected = defineModel<boolean>('connected', { default: false })
const connecting = ref(false)
const ip = ref('--')
const isp = ref('--')
const country = ref('--')
const city = ref('--')
const region = ref('')
const asn = ref('')
const timezone = ref('')
const loc = ref('')
const rtt = ref(0)
const uptime = ref('')
const tunnelPid = ref(-1)
const mode = ref('proxy')
const listenPort = ref(7891)
const appVersion = ref('')
const serverAddr = ref('')

// Connectivity test
const probeResults = ref<{ name: string; status: string; ms: number }[]>([])
const probing = ref(false)

// Health
const nodeHealth = ref<{ status: string; rtt: number }>({ status: '--', rtt: 0 })

let unlistenerStatus: (() => void) | null = null
let unlistenerLog: (() => void) | null = null
let statusPollTimer: ReturnType<typeof setInterval> | null = null

// Activity log
const activities = ref([
  { time: new Date().toLocaleTimeString('en-GB'), text: 'Ready' },
])

function addLog(text: string) {
  activities.value.unshift({ time: new Date().toLocaleTimeString('en-GB'), text })
  if (activities.value.length > 30) activities.value = activities.value.slice(0, 30)
}

// --- Connection ---
function updateDashboard(status: any) {
  connected.value = status.connected
  ip.value = status.ip || '--'
  isp.value = status.isp || '--'
  country.value = status.country || '--'
  city.value = status.city || '--'
  region.value = status.region || ''
  asn.value = status.asn || ''
  timezone.value = status.timezone || ''
  loc.value = status.loc || ''
  rtt.value = Number(status.rtt_ms) || 0
  uptime.value = status.uptime || ''
  tunnelPid.value = status.pid || -1
}

// Country code to flag emoji
function countryFlag(code: string): string {
  if (!code || code === '--' || code.length !== 2) return '🌐'
  const offset = 0x1F1E6 - 65
  return String.fromCodePoint(
    code.toUpperCase().charCodeAt(0) + offset,
    code.toUpperCase().charCodeAt(1) + offset
  )
}

async function syncStatus() {
  try {
    const status = await GetConnectionStatus()
    updateDashboard(status)
  } catch (err) {
    console.error('Status sync failed:', err)
  }
}

async function toggleConnection() {
  if (connecting.value) return

  if (connected.value) {
    connecting.value = true
    addLog('Disconnecting...')
    const err = await StopTunnel()
    connecting.value = false
    if (err) {
      addLog(`⚠ Stop error: ${err}`)
    } else {
      connected.value = false
      ip.value = '--'; isp.value = '--'; country.value = '--'; city.value = '--'
      rtt.value = 0; tunnelPid.value = -1; uptime.value = ''
      addLog('Tunnel stopped')
    }
  } else {
    connecting.value = true
    addLog('Connecting...')
    try {
      const cfg = await LoadConfig()
      serverAddr.value = cfg.server || ''
      mode.value = cfg.mode || 'proxy'
      if (!cfg.server) {
        addLog('⚠ No server configured — go to Config page')
        connecting.value = false
        return
      }
      const err = await StartTunnel(cfg.server, cfg.port || 443, cfg.password || '')
      if (err) {
        addLog(`✗ ${err}`)
        connecting.value = false
      } else {
        connected.value = true
        connecting.value = false
        const modeLabel = mode.value === 'tun' ? 'TUN (system-wide)' : `Proxy (127.0.0.1:${listenPort.value})`
        addLog(`✓ Connected — ${modeLabel}`)
        syncStatus()
      }
    } catch (e: any) {
      addLog(`✗ ${e.message || e}`)
      connecting.value = false
    }
  }
}

// --- Quick Probe ---
async function runQuickProbe() {
  probing.value = true
  probeResults.value = []
  // Use CheckHealth (TLS handshake) to test service reachability
  const targets = [
    { name: 'Claude API', host: 'api.anthropic.com', port: 443, sni: 'api.anthropic.com' },
    { name: 'GitHub', host: 'api.github.com', port: 443, sni: 'api.github.com' },
    { name: 'Google', host: 'www.google.com', port: 443, sni: 'www.google.com' },
  ]
  for (const tgt of targets) {
    try {
      const r = await CheckHealth(tgt.host, tgt.port, tgt.sni)
      probeResults.value.push({
        name: tgt.name,
        status: r.error ? 'fail' : 'ok',
        ms: Number(r.rtt_ms) || 0,
      })
    } catch {
      probeResults.value.push({ name: tgt.name, status: 'fail', ms: 0 })
    }
  }
  probing.value = false
}

// Mode display
const modeLabel = computed(() => {
  if (mode.value === 'tun') return 'TUN'
  return 'Proxy'
})

const proxyEndpoint = computed(() => {
  if (mode.value === 'tun') return 'System-wide capture'
  return `socks5://127.0.0.1:${listenPort.value}`
})

// Status text
const statusText = computed(() => {
  if (connecting.value) return 'Connecting...'
  if (connected.value) return 'Connected'
  return 'Disconnected'
})

const statusClass = computed(() => {
  if (connecting.value) return 'connecting'
  if (connected.value) return 'connected'
  return 'disconnected'
})

// --- Lifecycle ---
onMounted(async () => {
  // Load config for display
  try {
    const cfg = await LoadConfig()
    mode.value = cfg.mode || 'proxy'
    serverAddr.value = cfg.server || ''
    listenPort.value = 7891
  } catch {}

  try {
    const info = await GetAppInfo()
    appVersion.value = info?.version ? `v${info.version}` : ''
  } catch {}

  syncStatus()

  // Poll status every 10s when connected
  statusPollTimer = setInterval(() => {
    if (connected.value) syncStatus()
  }, 10000)

  unlistenerStatus = Events.On('tunnel_status_update', (event: any) => {
    updateDashboard(event.data[0])
  })

  unlistenerLog = Events.On('tunnel_log', (event: any) => {
    const rawLine = event.data[0] as string
    // eslint-disable-next-line no-control-regex
    let clean = rawLine.replace(/\x1b\[[0-9;]*[a-zA-Z]/g, '').replace(/[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]/g, '').replace(/\ufffd/g, '')
    const lines = clean.split('\n')
    for (const line of lines) {
      const trimmed = line.trim()
      if (!trimmed || trimmed.replace(/[^a-zA-Z0-9]/g, '').length < 2) continue
      addLog(trimmed)
    }
  })
})

onUnmounted(() => {
  if (unlistenerStatus) unlistenerStatus()
  if (unlistenerLog) unlistenerLog()
  if (statusPollTimer) clearInterval(statusPollTimer)
})
</script>

<template>
  <div class="dash fade-enter">
    <!-- Row 1: Connection + Node Info -->
    <div class="dash-row">
      <!-- Connection Control -->
      <div :class="['dash-card', 'conn-card', statusClass]">
        <div class="conn-header">
          <div :class="['conn-dot', statusClass]"></div>
          <span class="conn-status">{{ statusText }}</span>
          <span v-if="uptime" class="conn-uptime">{{ uptime }}</span>
        </div>
        <div class="conn-body">
          <div v-if="connected" class="conn-ip">
            <span class="conn-ip-value">{{ ip }}</span>
            <span class="conn-ip-isp">{{ isp }} · {{ country }}</span>
          </div>
          <div v-else class="conn-hint">
            {{ serverAddr ? `Server: ${serverAddr}` : 'No server configured' }}
          </div>
        </div>
        <button
          :class="['conn-btn', connected ? 'stop' : 'start']"
          :disabled="connecting"
          @click="toggleConnection"
        >
          <span v-if="connecting" class="spinner"></span>
          {{ connecting ? '' : (connected ? 'Disconnect' : 'Connect') }}
        </button>
      </div>

      <!-- Mode + Endpoint Info -->
      <div class="dash-card info-card">
        <div class="info-section">
          <div class="info-label">Network Mode</div>
          <div class="info-row">
            <span :class="['mode-badge', mode]">{{ modeLabel }}</span>
            <span class="info-detail">{{ proxyEndpoint }}</span>
          </div>
        </div>
        <div class="info-divider"></div>
        <div class="info-section">
          <div class="info-label">Node Health</div>
          <div class="info-row">
            <span :class="['health-dot', connected ? 'ok' : 'off']"></span>
            <span class="info-detail">
              RTT: {{ connected ? rtt + 'ms' : '--' }}
              <span v-if="tunnelPid > 0" class="info-pid">PID {{ tunnelPid }}</span>
            </span>
          </div>
        </div>
        <div class="info-divider"></div>
        <div class="info-section">
          <div class="info-label">System</div>
          <div class="info-row">
            <span class="info-detail">Vibe-Pairing {{ appVersion }} · sing-box</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Row 2: Traffic -->
    <TrafficChart />

    <!-- Row 3: Quick Probe + IP Info -->
    <div class="dash-row">
      <!-- Quick Probe -->
      <div class="dash-card probe-card">
        <div class="card-header">
          <span class="card-title">Connectivity</span>
          <button class="probe-btn" :disabled="probing" @click="runQuickProbe">
            {{ probing ? '...' : 'Test' }}
          </button>
        </div>
        <div class="probe-list">
          <div v-if="probeResults.length === 0" class="probe-empty">
            Click "Test" to check service reachability
          </div>
          <div v-for="r in probeResults" :key="r.name" class="probe-item">
            <span :class="['probe-dot', r.status === 'ok' ? 'ok' : 'fail']"></span>
            <span class="probe-name">{{ r.name }}</span>
            <span :class="['probe-ms', r.status === 'ok' ? 'ok' : 'fail']">
              {{ r.status === 'ok' ? r.ms + 'ms' : 'timeout' }}
            </span>
          </div>
        </div>
      </div>

      <!-- IP Info (like Clash Verge) -->
      <div class="dash-card ip-card">
        <div class="card-header">
          <span class="card-title">📍 IP Info</span>
          <button class="probe-btn" @click="syncStatus" :disabled="!connected">
            ↻
          </button>
        </div>
        <div v-if="connected && ip !== '--'" class="ip-info">
          <div class="ip-flag-row">
            <span class="ip-flag">{{ countryFlag(country) }}</span>
            <span class="ip-country-name">{{ country }}</span>
          </div>
          <div class="ip-grid">
            <span class="ip-key">IP:</span>
            <span class="ip-val mono">{{ ip }}</span>
            <span class="ip-key">ISP:</span>
            <span class="ip-val">{{ isp }}</span>
            <span class="ip-key">Location:</span>
            <span class="ip-val">{{ city }}{{ region ? ', ' + region : '' }}</span>
            <template v-if="asn">
              <span class="ip-key">ASN:</span>
              <span class="ip-val mono">{{ asn }}</span>
            </template>
            <template v-if="timezone">
              <span class="ip-key">Timezone:</span>
              <span class="ip-val">{{ timezone }}</span>
            </template>
            <template v-if="loc">
              <span class="ip-key">Coords:</span>
              <span class="ip-val mono">{{ loc }}</span>
            </template>
          </div>
        </div>
        <div v-else class="ip-empty">
          Connect to view IP information
        </div>
      </div>
    </div>

    <!-- Row 4: Activity Log -->
    <div class="dash-card log-card" style="margin-top: 0;">
      <div class="card-header">
        <span class="card-title">Activity</span>
        <span class="log-count">{{ activities.length }}</span>
      </div>
      <div class="log-list">
        <div class="log-item" v-for="(item, i) in activities.slice(0, 6)" :key="i">
          <span class="log-time">{{ item.time }}</span>
          <span class="log-text">{{ item.text }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dash {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.dash-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.dash-card {
  background: var(--bg-glass);
  backdrop-filter: blur(12px);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  padding: 18px;
  transition: border-color var(--transition-normal);
}

.dash-card:hover {
  border-color: var(--border-active);
}

/* == Connection Card == */
.conn-card {
  position: relative;
  overflow: hidden;
}

.conn-card::before {
  content: '';
  position: absolute;
  top: 0; left: 0; right: 0;
  height: 3px;
  background: var(--text-muted);
  transition: background var(--transition-slow);
}
.conn-card.connected::before { background: var(--success); box-shadow: 0 0 12px var(--success-glow); }
.conn-card.connecting::before { background: var(--warning); animation: pulse 1s ease-in-out infinite; }
.conn-card.disconnected::before { background: var(--text-muted); }

.conn-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
}

.conn-dot {
  width: 10px; height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}
.conn-dot.connected { background: var(--success); box-shadow: 0 0 6px var(--success); }
.conn-dot.connecting { background: var(--warning); animation: pulse 1s ease-in-out infinite; }
.conn-dot.disconnected { background: var(--text-muted); }

.conn-status {
  font-weight: 600;
  font-size: 14px;
}

.conn-uptime {
  margin-left: auto;
  font-size: 11px;
  color: var(--text-muted);
  font-family: 'JetBrains Mono', monospace;
}

.conn-body {
  margin-bottom: 16px;
  min-height: 36px;
}

.conn-ip-value {
  font-size: 18px;
  font-weight: 700;
  font-family: 'JetBrains Mono', monospace;
  color: var(--text-primary);
  letter-spacing: 0.02em;
}

.conn-ip-isp {
  display: block;
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 2px;
}

.conn-hint {
  font-size: 12px;
  color: var(--text-muted);
  padding: 8px 0;
}

.conn-btn {
  width: 100%;
  padding: 10px 0;
  border: none;
  border-radius: var(--radius-sm);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all var(--transition-fast);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
.conn-btn.start {
  background: linear-gradient(135deg, var(--accent), #0891b2);
  color: white;
}
.conn-btn.start:hover:not(:disabled) { box-shadow: 0 4px 16px var(--accent-glow); transform: translateY(-1px); }
.conn-btn.stop {
  background: rgba(239, 68, 68, 0.1);
  color: var(--danger);
  border: 1px solid rgba(239, 68, 68, 0.2);
}
.conn-btn.stop:hover:not(:disabled) { background: rgba(239, 68, 68, 0.2); }
.conn-btn:disabled { opacity: 0.6; cursor: not-allowed; }

.spinner {
  width: 16px; height: 16px;
  border: 2px solid rgba(255,255,255,0.2);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

/* == Info Card == */
.info-card {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.info-section {
  padding: 6px 0;
}

.info-label {
  font-size: 10px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--text-muted);
  margin-bottom: 4px;
}

.info-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-detail {
  font-size: 12px;
  color: var(--text-secondary);
}

.info-pid {
  margin-left: 8px;
  font-size: 10px;
  color: var(--text-muted);
  font-family: 'JetBrains Mono', monospace;
}

.info-divider {
  height: 1px;
  background: var(--border);
  margin: 4px 0;
}

.mode-badge {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 4px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.mode-badge.proxy { background: rgba(6, 182, 212, 0.15); color: var(--accent); }
.mode-badge.tun { background: rgba(139, 92, 246, 0.15); color: #a78bfa; }

.health-dot {
  width: 8px; height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}
.health-dot.ok { background: var(--success); }
.health-dot.off { background: var(--text-muted); }

/* == Probe Card == */
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.card-title {
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-secondary);
}

.probe-btn {
  padding: 4px 12px;
  font-size: 11px;
  font-weight: 500;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-secondary);
  border-radius: 4px;
  cursor: pointer;
  transition: all var(--transition-fast);
}
.probe-btn:hover:not(:disabled) { background: var(--bg-elevated); color: var(--text-primary); }
.probe-btn:disabled { opacity: 0.5; cursor: not-allowed; }

.probe-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.probe-empty {
  font-size: 11px;
  color: var(--text-muted);
  padding: 12px 0;
  text-align: center;
}

.probe-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
  border-bottom: 1px solid var(--border);
}
.probe-item:last-child { border-bottom: none; }

.probe-dot {
  width: 6px; height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}
.probe-dot.ok { background: var(--success); }
.probe-dot.fail { background: var(--danger); }

.probe-name {
  font-size: 12px;
  font-weight: 500;
  flex: 1;
}

.probe-ms {
  font-size: 11px;
  font-family: 'JetBrains Mono', monospace;
}
.probe-ms.ok { color: var(--success); }
.probe-ms.fail { color: var(--danger); }

/* == Log Card == */
.log-count {
  font-size: 10px;
  color: var(--text-muted);
  background: var(--bg-elevated);
  padding: 2px 6px;
  border-radius: 8px;
}

.log-list {
  display: flex;
  flex-direction: column;
}

.log-item {
  display: flex;
  gap: 10px;
  padding: 5px 0;
  border-bottom: 1px solid var(--border);
  font-size: 11px;
}
.log-item:last-child { border-bottom: none; }

.log-time {
  color: var(--text-muted);
  font-family: 'JetBrains Mono', monospace;
  flex-shrink: 0;
  font-size: 10px;
}

.log-text {
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* == IP Info Card == */
.ip-card {
  min-height: 120px;
}

.ip-info {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.ip-flag-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ip-flag {
  font-size: 24px;
  line-height: 1;
}

.ip-country-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.ip-grid {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 3px 10px;
  font-size: 11px;
}

.ip-key {
  color: var(--text-muted);
  font-weight: 500;
}

.ip-val {
  color: var(--text-secondary);
}

.ip-val.mono {
  font-family: 'JetBrains Mono', monospace;
  letter-spacing: 0.02em;
}

.ip-empty {
  font-size: 11px;
  color: var(--text-muted);
  padding: 16px 0;
  text-align: center;
}

/* == Animations == */
@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
