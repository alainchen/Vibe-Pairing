<script setup lang="ts">
import { ref } from 'vue'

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

function runAudit() {
  loading.value = true
  ready.value = null

  // Simulate sequential checks (will be replaced by Go binding)
  const results: AuditCheck[] = [
    { name: 'IP Type', icon: '🌐', status: 'pass', detail: 'Residential ISP (Tokyo, JP)' },
    { name: 'DNS Leak', icon: '🔍', status: 'pass', detail: 'Clean - no corporate DNS' },
    { name: 'WebRTC', icon: '📡', status: 'warn', detail: 'Browser detected - use safe browser' },
    { name: 'Timezone', icon: '🕐', status: 'pass', detail: 'System: Asia/Tokyo | IP: JP' },
    { name: 'IPv6 Leak', icon: '🔒', status: 'pass', detail: 'IPv6 blocked' },
  ]

  let i = 0
  const interval = setInterval(() => {
    if (i < results.length) {
      checks.value[i] = results[i]
      i++
    } else {
      clearInterval(interval)
      loading.value = false
      ready.value = results.every(c => c.status !== 'fail')
    }
  }, 400)
}
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">Security Audit</h1>
      <button class="btn-primary" @click="runAudit" :disabled="loading">
        {{ loading ? 'Checking...' : 'Run Check' }}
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
          {{ check.status.toUpperCase() }}
        </span>
        <span v-else class="badge" style="background: var(--bg-elevated); color: var(--text-muted);">
          --
        </span>
      </div>
    </div>

    <div v-if="ready !== null" style="margin-top: 20px; text-align: center;">
      <div v-if="ready" style="color: var(--success); font-size: 16px; font-weight: 600;">
        ✓ Ready - all checks passed
      </div>
      <div v-else style="color: var(--warning); font-size: 16px; font-weight: 600;">
        ⚠ Review warnings above
      </div>
    </div>
  </div>
</template>
