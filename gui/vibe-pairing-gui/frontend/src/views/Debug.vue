<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RunDiagnostics, PingHost, ResolveDNS, TestEndpoint } from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'
import { LoadConfig } from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'

const { t } = useI18n()

interface DiagResult {
  name: string
  status: string
  detail: string
  duration_ms: number
}

const results = ref<DiagResult[]>([])
const running = ref(false)
const customHost = ref('')
const customUrl = ref('')
const customDns = ref('')
const pingResult = ref<DiagResult | null>(null)
const urlResult = ref<DiagResult | null>(null)
const dnsResult = ref<DiagResult | null>(null)

// Preset endpoints for quick testing
const presets = [
  { label: 'Anthropic API', url: 'https://api.anthropic.com/' },
  { label: 'OpenAI API', url: 'https://api.openai.com/v1/models' },
  { label: 'Google', url: 'https://www.google.com/' },
  { label: 'ipinfo.io', url: 'https://ipinfo.io/json' },
  { label: 'Cloudflare', url: 'https://1.1.1.1/cdn-cgi/trace' },
]

const presetDomains = [
  'api.anthropic.com',
  'api.openai.com',
  'ipinfo.io',
  'dns.google',
]

async function runFullDiagnostics() {
  running.value = true
  results.value = []
  try {
    const cfg = await LoadConfig()
    const server = cfg.server || ''
    const port = cfg.port || 443
    const sni = cfg.sni || 'www.microsoft.com'
    results.value = await RunDiagnostics(server, port, sni)
  } catch (e: any) {
    results.value = [{
      name: 'Error',
      status: 'fail',
      detail: e.message || String(e),
      duration_ms: 0,
    }]
  }
  running.value = false
}

async function pingCustomHost() {
  if (!customHost.value) return
  const parts = customHost.value.split(':')
  const host = parts[0]
  const port = parseInt(parts[1]) || 443
  pingResult.value = await PingHost(host, port)
}

async function testCustomUrl(url?: string) {
  const target = url || customUrl.value
  if (!target) return
  urlResult.value = await TestEndpoint(target)
}

async function resolveCustomDns(domain?: string) {
  const target = domain || customDns.value
  if (!target) return
  dnsResult.value = await ResolveDNS(target)
}

function statusIcon(status: string): string {
  switch (status) {
    case 'ok': return '✅'
    case 'fail': return '❌'
    case 'warn': return '⚠️'
    default: return '○'
  }
}

function statusColor(status: string): string {
  switch (status) {
    case 'ok': return 'var(--success)'
    case 'fail': return 'var(--error)'
    case 'warn': return 'var(--warning)'
    default: return 'var(--text-muted)'
  }
}
</script>

<template>
  <div class="page-content">
    <div class="page-header">
      <h2 style="margin: 0;">{{ t('debug.title', 'Diagnostics') }}</h2>
      <button class="btn-primary" @click="runFullDiagnostics" :disabled="running">
        {{ running ? t('debug.running', 'Running...') : '▶ ' + t('debug.run_full', 'Run Full Diagnostics') }}
      </button>
    </div>

    <!-- Full Diagnostics Results -->
    <div v-if="results.length > 0" class="card" style="margin-top: 16px;">
      <div class="card-title">{{ t('debug.network_diag', 'Network Diagnostics') }}</div>
      <div class="diag-list">
        <div
          v-for="(r, i) in results"
          :key="i"
          class="diag-item"
          :class="r.status"
        >
          <span class="diag-icon">{{ statusIcon(r.status) }}</span>
          <div class="diag-info">
            <div class="diag-name">{{ r.name }}</div>
            <div class="diag-detail">{{ r.detail }}</div>
          </div>
          <div class="diag-time" v-if="r.duration_ms > 0">
            {{ r.duration_ms }}ms
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Tools -->
    <div class="tools-grid" style="margin-top: 16px;">
      <!-- TCP Ping -->
      <div class="card tool-card">
        <div class="card-title">{{ t('debug.tcp_ping', 'TCP Ping') }}</div>
        <div class="tool-input-row">
          <input
            v-model="customHost"
            :placeholder="t('debug.host_placeholder', 'host:port (e.g. 1.2.3.4:443)')"
            class="tool-input"
            @keyup.enter="pingCustomHost"
          />
          <button class="btn-small" @click="pingCustomHost">Ping</button>
        </div>
        <div v-if="pingResult" class="tool-result" :style="{ color: statusColor(pingResult.status) }">
          {{ statusIcon(pingResult.status) }} {{ pingResult.detail }} ({{ pingResult.duration_ms }}ms)
        </div>
      </div>

      <!-- DNS Lookup -->
      <div class="card tool-card">
        <div class="card-title">{{ t('debug.dns_lookup', 'DNS Lookup') }}</div>
        <div class="tool-input-row">
          <input
            v-model="customDns"
            :placeholder="t('debug.dns_placeholder', 'domain (e.g. api.anthropic.com)')"
            class="tool-input"
            @keyup.enter="resolveCustomDns()"
          />
          <button class="btn-small" @click="resolveCustomDns()">{{ t('debug.resolve', 'Resolve') }}</button>
        </div>
        <div class="preset-tags">
          <span
            v-for="d in presetDomains"
            :key="d"
            class="preset-tag"
            @click="resolveCustomDns(d)"
          >{{ d }}</span>
        </div>
        <div v-if="dnsResult" class="tool-result" :style="{ color: statusColor(dnsResult.status) }">
          {{ statusIcon(dnsResult.status) }} {{ dnsResult.detail }} ({{ dnsResult.duration_ms }}ms)
        </div>
      </div>
    </div>

    <!-- HTTP Endpoint Test -->
    <div class="card" style="margin-top: 16px;">
      <div class="card-title">{{ t('debug.endpoint', 'Endpoint Reachability') }}</div>
      <div class="tool-input-row">
        <input
          v-model="customUrl"
          :placeholder="t('debug.url_placeholder', 'URL (e.g. https://api.anthropic.com/)')"
          class="tool-input"
          @keyup.enter="testCustomUrl()"
        />
        <button class="btn-small" @click="testCustomUrl()">{{ t('debug.test', 'Test') }}</button>
      </div>
      <div class="preset-tags">
        <span
          v-for="p in presets"
          :key="p.url"
          class="preset-tag"
          @click="testCustomUrl(p.url)"
        >{{ p.label }}</span>
      </div>
      <div v-if="urlResult" class="tool-result" :style="{ color: statusColor(urlResult.status) }">
        {{ statusIcon(urlResult.status) }} {{ urlResult.detail }} ({{ urlResult.duration_ms }}ms)
      </div>
    </div>
  </div>
</template>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.diag-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.diag-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.06);
  transition: all 0.15s ease;
}

.diag-item.ok { border-left: 3px solid var(--success); }
.diag-item.fail { border-left: 3px solid var(--error); }
.diag-item.warn { border-left: 3px solid var(--warning); }

.diag-icon {
  font-size: 16px;
  flex-shrink: 0;
}

.diag-info {
  flex: 1;
  min-width: 0;
}

.diag-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.diag-detail {
  font-size: 11px;
  color: var(--text-secondary);
  margin-top: 2px;
  font-family: 'JetBrains Mono', monospace;
  word-break: break-all;
}

.diag-time {
  font-size: 11px;
  color: var(--text-muted);
  font-family: 'JetBrains Mono', monospace;
  flex-shrink: 0;
}

.tools-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.tool-card { min-height: 120px; }

.tool-input-row {
  display: flex;
  gap: 8px;
  margin-top: 8px;
}

.tool-input {
  flex: 1;
  padding: 6px 10px;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.04);
  color: var(--text-primary);
  font-size: 12px;
  font-family: 'JetBrains Mono', monospace;
  outline: none;
  transition: border-color 0.2s;
}

.tool-input:focus {
  border-color: var(--accent);
}

.tool-input::placeholder {
  color: var(--text-muted);
}

.btn-small {
  padding: 6px 14px;
  border-radius: 6px;
  border: none;
  background: var(--accent);
  color: white;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: opacity 0.2s;
  white-space: nowrap;
}

.btn-small:hover { opacity: 0.85; }

.preset-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 8px;
}

.preset-tag {
  padding: 3px 10px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.08);
  color: var(--text-secondary);
  font-size: 11px;
  cursor: pointer;
  transition: all 0.15s;
}

.preset-tag:hover {
  background: rgba(255, 255, 255, 0.12);
  color: var(--accent);
  border-color: var(--accent);
}

.tool-result {
  margin-top: 10px;
  font-size: 12px;
  font-family: 'JetBrains Mono', monospace;
  padding: 8px 10px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.03);
  word-break: break-all;
}

@media (max-width: 700px) {
  .tools-grid {
    grid-template-columns: 1fr;
  }
}
</style>
