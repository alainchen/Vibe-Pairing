<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppState } from '../store/appState'

const { t } = useI18n()
const state = useAppState()

const report = computed(() => state.consistencyReport.value)
const local = computed(() => state.localAudit.value)

const primaryAILeaf = computed(() => {
  const checks = report.value?.route_checks || []
  const firstAI = checks.find(c => c.category === 'ai' && c.active_leaf)
  return firstAI?.active_leaf || ''
})

function isMisaligned(cat: string, leaf: string): boolean {
  if (!primaryAILeaf.value || !leaf) return false
  if (cat === 'ai' || cat === 'oauth') {
    return leaf !== primaryAILeaf.value
  }
  return false
}
</script>

<template>
  <div class="fade-enter audit-page">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('audit.title') }}</h1>
        <p class="page-subtitle">{{ t('audit.subtitle') }}</p>
      </div>
      <button
        class="btn-primary"
        :disabled="state.auditLoading.value"
        @click="state.runFullAudit()"
      >
        {{ state.auditLoading.value ? t('common.running') : '⛨ ' + t('audit.run') }}
      </button>
    </div>

    <div v-if="state.auditError.value" class="banner fail">
      <span>✕</span>
      <span>{{ state.auditError.value }}</span>
    </div>

    <template v-if="report">
      <!-- Overall Verdict Banner -->
      <div :class="['banner', report.ready ? 'ok' : 'warn']">
        <strong>{{ report.ready ? '✓ ' + t('audit.ready') : '! ' + t('audit.not_ready') }}</strong>
        <span>
          — {{ report.ready ? t('audit.all_passed') : `${report.warnings?.length || 0} ${t('audit.warnings_found')}` }}
          ({{ report.proxy_addr }})
        </span>
      </div>

      <!-- 4-Card Scorecard -->
      <div class="grid-4">
        <div class="card score-card">
          <div class="score-label">{{ t('audit.exit_consistent') }}</div>
          <span :class="['badge', report.ai_exit_consistent ? 'ok' : 'fail']">
            {{ report.ai_exit_consistent ? t('audit.pass') : t('audit.fail') }}
          </span>
        </div>
        <div class="card score-card">
          <div class="score-label">{{ t('audit.residential_isp') }}</div>
          <span :class="['badge', report.ai_exit_residential ? 'ok' : 'warn']">
            {{ report.ai_exit_residential ? t('audit.residential') : t('audit.datacenter') }}
          </span>
        </div>
        <div class="card score-card">
          <div class="score-label">{{ t('audit.oauth_aligned') }}</div>
          <span :class="['badge', report.oauth_route_aligned ? 'ok' : 'fail']">
            {{ report.oauth_route_aligned ? t('audit.pass') : t('audit.fail') }}
          </span>
        </div>
        <div class="card score-card">
          <div class="score-label">{{ t('audit.ipv6') }}</div>
          <span :class="['badge', report.ipv6_blocked ? 'ok' : 'fail']">
            {{ report.ipv6_blocked ? t('audit.pass') : t('audit.fail') }}
          </span>
        </div>
      </div>

      <!-- Warnings & Recommendations -->
      <div v-if="(report.warnings && report.warnings.length > 0) || (report.recommendations && report.recommendations.length > 0)" class="card">
        <div class="card-title" style="margin-bottom: 10px;">{{ t('audit.findings') }}</div>
        <div class="finding-list">
          <div v-for="(w, i) in report.warnings || []" :key="'w'+i" class="banner warn">
            <span>!</span><span>{{ w }}</span>
          </div>
          <div v-for="(r, i) in report.recommendations || []" :key="'r'+i" class="rec-row">
            → {{ r }}
          </div>
        </div>
      </div>

      <!-- Live Trace + Non-CF AI Reachability -->
      <div class="grid-2">
        <!-- Trace IP Proof -->
        <div class="card">
          <div class="card-header">
            <span class="card-title">{{ t('audit.trace_proof') }}</span>
            <span v-if="report.dual_exit_active" class="badge ok">{{ t('dashboard.dual_exit') }}</span>
          </div>
          <div class="probe-rows">
            <div v-for="tr in report.trace_probes" :key="tr.domain" class="probe-row">
              <div class="probe-left">
                <span :class="['status-dot', tr.ok ? 'ok' : 'fail']"></span>
                <span class="probe-domain mono">{{ tr.domain }}</span>
              </div>
              <div class="probe-right mono">
                <template v-if="tr.ok">
                  <span class="probe-ip">{{ tr.ip }}</span>
                  <span class="badge muted">{{ tr.colo }}/{{ tr.loc }}</span>
                  <span class="probe-ms">{{ tr.latency_ms }}ms</span>
                </template>
                <span v-else class="badge fail">{{ tr.error || 'FAIL' }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Non-CF AI Endpoint Reachability -->
        <div class="card">
          <div class="card-header">
            <span class="card-title">{{ t('audit.ai_endpoints') }}</span>
          </div>
          <div class="probe-rows">
            <div v-for="ep in report.endpoint_checks || []" :key="ep.domain" class="probe-row">
              <div class="probe-left">
                <span :class="['status-dot', ep.ok ? 'ok' : 'fail']"></span>
                <span class="probe-domain">{{ ep.label }}</span>
                <span class="mono sub-domain">{{ ep.domain }}</span>
              </div>
              <div class="probe-right mono">
                <template v-if="ep.ok">
                  <span class="badge ok">HTTP {{ ep.status_code }}</span>
                  <span class="probe-ms">{{ ep.latency_ms }}ms</span>
                </template>
                <span v-else class="badge fail">{{ ep.error || 'FAIL' }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- OAuth & AI Route Alignment -->
      <div v-if="report.route_checks && report.route_checks.length > 0" class="card">
        <div class="card-header">
          <span class="card-title">{{ t('audit.route_alignment') }}</span>
          <span v-if="primaryAILeaf" class="badge accent">{{ primaryAILeaf }}</span>
        </div>
        <div class="route-grid">
          <div
            v-for="rc in report.route_checks"
            :key="rc.domain"
            :class="['route-item', { misaligned: isMisaligned(rc.category, rc.active_leaf) }]"
          >
            <span :class="['badge', rc.category === 'oauth' ? 'accent' : rc.category === 'ai' ? 'ok' : 'muted']">
              {{ rc.category.toUpperCase() }}
            </span>
            <span class="mono route-domain">{{ rc.domain }}</span>
            <span class="route-arrow">→</span>
            <span class="route-leaf">
              {{ rc.matched_rule === 'RULE-SET/MATCH' ? `RULE-SET (${rc.target_group})` : rc.active_leaf || rc.target_group }}
            </span>
          </div>
        </div>
      </div>
    </template>

    <!-- Local 5-Dimension Environment Checks -->
    <div v-if="local && local.checks.length > 0" class="card">
      <div class="card-header">
        <span class="card-title">{{ t('audit.local_env') }}</span>
        <span :class="['badge', local.ready ? 'ok' : 'warn']">
          {{ local.ready ? t('audit.pass') : t('audit.warn') }}
        </span>
      </div>
      <div class="local-grid">
        <div v-for="chk in local.checks" :key="chk.name" class="local-item">
          <div>
            <div class="local-name">{{ chk.name }}</div>
            <div class="local-detail mono">{{ chk.detail || '--' }}</div>
          </div>
          <span :class="['badge', chk.status]">{{ chk.status.toUpperCase() }}</span>
        </div>
      </div>
    </div>

    <div v-if="!report && !state.auditLoading.value" class="card empty-card">
      <p>{{ t('audit.empty_hint') }}</p>
      <button class="btn-primary" style="margin-top: 12px;" @click="state.runFullAudit()">
        ⛨ {{ t('audit.run') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.audit-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.score-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
}

.score-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-secondary);
}

.finding-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.rec-row {
  font-size: 12px;
  color: var(--text-secondary);
  padding-left: 8px;
}

.probe-rows {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.probe-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 7px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 12px;
}

.probe-left,
.probe-right {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.probe-domain {
  color: var(--text-primary);
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sub-domain {
  font-size: 10.5px;
  color: var(--text-muted);
}

.probe-ip {
  font-weight: 600;
  color: var(--text-primary);
}

.probe-ms {
  color: var(--text-muted);
  font-size: 11px;
  min-width: 44px;
  text-align: right;
}

.route-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
}

@media (max-width: 860px) {
  .route-grid {
    grid-template-columns: 1fr;
  }
}

.route-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
  border: 1px solid var(--border);
  font-size: 11.5px;
  min-width: 0;
}

.route-item.misaligned {
  border-color: rgba(239, 68, 68, 0.5);
  background: var(--danger-glow);
}

.route-domain {
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.route-arrow {
  color: var(--text-muted);
  flex-shrink: 0;
}

.route-leaf {
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-left: auto;
}

.local-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px;
}

.local-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 12px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.local-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-primary);
}

.local-detail {
  font-size: 11px;
  color: var(--text-muted);
  margin-top: 2px;
}

.empty-card {
  text-align: center;
  padding: 40px 20px;
  color: var(--text-muted);
}
</style>
