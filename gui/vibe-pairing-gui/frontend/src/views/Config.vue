<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CheckHealth,
  ExportStandaloneClash,
  ExportVideLink,
  GetClashIntegrationStatus,
  GetDefaultProxyDomains,
  ImportVideLink,
  InjectClashConfig,
  LoadConfig,
  RemoveClashConfig,
  SaveConfig,
} from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'
import type { ClashIntegrationInfo } from '../../bindings/github.com/alainchen/vibe-pairing/gui/models'
import { useAppState } from '../store/appState'
import { useToast } from '../store/toast'

const { t } = useI18n()
const state = useAppState()
const toast = useToast()

// Node config state
const server = ref('')
const port = ref(443)
const password = ref('')
const sni = ref('www.microsoft.com')
const mode = ref<'proxy' | 'tun'>('proxy')
const listenPort = ref(7891)
const dialerProxy = ref('')
const bindInterface = ref('')
const proxyDomainsText = ref('')
const showPassword = ref(false)

// VideLink
const videLink = ref('')

// Local controller profile integration
const clashInfo = ref<ClashIntegrationInfo | null>(null)
const busy = ref(false)
const healthBadge = ref('')

async function refreshIntegration() {
  try {
    clashInfo.value = await GetClashIntegrationStatus()
  } catch {}
}

async function loadSaved() {
  try {
    const cfg = await LoadConfig()
    server.value = cfg.server || ''
    port.value = cfg.port || 443
    password.value = cfg.password || ''
    sni.value = cfg.sni || 'www.microsoft.com'
    mode.value = cfg.mode === 'tun' ? 'tun' : 'proxy'
    listenPort.value = cfg.listen_port || 7891
    dialerProxy.value = cfg.dialer_proxy || ''
    bindInterface.value = cfg.bind_interface || ''
    if (cfg.proxy_domains && cfg.proxy_domains.length > 0) {
      proxyDomainsText.value = cfg.proxy_domains.join('\n')
    } else {
      const defaults = await GetDefaultProxyDomains()
      proxyDomainsText.value = defaults.join('\n')
    }
  } catch (e: any) {
    toast.error(e?.message || String(e))
  }
}

function buildNodePayload() {
  const domains = proxyDomainsText.value
    .split('\n')
    .map(s => s.trim())
    .filter(Boolean)
  return {
    server: server.value.trim(),
    port: port.value || 443,
    password: password.value,
    sni: sni.value.trim() || 'www.microsoft.com',
    mode: mode.value,
    listen_port: listenPort.value || 7891,
    dialer_proxy: dialerProxy.value.trim(),
    bind_interface: bindInterface.value.trim(),
    proxy_domains: domains,
  }
}

async function save() {
  busy.value = true
  try {
    const err = await SaveConfig(buildNodePayload())
    if (err) {
      toast.error(err)
    } else {
      toast.success(t('config.saved'))
    }
  } finally {
    busy.value = false
  }
}

async function testNodeHealth() {
  if (!server.value.trim()) {
    toast.warn(t('config.fill_server'))
    return
  }
  busy.value = true
  healthBadge.value = ''
  try {
    const res = await CheckHealth(server.value.trim(), port.value || 443, sni.value.trim())
    if (res.status === 'online' || res.status === 'degraded') {
      healthBadge.value = `${res.status.toUpperCase()} · ${res.rtt_ms}ms`
      toast.success(`Node ${res.status} (${res.rtt_ms}ms)`)
    } else {
      healthBadge.value = 'OFFLINE'
      toast.error(res.error || 'Node unreachable')
    }
  } finally {
    busy.value = false
  }
}

async function resetDomains() {
  const defaults = await GetDefaultProxyDomains()
  proxyDomainsText.value = defaults.join('\n')
  toast.info(t('config.domains_reset_done'))
}

async function handleInject() {
  busy.value = true
  try {
    const saveErr = await SaveConfig(buildNodePayload())
    if (saveErr) {
      toast.error(saveErr)
      return
    }
    const err = await InjectClashConfig()
    if (err) {
      toast.error(err)
    } else {
      toast.success(t('config.inject_success'))
      await refreshIntegration()
      await state.refreshCompanion()
    }
  } finally {
    busy.value = false
  }
}

async function handleRemove() {
  busy.value = true
  try {
    const err = await RemoveClashConfig()
    if (err) {
      toast.error(err)
    } else {
      toast.success(t('config.remove_success'))
      await refreshIntegration()
      await state.refreshCompanion()
    }
  } finally {
    busy.value = false
  }
}

async function handleExportStandalone() {
  busy.value = true
  try {
    const saveErr = await SaveConfig(buildNodePayload())
    if (saveErr) {
      toast.error(saveErr)
      return
    }
    const [outPath, err] = await ExportStandaloneClash()
    if (err) {
      toast.error(err)
    } else {
      toast.success(`${t('config.exported')}: ${outPath}`)
    }
  } finally {
    busy.value = false
  }
}

async function importLink() {
  if (!videLink.value.trim()) return
  const [node, err] = await ImportVideLink(videLink.value.trim())
  if (err) {
    toast.error(err)
    return
  }
  server.value = node.server
  port.value = node.port || 443
  password.value = node.password
  if (node.sni) sni.value = node.sni
  videLink.value = ''
  toast.success(t('config.link_imported'))
}

async function exportLink() {
  if (!server.value.trim()) {
    toast.warn(t('config.fill_server'))
    return
  }
  const [link, err] = await ExportVideLink(buildNodePayload())
  if (err) {
    toast.error(err)
    return
  }
  videLink.value = link
  try {
    await navigator.clipboard.writeText(link)
    toast.success(t('config.link_copied'))
  } catch {
    toast.info(t('config.link_exported'))
  }
}

onMounted(() => {
  loadSaved()
  refreshIntegration()
})
</script>

<template>
  <div class="fade-enter config-page">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('config.title') }}</h1>
        <p class="page-subtitle">{{ t('config.subtitle') }}</p>
      </div>
      <div style="display: flex; gap: 8px;">
        <button class="btn-secondary" :disabled="busy" @click="testNodeHealth">
          {{ t('config.test') }}
        </button>
        <button class="btn-primary" :disabled="busy" @click="save">
          {{ t('config.save') }}
        </button>
      </div>
    </div>

    <!-- Card 1: Local Controller Profile Integration -->
    <div class="card">
      <div class="card-header">
        <span class="card-title">{{ t('config.profile_integration') }}</span>
        <span
          v-if="clashInfo?.installed"
          :class="['badge', clashInfo.vp_injected ? 'ok' : 'accent']"
        >
          {{ clashInfo.vp_injected ? t('config.injected') : t('config.ready_to_inject') }}
        </span>
        <span v-else class="badge muted">{{ t('config.not_detected') }}</span>
      </div>

      <div class="integration-body">
        <div class="integration-meta">
          <div v-if="clashInfo?.installed">
            <span class="meta-k">{{ t('config.active_profile') }}:</span>
            <strong style="color: var(--text-primary); margin-left: 6px;">{{ clashInfo.active_name || clashInfo.active_uid }}</strong>
          </div>
          <div v-else class="meta-k">
            {{ clashInfo?.error || t('config.no_controller_found') }}
          </div>
        </div>
        <div class="integration-actions">
          <button
            class="btn-primary"
            :disabled="busy || !clashInfo?.installed"
            @click="handleInject"
          >
            {{ t('config.inject_btn') }}
          </button>
          <button
            class="btn-secondary"
            :disabled="busy || !clashInfo?.installed || !clashInfo?.vp_injected"
            @click="handleRemove"
          >
            {{ t('config.restore_btn') }}
          </button>
          <button
            class="btn-ghost"
            :disabled="busy"
            @click="handleExportStandalone"
          >
            {{ t('config.export_yaml') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Card 2: Node & Inbound Settings -->
    <div class="grid-2">
      <div class="card">
        <div class="card-header">
          <span class="card-title">{{ t('config.server_connection') }}</span>
          <span v-if="healthBadge" :class="['badge', healthBadge === 'OFFLINE' ? 'fail' : 'ok']">
            {{ healthBadge }}
          </span>
        </div>

        <div class="form-grid-2">
          <div>
            <label class="input-label">{{ t('config.server') }}</label>
            <input v-model="server" class="input-field mono" placeholder="your-node.example.com" />
          </div>
          <div>
            <label class="input-label">{{ t('config.port') }}</label>
            <input v-model.number="port" class="input-field mono" type="number" min="1" max="65535" />
          </div>
        </div>

        <div class="form-row">
          <label class="input-label">{{ t('config.password') }}</label>
          <div class="pw-wrap">
            <input
              v-model="password"
              class="input-field mono"
              :type="showPassword ? 'text' : 'password'"
              :placeholder="t('config.enter_password')"
            />
            <button class="pw-toggle" type="button" @click="showPassword = !showPassword">
              {{ showPassword ? 'Hide' : 'Show' }}
            </button>
          </div>
        </div>

        <div class="form-grid-2">
          <div>
            <label class="input-label">{{ t('config.sni') }}</label>
            <input v-model="sni" class="input-field mono" placeholder="www.microsoft.com" />
          </div>
          <div>
            <label class="input-label">{{ t('config.listen_port') }}</label>
            <input v-model.number="listenPort" class="input-field mono" type="number" min="1024" max="65535" />
          </div>
        </div>

        <div class="form-grid-2" style="margin-top: 10px;">
          <div>
            <label class="input-label">{{ t('config.dialer_proxy') }}</label>
            <input v-model="dialerProxy" class="input-field" :placeholder="t('config.optional')" />
          </div>
          <div>
            <label class="input-label">{{ t('config.bind_interface') }}</label>
            <input v-model="bindInterface" class="input-field" :placeholder="t('config.optional')" />
          </div>
        </div>

        <!-- Mode Selector -->
        <div class="form-row" style="margin-top: 12px;">
          <label class="input-label">{{ t('config.tunnel_mode') }}</label>
          <div class="mode-row">
            <button
              type="button"
              :class="mode === 'proxy' ? 'btn-primary' : 'btn-secondary'"
              @click="mode = 'proxy'"
            >
              Proxy (SOCKS5/HTTP)
            </button>
            <button
              type="button"
              :class="mode === 'tun' ? 'btn-primary' : 'btn-secondary'"
              @click="mode = 'tun'"
            >
              TUN (System)
            </button>
          </div>
          <div v-if="mode === 'tun'" class="banner warn" style="margin-top: 8px;">
            <span>!</span>
            <span>{{ t('config.tun_mode_warning') }}</span>
          </div>
        </div>

        <!-- VideLink Import / Export -->
        <div class="form-row" style="margin-top: 14px; padding-top: 12px; border-top: 1px solid var(--border);">
          <label class="input-label">VideLink (vide://)</label>
          <div style="display: flex; gap: 6px;">
            <input v-model="videLink" class="input-field mono" placeholder="vide://..." />
            <button class="btn-secondary" type="button" @click="importLink">{{ t('config.import') }}</button>
            <button class="btn-ghost" type="button" @click="exportLink">{{ t('config.export') }}</button>
          </div>
        </div>
      </div>

      <!-- Card 3: Routing Whitelist -->
      <div class="card domains-card">
        <div class="card-header">
          <span class="card-title">{{ t('config.proxy_domains_title') }}</span>
          <button class="btn-ghost" type="button" @click="resetDomains">
            {{ t('config.proxy_domains_reset') }}
          </button>
        </div>
        <p class="domains-hint">{{ t('config.proxy_domains_hint') }}</p>
        <textarea
          v-model="proxyDomainsText"
          class="input-field mono domains-textarea"
          rows="16"
        ></textarea>
      </div>
    </div>
  </div>
</template>

<style scoped>
.config-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.integration-body {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.integration-meta {
  font-size: 12.5px;
}

.meta-k {
  color: var(--text-muted);
}

.integration-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.form-grid-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-bottom: 10px;
}

.form-row {
  margin-bottom: 10px;
}

.pw-wrap {
  position: relative;
}

.pw-toggle {
  position: absolute;
  right: 8px;
  top: 50%;
  transform: translateY(-50%);
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 11px;
  cursor: pointer;
}

.pw-toggle:hover {
  color: var(--text-primary);
}

.mode-row {
  display: flex;
  gap: 8px;
}

.domains-card {
  display: flex;
  flex-direction: column;
}

.domains-hint {
  font-size: 11.5px;
  color: var(--text-muted);
  margin-bottom: 10px;
}

.domains-textarea {
  flex: 1;
  min-height: 290px;
  font-size: 12px;
}
</style>
