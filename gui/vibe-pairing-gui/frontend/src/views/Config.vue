<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  SaveConfig, LoadConfig, ImportVideLink, ExportVideLink,
  CheckHealth, GenerateConfig, OpenFirewall, CheckNetworkEnvironment
} from '../../bindings/github.com/AlainChen/vibe-pairing/gui/app'

const { t } = useI18n()

const server = ref('')
const port = ref(443)
const password = ref('')
const sni = ref('www.microsoft.com')
const tunnelMode = ref('proxy') // 'proxy' | 'tun'
const proxyProcesses = ref('') // newline-separated process names
const videLink = ref('')
const showPassword = ref(false)
const testing = ref(false)
const testResult = ref<string | null>(null)
const saveStatus = ref<string | null>(null)

// Config generation
const configFormat = ref('singbox-proxy') // singbox-proxy | singbox-tun
const mergePath = ref('')
const generateStatus = ref<string | null>(null)
const generating = ref(false)

// Network environment
const netCheck = ref<any>(null)
const checkingNet = ref(false)

// Firewall
const firewallStatus = ref<string | null>(null)

async function loadSavedConfig() {
  try {
    const cfg = await LoadConfig()
    if (cfg.server) server.value = cfg.server
    if (cfg.port) port.value = cfg.port
    if (cfg.password) password.value = cfg.password
    if (cfg.sni) sni.value = cfg.sni
    if (cfg.mode) tunnelMode.value = cfg.mode
  } catch (err) {
    console.error('Load config failed:', err)
  }
}

async function saveConfig() {
  saveStatus.value = null
  const err = await SaveConfig({ server: server.value, port: port.value, password: password.value, sni: sni.value, mode: tunnelMode.value })
  if (err) {
    saveStatus.value = '❌ ' + err
  } else {
    saveStatus.value = `✅ Saved (${tunnelMode.value} mode)`
    setTimeout(() => { saveStatus.value = null }, 3000)
  }
}

function friendlyError(msg: string): string {
  if (msg.includes('context deadline exceeded') || msg.includes('timeout')) {
    return t('config.timeout_error', 'Connection timed out. Server may be offline or blocked by firewall.')
  }
  if (msg.includes('connection refused')) {
    return t('config.refused_error', 'Connection refused. Check server address and port.')
  }
  return msg
}

async function testConnection() {
  if (!server.value) {
    testResult.value = '⚠️ ' + t('config.fill_server', 'Please fill in server address')
    return
  }
  testing.value = true
  testResult.value = null
  try {
    const result = await CheckHealth(server.value, port.value, sni.value)
    if (result.status === 'online') {
      testResult.value = `✅ Online (RTT: ${result.rtt_ms}ms)`
    } else if (result.status === 'degraded') {
      testResult.value = `⚠️ Degraded (RTT: ${result.rtt_ms}ms)`
    } else {
      testResult.value = `❌ Offline: ${friendlyError(result.error)}`
    }
  } catch (err: any) {
    testResult.value = `❌ ${friendlyError(err.message || String(err))}`
  } finally {
    testing.value = false
  }
}

async function generateCfg() {
  generating.value = true
  generateStatus.value = null
  // Map UI format to sing-box format for API call
  const fmt = configFormat.value.startsWith('singbox') ? 'singbox' : configFormat.value
  try {
    const [path, err] = await GenerateConfig(
      { server: server.value, port: port.value, password: password.value, sni: sni.value, mode: tunnelMode.value },
      fmt,
      mergePath.value
    )
    if (err) {
      generateStatus.value = '❌ ' + err
    } else {
      generateStatus.value = `✅ Generated (${tunnelMode.value}): ${path}`
      setTimeout(() => { generateStatus.value = null }, 5000)
    }
  } catch (e) {
    generateStatus.value = `❌ ${e}`
  }
  generating.value = false
}

async function checkNetwork() {
  checkingNet.value = true
  netCheck.value = null
  try {
    netCheck.value = await CheckNetworkEnvironment(port.value)
  } catch (e) {
    netCheck.value = { detail: `Error: ${e}` }
  }
  checkingNet.value = false
}

async function openFw() {
  firewallStatus.value = null
  const err = await OpenFirewall(port.value)
  if (err) {
    firewallStatus.value = '❌ ' + err
  } else {
    firewallStatus.value = `✅ Firewall opened for port ${port.value} (UDP + TCP)`
    setTimeout(() => { firewallStatus.value = null }, 5000)
  }
}

async function importVL() {
  if (!videLink.value) return
  try {
    const [node, err] = await ImportVideLink(videLink.value)
    if (err) {
      alert('Import failed: ' + err)
      return
    }
    server.value = node.server
    port.value = node.port
    password.value = node.password
    if (node.sni) sni.value = node.sni
    videLink.value = ''
    alert('✅ VideLink imported!')
  } catch (err) {
    alert('Import error: ' + err)
  }
}

async function exportVL() {
  try {
    const [link, err] = await ExportVideLink({ server: server.value, port: port.value, password: password.value, sni: sni.value, mode: tunnelMode.value })
    if (err) {
      alert('Export failed: ' + err)
      return
    }
    videLink.value = link
    navigator.clipboard?.writeText(link)
    alert('✅ VideLink copied to clipboard!')
  } catch (err) {
    alert('Export error: ' + err)
  }
}

onMounted(() => {
  loadSavedConfig()
})
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">{{ t('config.title', 'Configuration') }}</h1>
    </div>

    <!-- Server Config -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">{{ t('config.server_connection', 'Server Connection') }}</div>

      <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px; margin-bottom: 12px;">
        <div>
          <label class="input-label">{{ t('config.server', 'Server') }}</label>
          <input v-model="server" class="input-field" placeholder="e.g. 1.2.3.4" />
        </div>
        <div>
          <label class="input-label">{{ t('config.port', 'Port') }}</label>
          <input v-model.number="port" class="input-field" type="number" />
        </div>
      </div>

      <div style="margin-bottom: 12px;">
        <label class="input-label">{{ t('config.password', 'Password') }}</label>
        <div style="position: relative;">
          <input
            v-model="password"
            class="input-field"
            :type="showPassword ? 'text' : 'password'"
            :placeholder="t('config.enter_password', 'Enter password')"
          />
          <button
            style="position: absolute; right: 8px; top: 50%; transform: translateY(-50%); background: none; border: none; color: var(--text-muted); cursor: pointer; font-size: 14px;"
            @click="showPassword = !showPassword"
          >
            {{ showPassword ? '◉' : '◎' }}
          </button>
        </div>
      </div>

      <div style="margin-bottom: 16px;">
        <label class="input-label">{{ t('config.sni', 'SNI') }}</label>
        <input v-model="sni" class="input-field" />
      </div>

      <!-- Tunnel Mode -->
      <div style="margin-bottom: 16px;">
        <label class="input-label">{{ t('config.tunnel_mode', 'Tunnel Mode') }}</label>
        <div style="display: flex; gap: 8px;">
          <button
            :class="tunnelMode === 'proxy' ? 'btn-primary' : 'btn-secondary'"
            style="flex: 1; font-size: 13px;"
            @click="tunnelMode = 'proxy'"
          >
            🌐 Proxy (SOCKS5 · No Admin)
          </button>
          <button
            :class="tunnelMode === 'tun' ? 'btn-primary' : 'btn-secondary'"
            style="flex: 1; font-size: 13px;"
            @click="tunnelMode = 'tun'"
          >
            🔒 TUN (System-wide · Admin Required)
          </button>
        </div>
        <div style="font-size: 11px; color: var(--text-muted); margin-top: 6px;">
          <span v-if="tunnelMode === 'proxy'">⚡ Proxy mode: safe for corporate networks, set <code>HTTPS_PROXY=socks5://127.0.0.1:7891</code></span>
          <span v-else>⚠️ TUN mode: routes all traffic, requires administrator privileges</span>
        </div>
      </div>

      <div style="display: flex; gap: 10px;">
        <button class="btn-primary" @click="saveConfig">{{ t('config.save', 'Save') }}</button>
        <button class="btn-secondary" @click="testConnection" :disabled="testing">
          {{ testing ? t('config.testing', 'Testing...') : t('config.test', 'Test Connection') }}
        </button>
      </div>

      <div v-if="saveStatus" style="margin-top: 12px; font-size: 12px; color: var(--success);">
        {{ saveStatus }}
      </div>
      <div v-if="testResult" style="margin-top: 12px; font-size: 12px; color: var(--success);">
        {{ testResult }}
      </div>
    </div>

    <!-- Process Routing (TUN mode only) -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">{{ t('config.process_routing', 'Process Routing') }} <span style="font-size: 11px; color: var(--text-muted); font-weight: normal;">(TUN mode only)</span></div>
      <div style="margin-bottom: 8px; font-size: 12px; color: var(--text-muted);">
        {{ t('config.process_routing_desc', 'List process names to route through tunnel (one per line). e.g. node.exe, claude.exe') }}
      </div>
      <textarea
        v-model="proxyProcesses"
        class="input-field"
        style="height: 80px; resize: vertical; font-family: monospace; font-size: 12px;"
        :placeholder="'node.exe\nclaude.exe\nCode.exe'"
        :disabled="tunnelMode !== 'tun'"
      />
      <div v-if="tunnelMode !== 'tun'" style="font-size: 11px; color: var(--text-muted); margin-top: 4px;">
        ⚠️ {{ t('config.process_routing_tun_only', 'Switch to TUN mode to enable per-process routing') }}
      </div>
    </div>

    <!-- Config Generation -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">{{ t('config.generate', 'Generate Config') }}</div>

      <div style="display: flex; gap: 10px; align-items: center; margin-bottom: 12px;">
        <label class="input-label" style="margin: 0; white-space: nowrap;">{{ t('config.format', 'Format') }}:</label>
        <select v-model="configFormat" class="input-field" style="flex: 1;">
          <option value="singbox">sing-box ({{ tunnelMode === 'tun' ? 'TUN mode' : 'Proxy mode' }})</option>
          <option value="clash">Clash (standalone)</option>
          <option value="merge">Clash Merge ({{ t('config.merge_desc', 'Merge into existing Clash Verge') }})</option>
        </select>
      </div>

      <div v-if="configFormat === 'merge'" style="margin-bottom: 12px;">
        <label class="input-label">{{ t('config.clash_path', 'Clash Config Path (auto-detect if empty)') }}</label>
        <input v-model="mergePath" class="input-field" :placeholder="t('config.auto_detect', 'Auto-detect from common locations...')" />
        <div style="font-size: 11px; color: var(--text-muted); margin-top: 4px;">
          {{ t('config.merge_note', 'Will merge L2 proxy into your existing Clash Verge config. No TUN conflict.') }}
        </div>
      </div>

      <button class="btn-primary" @click="generateCfg" :disabled="generating || !server">
        {{ generating ? t('config.generating', 'Generating...') : '⚡ ' + t('config.generate_btn', 'Generate') }}
      </button>

      <div v-if="generateStatus" style="margin-top: 12px; font-size: 12px; font-family: 'JetBrains Mono', monospace;">
        {{ generateStatus }}
      </div>
    </div>

    <!-- Network Environment (Server Mode) -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">{{ t('config.network_env', 'Network Environment') }}</div>
      <div style="display: flex; gap: 10px; margin-bottom: 12px;">
        <button class="btn-secondary" @click="checkNetwork" :disabled="checkingNet">
          {{ checkingNet ? t('config.checking', 'Checking...') : '🔍 ' + t('config.check_nat', 'Check NAT / UDP') }}
        </button>
        <button class="btn-secondary" @click="openFw">
          🛡️ {{ t('config.open_firewall', 'Open Firewall') }} ({{ t('config.port', 'Port') }} {{ port }})
        </button>
      </div>
      <div v-if="firewallStatus" style="margin-bottom: 8px; font-size: 12px;">
        {{ firewallStatus }}
      </div>
      <div v-if="netCheck" class="net-check-result">
        <div class="net-row">
          <span class="net-label">{{ t('config.public_ip', 'Public IP') }}</span>
          <span class="net-value">{{ netCheck.public_ip || '--' }}</span>
        </div>
        <div class="net-row">
          <span class="net-label">{{ t('config.local_ip', 'Local IP') }}</span>
          <span class="net-value">{{ netCheck.local_ip || '--' }}</span>
        </div>
        <div class="net-row">
          <span class="net-label">{{ t('config.nat_type', 'NAT Type') }}</span>
          <span class="net-value" :style="{ color: netCheck.behind_nat ? 'var(--warning)' : 'var(--success)' }">
            {{ netCheck.nat_type }} {{ netCheck.behind_nat ? t('config.needs_forwarding', '(needs port forwarding)') : t('config.direct', '(direct)') }}
          </span>
        </div>
        <div class="net-row">
          <span class="net-label">{{ t('config.udp_port', 'UDP Port') }} {{ port }}</span>
          <span class="net-value" :style="{ color: netCheck.udp_reachable ? 'var(--success)' : 'var(--error)' }">
            {{ netCheck.udp_reachable ? '✅ Bindable' : '❌ Blocked/In Use' }}
          </span>
        </div>
        <div v-if="netCheck.detail" style="margin-top: 8px; font-size: 11px; color: var(--text-muted); font-family: 'JetBrains Mono', monospace;">
          {{ netCheck.detail }}
        </div>
      </div>
    </div>

    <!-- VideLink Import/Export -->
    <div class="card">
      <div class="card-title">VideLink</div>
      <div style="display: flex; gap: 10px; margin-bottom: 10px;">
        <input v-model="videLink" class="input-field" placeholder="vide://..." style="flex: 1;" />
        <button class="btn-secondary" @click="importVL">{{ t('config.import', 'Import') }}</button>
      </div>
      <button class="btn-secondary" @click="exportVL" style="font-size: 12px;">
        {{ t('config.export_vl', 'Export Current Config as VideLink') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.net-check-result {
  padding: 12px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.06);
}

.net-row {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
}

.net-row:last-child {
  border-bottom: none;
}

.net-label {
  font-size: 12px;
  color: var(--text-secondary);
}

.net-value {
  font-size: 12px;
  font-family: 'JetBrains Mono', monospace;
  color: var(--text-primary);
}
</style>
