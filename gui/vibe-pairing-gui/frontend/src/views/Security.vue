<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RunSecurityAudit } from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'

const { t } = useI18n()

interface AuditCheck {
  name: string
  icon: string
  status: 'pass' | 'fail' | 'warn' | 'pending'
  detail: string
}

const loading = ref(false)
const checks = ref<AuditCheck[]>([
  { name: 'IP Type', icon: '🌐', status: 'pending', detail: 'Not checked' },
  { name: 'DNS Leak', icon: '🔍', status: 'pending', detail: 'Not checked' },
  { name: 'WebRTC', icon: '📡', status: 'pending', detail: 'Not checked' },
  { name: 'Timezone', icon: '🕐', status: 'pending', detail: 'Not checked' },
  { name: 'IPv6 Leak', icon: '🔒', status: 'pending', detail: 'Not checked' },
])
const ready = ref<boolean | null>(null)

async function runAudit() {
  loading.value = true
  ready.value = null

  try {
    const res = await RunSecurityAudit()
    
    // Convert to UI format mapped by Name
    let newChecks = [...checks.value]
    
    res.checks.forEach(backendCheck => {
       const idx = newChecks.findIndex(c => c.name === backendCheck.name)
       if (idx !== -1) {
           newChecks[idx].status = backendCheck.status as any
           newChecks[idx].detail = backendCheck.detail
       }
    })
    
    checks.value = newChecks
    ready.value = res.ready
  } catch(err) {
    console.error("Audit error:", err)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">{{ t('audit.title', 'Security Audit') }}</h1>
      <button class="btn-primary" @click="runAudit" :disabled="loading">
        {{ loading ? t('connection.connecting', 'Checking...') : t('audit.run', 'Run Check') }}
      </button>
    </div>

    <div class="audit-list">
      <div class="audit-card" v-for="check in checks" :key="check.name">
        <div class="audit-left">
          <div
            class="audit-icon"
            :style="{
              background: check.status === 'pass' ? 'var(--success-glow)' :
                         check.status === 'fail' ? 'var(--danger-glow)' :
                         check.status === 'warn' ? 'var(--warning-glow)' :
                         'var(--bg-elevated)',
              color: check.status === 'pass' ? 'var(--success)' :
                     check.status === 'fail' ? 'var(--danger)' :
                     check.status === 'warn' ? 'var(--warning)' :
                     'var(--text-muted)'
            }"
          >
            {{ check.icon }}
          </div>
          <div>
            <div class="audit-name">{{ check.name }}</div>
            <div class="audit-detail">{{ check.detail }}</div>
          </div>
        </div>
        <span
          v-if="check.status !== 'pending'"
          :class="['badge', check.status]"
        >
          {{ t('audit.' + check.status, check.status.toUpperCase()) }}
        </span>
        <span v-else class="badge" style="background: var(--bg-elevated); color: var(--text-muted);">
          --
        </span>
      </div>
    </div>

    <div v-if="ready !== null" style="margin-top: 20px; text-align: center;">
      <div v-if="ready" style="color: var(--success); font-size: 16px; font-weight: 600;">
        ✓ {{ t('audit.ready', 'Ready') }} - {{ t('audit.all_passed', 'all checks passed') }}
      </div>
      <div v-else style="color: var(--warning); font-size: 16px; font-weight: 600;">
        ⚠ {{ t('audit.not_ready', 'Review warnings above') }}
      </div>
    </div>
  </div>
</template>
