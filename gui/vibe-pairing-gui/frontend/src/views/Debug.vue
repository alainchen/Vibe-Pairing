<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PingHost,
  ResolveDNS,
  TestEndpoint,
} from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'
import type { DiagnosticResult } from '../../bindings/github.com/alainchen/vibe-pairing/gui/models'
import { useAppState } from '../store/appState'

const { t } = useI18n()
const state = useAppState()

// Quick tools
const customHost = ref('api.anthropic.com:443')
const customDns = ref('claude.ai')
const customUrl = ref('https://claude.ai/cdn-cgi/trace')
const useProxyForHttp = ref(true)

const pingResult = ref<DiagnosticResult | null>(null)
const dnsResult = ref<DiagnosticResult | null>(null)
const httpResult = ref<DiagnosticResult | null>(null)

const httpPresets = [
  { label: 'Claude Trace', url: 'https://claude.ai/cdn-cgi/trace' },
  { label: 'Grok Trace', url: 'https://grok.com/cdn-cgi/trace' },
  { label: 'Cursor', url: 'https://cursor.com/' },
  { label: 'Antigravity', url: 'https://antigravity.google/' },
  { label: 'Gemini', url: 'https://gemini.google.com/' },
  { label: 'ipinfo.io', url: 'https://ipinfo.io/json' },
]

// Log filtering
const logSearch = ref('')
const logCategory = ref('ALL')
const categories = ['ALL', 'CONTROLLER', 'MATRIX', 'AUDIT', 'TUNNEL', 'CONFIG', 'SYSTEM']

const filteredLogs = computed(() => {
  let list = state.activities.value
  if (logCategory.value !== 'ALL') {
    list = list.filter(l => l.category === logCategory.value)
  }
  const q = logSearch.value.trim().toLowerCase()
  if (q) {
    list = list.filter(l => l.message.toLowerCase().includes(q) || l.category.toLowerCase().includes(q))
  }
  return list
})

async function runPing() {
  if (!customHost.value.trim()) return
  const parts = customHost.value.trim().split(':')
  const host = parts[0]
  const port = parseInt(parts[1], 10) || 443
  pingResult.value = await PingHost(host, port)
}

async function runDns() {
  if (!customDns.value.trim()) return
  dnsResult.value = await ResolveDNS(customDns.value.trim())
}

async function runHttp(target?: string) {
  const u = (target || customUrl.value).trim()
  if (!u) return
  customUrl.value = u
  httpResult.value = await TestEndpoint(u, useProxyForHttp.value)
}
</script>

<template>
  <div class="fade-enter debug-page">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('debug.title') }}</h1>
        <p class="page-subtitle">{{ t('debug.subtitle') }}</p>
      </div>
    </div>

    <!-- Quick Tools Grid -->
    <div class="grid-2">
      <!-- TCP Ping + DNS -->
      <div class="card">
        <div class="card-title" style="margin-bottom: 10px;">{{ t('debug.tcp_ping') }} & {{ t('debug.dns_lookup') }}</div>

        <div class="tool-block">
          <div class="tool-row">
            <input v-model="customHost" class="input-field mono" @keyup.enter="runPing" />
            <button class="btn-secondary" @click="runPing">Ping</button>
          </div>
          <div v-if="pingResult" :class="['tool-out mono', pingResult.status]">
            {{ pingResult.status.toUpperCase() }} · {{ pingResult.detail }} ({{ pingResult.duration_ms }}ms)
          </div>
        </div>

        <div class="tool-block" style="margin-top: 12px;">
          <div class="tool-row">
            <input v-model="customDns" class="input-field mono" @keyup.enter="runDns" />
            <button class="btn-secondary" @click="runDns">{{ t('debug.resolve') }}</button>
          </div>
          <div v-if="dnsResult" :class="['tool-out mono', dnsResult.status]">
            {{ dnsResult.status.toUpperCase() }} · {{ dnsResult.detail }} ({{ dnsResult.duration_ms }}ms)
          </div>
        </div>
      </div>

      <!-- HTTP Endpoint Probe (Direct or Via Active Proxy) -->
      <div class="card">
        <div class="card-header">
          <span class="card-title">{{ t('debug.endpoint') }}</span>
          <label class="proxy-toggle">
            <input v-model="useProxyForHttp" type="checkbox" style="accent-color: var(--accent);" />
            <span>{{ t('debug.via_proxy') }} ({{ state.companion.value?.proxy_addr || '127.0.0.1:7891' }})</span>
          </label>
        </div>

        <div class="tool-row">
          <input v-model="customUrl" class="input-field mono" @keyup.enter="runHttp()" />
          <button class="btn-primary" @click="runHttp()">{{ t('debug.test') }}</button>
        </div>

        <div class="preset-row">
          <button
            v-for="p in httpPresets"
            :key="p.url"
            class="btn-ghost"
            @click="runHttp(p.url)"
          >
            {{ p.label }}
          </button>
        </div>

        <div v-if="httpResult" :class="['tool-out mono', httpResult.status]" style="margin-top: 10px;">
          {{ httpResult.status.toUpperCase() }} · {{ httpResult.detail }} ({{ httpResult.duration_ms }}ms)
        </div>
      </div>
    </div>

    <!-- Unified Live Event & Log Stream -->
    <div class="card">
      <div class="card-header">
        <span class="card-title">{{ t('logs.title') }} ({{ filteredLogs.length }})</span>
        <div class="log-controls">
          <input
            v-model="logSearch"
            class="input-field log-search"
            :placeholder="t('logs.filter')"
          />
          <select v-model="logCategory" class="input-field log-select">
            <option v-for="cat in categories" :key="cat" :value="cat">
              {{ cat === 'ALL' ? t('logs.all') : cat }}
            </option>
          </select>
          <button class="btn-ghost" @click="state.clearLogs()">{{ t('logs.clear') }}</button>
        </div>
      </div>

      <div class="log-stream mono">
        <div v-for="(ev, idx) in filteredLogs" :key="idx" class="log-line">
          <span class="log-time">{{ ev.time }}</span>
          <span :class="['badge', ev.level === 'error' ? 'fail' : ev.level === 'warn' ? 'warn' : ev.level === 'ok' ? 'ok' : 'muted']">
            {{ ev.category }}
          </span>
          <span class="log-msg">{{ ev.message }}</span>
        </div>
        <div v-if="filteredLogs.length === 0" class="log-empty">
          {{ t('logs.no_logs') }}
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.debug-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.tool-row {
  display: flex;
  gap: 8px;
}

.tool-out {
  margin-top: 8px;
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 11.5px;
  word-break: break-all;
}

.tool-out.ok { color: var(--success); }
.tool-out.fail { color: var(--danger); }
.tool-out.warn { color: var(--warning); }

.proxy-toggle {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11.5px;
  color: var(--text-secondary);
  cursor: pointer;
}

.preset-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}

.log-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.log-search {
  width: 170px;
  padding: 5px 10px;
}

.log-select {
  width: 120px;
  padding: 5px 8px;
}

.log-stream {
  max-height: 310px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 11.5px;
}

.log-line {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 5px 8px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
}

.log-time {
  color: var(--text-muted);
  flex-shrink: 0;
}

.log-msg {
  color: var(--text-secondary);
  word-break: break-word;
}

.log-empty {
  text-align: center;
  color: var(--text-muted);
  padding: 24px 0;
}
</style>
