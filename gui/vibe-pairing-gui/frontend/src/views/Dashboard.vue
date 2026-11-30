<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  LoadConfig,
  StartTunnel,
  StopTunnel,
} from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'
import { useAppState } from '../store/appState'
import { useToast } from '../store/toast'

const { t } = useI18n()
const state = useAppState()
const toast = useToast()

const tunnelBusy = ref(false)

const companion = computed(() => state.companion.value)
const audit = computed(() => state.consistencyReport.value)
const matrix = computed(() => state.matrixReport.value)

const standaloneRunning = computed(() => companion.value?.standalone_state === 'running')

function countryFlag(code?: string): string {
  if (!code || code.length !== 2) return '🌐'
  const offset = 0x1F1E6 - 65
  return String.fromCodePoint(
    code.toUpperCase().charCodeAt(0) + offset,
    code.toUpperCase().charCodeAt(1) + offset,
  )
}

async function toggleStandaloneTunnel() {
  if (tunnelBusy.value) return
  tunnelBusy.value = true
  try {
    if (standaloneRunning.value) {
      const err = await StopTunnel()
      if (err) {
        toast.error(err)
      } else {
        toast.info(t('dashboard.tunnel_stopped'))
      }
    } else {
      const cfg = await LoadConfig()
      if (!cfg.server) {
        toast.warn(t('dashboard.no_server_hint'))
        state.navigate('config')
        return
      }
      const err = await StartTunnel(cfg.server, cfg.port || 443, cfg.password || '')
      if (err) {
        toast.error(err)
      } else {
        toast.success(t('dashboard.tunnel_started'))
      }
    }
    await state.refreshCompanion()
  } catch (e: any) {
    toast.error(e?.message || String(e))
  } finally {
    tunnelBusy.value = false
  }
}

const recentEvents = computed(() => state.activities.value.slice(0, 7))
</script>

<template>
  <div class="fade-enter dash-stack">
    <!-- Hero Row: Unified Mode Cockpit (Companion + Standalone) -->
    <div class="card hero-card">
      <div class="hero-main">
        <div>
          <div class="hero-badges">
            <span v-if="companion?.controller_available" class="badge ok">
              ● {{ t('dashboard.companion_active') }}
            </span>
            <span v-else-if="standaloneRunning" class="badge accent">
              ● {{ t('dashboard.standalone_active') }}
            </span>
            <span v-else class="badge muted">
              ○ {{ t('status.offline') }}
            </span>

            <span v-if="companion?.tun_enabled" class="badge accent">TUN</span>
            <span v-if="audit?.dual_exit_active" class="badge ok">
              {{ t('dashboard.dual_exit') }}
            </span>
          </div>

          <h2 class="hero-title">
            <template v-if="companion?.controller_available">
              {{ companion.active_ai_leaf || t('dashboard.controller_connected') }}
            </template>
            <template v-else-if="standaloneRunning">
              {{ t('dashboard.standalone_running_title') }} (PID {{ companion?.standalone_pid }})
            </template>
            <template v-else>
              {{ t('dashboard.idle_title') }}
            </template>
          </h2>

          <div class="hero-meta mono">
            <span v-if="companion?.core_version">Core {{ companion.core_version }}</span>
            <span v-if="companion?.proxy_addr">Proxy {{ companion.proxy_addr }}</span>
            <span v-if="companion?.active_ai_group">Group: {{ companion.active_ai_group }}</span>
            <span v-if="companion?.standalone_uptime">Uptime: {{ companion.standalone_uptime }}</span>
          </div>
        </div>

        <div class="hero-actions">
          <button
            class="btn-primary"
            :disabled="state.auditLoading.value"
            @click="state.runFullAudit()"
          >
            {{ state.auditLoading.value ? t('common.running') : '⛨ ' + t('dashboard.run_audit') }}
          </button>
          <button
            class="btn-secondary"
            :disabled="state.matrixLoading.value"
            @click="state.runMatrix()"
          >
            {{ state.matrixLoading.value ? t('common.running') : '◈ ' + t('dashboard.scan_matrix') }}
          </button>
          <button
            :class="standaloneRunning ? 'btn-danger' : 'btn-ghost'"
            :disabled="tunnelBusy"
            @click="toggleStandaloneTunnel"
          >
            {{ standaloneRunning ? t('connection.disconnect') : t('dashboard.start_standalone') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Row 2: Dual-Exit Identity Cards -->
    <div class="grid-2">
      <!-- AI Egress Card -->
      <div class="card exit-card">
        <div class="card-header">
          <span class="card-title">{{ t('dashboard.ai_egress') }}</span>
          <span
            v-if="audit?.ai_exit"
            :class="['badge', audit.ai_exit.is_residential ? 'ok' : 'warn']"
          >
            {{ audit.ai_exit.is_residential ? t('audit.residential') : t('audit.datacenter') }}
          </span>
          <span v-else class="badge muted">{{ t('common.not_verified') }}</span>
        </div>

        <div v-if="audit?.ai_exit" class="exit-body">
          <div class="exit-ip-row">
            <span class="exit-flag">{{ countryFlag(audit.ai_exit.country) }}</span>
            <span class="exit-ip mono">{{ audit.ai_exit.ip }}</span>
          </div>
          <div class="exit-details">
            <div><span class="kv-label">ISP</span><span class="kv-val">{{ audit.ai_exit.asn }} {{ audit.ai_exit.org || '--' }}</span></div>
            <div><span class="kv-label">Location</span><span class="kv-val">{{ audit.ai_exit.city || '--' }}, {{ audit.ai_exit.country || '--' }}</span></div>
            <div>
              <span class="kv-label">Checks</span>
              <span class="kv-val">
                <span :class="['badge', audit.ai_exit_consistent ? 'ok' : 'fail']">
                  {{ audit.ai_exit_consistent ? 'IP Consistent' : 'IP Drift' }}
                </span>
                <span :class="['badge', audit.oauth_route_aligned ? 'ok' : 'fail']" style="margin-left: 6px;">
                  {{ audit.oauth_route_aligned ? 'OAuth Aligned' : 'OAuth Split' }}
                </span>
              </span>
            </div>
          </div>
        </div>
        <div v-else class="empty-hint">
          {{ t('dashboard.audit_prompt') }}
        </div>
      </div>

      <!-- Default / Fallback Egress Card -->
      <div class="card exit-card">
        <div class="card-header">
          <span class="card-title">{{ t('dashboard.fallback_egress') }}</span>
          <span
            v-if="audit?.fallback_exit"
            :class="['badge', audit.dual_exit_active ? 'ok' : 'accent']"
          >
            {{ audit.dual_exit_active ? t('dashboard.decoupled') : t('dashboard.single_exit') }}
          </span>
          <span v-else class="badge muted">--</span>
        </div>

        <div v-if="audit?.fallback_exit" class="exit-body">
          <div class="exit-ip-row">
            <span class="exit-flag">{{ countryFlag(audit.fallback_exit.country) }}</span>
            <span class="exit-ip mono">{{ audit.fallback_exit.ip }}</span>
          </div>
          <div class="exit-details">
            <div><span class="kv-label">ISP</span><span class="kv-val">{{ audit.fallback_exit.asn }} {{ audit.fallback_exit.org || '--' }}</span></div>
            <div><span class="kv-label">Location</span><span class="kv-val">{{ audit.fallback_exit.city || '--' }}, {{ audit.fallback_exit.country || '--' }}</span></div>
            <div v-if="companion?.active_direct_leaf">
              <span class="kv-label">Active Node</span>
              <span class="kv-val">{{ companion.active_direct_leaf }}</span>
            </div>
          </div>
        </div>
        <div v-else class="empty-hint">
          {{ companion?.active_direct_leaf ? `Active: ${companion.active_direct_leaf}` : t('dashboard.fallback_prompt') }}
        </div>
      </div>
    </div>

    <!-- Row 3: Matrix Snapshot + Live Activity -->
    <div class="grid-2">
      <!-- Relay Matrix Snapshot -->
      <div class="card">
        <div class="card-header">
          <span class="card-title">{{ t('dashboard.matrix_snapshot') }}</span>
          <button class="btn-ghost" @click="state.navigate('matrix')">
            {{ t('common.open') }} →
          </button>
        </div>

        <div v-if="matrix && matrix.groups.length > 0" class="group-mini-list">
          <div
            v-for="g in matrix.groups.slice(0, 5)"
            :key="g.name"
            class="group-mini-row"
            @click="state.navigate('matrix')"
          >
            <div class="group-mini-left">
              <span class="group-mini-name">{{ g.name }}</span>
              <span class="group-mini-active">{{ g.active_now }}</span>
            </div>
            <span
              :class="[
                'badge',
                g.alive_nodes === 0 ? 'fail' : g.alive_nodes < g.total_nodes ? 'warn' : 'ok',
              ]"
            >
              {{ g.alive_nodes }}/{{ g.total_nodes }}
            </span>
          </div>
          <div v-if="matrix.diagnoses && matrix.diagnoses.length > 0" class="banner warn" style="margin-top: 8px;">
            <span>!</span>
            <span>{{ matrix.diagnoses[0] }}</span>
          </div>
        </div>
        <div v-else class="empty-hint">
          {{ t('dashboard.matrix_prompt') }}
        </div>
      </div>

      <!-- Live Activity Stream -->
      <div class="card">
        <div class="card-header">
          <span class="card-title">{{ t('dashboard.activity') }}</span>
          <button class="btn-ghost" @click="state.navigate('debug')">
            {{ t('nav.debug') }} →
          </button>
        </div>

        <div class="mini-log-list">
          <div v-for="(ev, idx) in recentEvents" :key="idx" class="mini-log-row">
            <span class="mono mini-log-time">{{ ev.time }}</span>
            <span :class="['mini-log-cat', ev.level]">{{ ev.category }}</span>
            <span class="mini-log-msg">{{ ev.message }}</span>
          </div>
          <div v-if="recentEvents.length === 0" class="empty-hint">
            {{ t('logs.no_logs') }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dash-stack {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.hero-card {
  padding: 18px 20px;
}

.hero-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.hero-badges {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
}

.hero-title {
  font-size: 17px;
  font-weight: 700;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.hero-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 11.5px;
  color: var(--text-muted);
}

.hero-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.exit-card {
  min-height: 156px;
  display: flex;
  flex-direction: column;
}

.exit-ip-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}

.exit-flag {
  font-size: 22px;
}

.exit-ip {
  font-size: 18px;
  font-weight: 700;
  color: var(--text-primary);
}

.exit-details {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
}

.exit-details > div {
  display: flex;
  align-items: center;
  gap: 10px;
}

.kv-label {
  width: 68px;
  color: var(--text-muted);
  font-size: 11px;
  flex-shrink: 0;
}

.kv-val {
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.empty-hint {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 20px 12px;
  color: var(--text-muted);
  font-size: 12px;
}

.group-mini-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.group-mini-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
  border: 1px solid var(--border);
  cursor: pointer;
  transition: border-color var(--transition-fast);
}

.group-mini-row:hover {
  border-color: var(--accent);
}

.group-mini-left {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.group-mini-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-primary);
}

.group-mini-active {
  font-size: 11px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mini-log-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.mini-log-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 11.5px;
  padding-bottom: 5px;
  border-bottom: 1px solid var(--border);
}

.mini-log-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.mini-log-time {
  color: var(--text-muted);
  font-size: 10.5px;
  flex-shrink: 0;
}

.mini-log-cat {
  font-size: 10px;
  font-weight: 700;
  padding: 1px 5px;
  border-radius: 4px;
  background: var(--bg-elevated);
  color: var(--text-secondary);
  flex-shrink: 0;
}

.mini-log-cat.ok { background: var(--success-glow); color: var(--success); }
.mini-log-cat.warn { background: var(--warning-glow); color: var(--warning); }
.mini-log-cat.error { background: var(--danger-glow); color: var(--danger); }

.mini-log-msg {
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
