<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import Dashboard from './views/Dashboard.vue'
import Matrix from './views/Matrix.vue'
import Security from './views/Security.vue'
import Config from './views/Config.vue'
import Debug from './views/Debug.vue'
import Settings from './views/Settings.vue'
import Toast from './components/Toast.vue'
import { useAppState } from './store/appState'

const { t, locale } = useI18n()
const state = useAppState()

const pageComponents: Record<string, any> = {
  dashboard: Dashboard,
  matrix: Matrix,
  security: Security,
  config: Config,
  debug: Debug,
  settings: Settings,
}

const navItems = [
  { id: 'dashboard', icon: '⊞', labelKey: 'nav.dashboard' },
  { id: 'matrix', icon: '◈', labelKey: 'nav.matrix' },
  { id: 'security', icon: '⛨', labelKey: 'nav.security' },
  { id: 'config', icon: '⚙', labelKey: 'nav.config' },
  { id: 'debug', icon: '⚡', labelKey: 'nav.debug' },
  { id: 'settings', icon: '◎', labelKey: 'nav.settings' },
]

const currentComponent = computed(() => pageComponents[state.currentPage.value] || Dashboard)
const currentTitle = computed(() => {
  const item = navItems.find(n => n.id === state.currentPage.value)
  return item ? t(item.labelKey) : 'Vibe-Pairing'
})

const modeSummary = computed(() => {
  const c = state.companion.value
  if (!c) return t('status.detecting')
  if (c.controller_available) {
    return `${t('status.companion')} · ${c.proxy_addr}`
  }
  if (c.standalone_state === 'running') {
    return `${t('status.standalone')} (${c.standalone_mode.toUpperCase()})`
  }
  return t('status.offline')
})

onMounted(() => {
  state.bootstrap((loc: string) => {
    locale.value = loc
  })
})

onUnmounted(() => {
  state.teardown()
})
</script>

<template>
  <div class="app-layout">
    <!-- Labeled Navigation Sidebar -->
    <nav class="sidebar">
      <div class="sidebar-brand">
        <div class="sidebar-logo">VP</div>
        <div class="sidebar-brand-text">
          <span class="sidebar-title">Vibe-Pairing</span>
          <span class="sidebar-sub mono">v{{ state.appVersion.value }}</span>
        </div>
      </div>

      <button
        v-for="item in navItems"
        :key="item.id"
        class="nav-item"
        :class="{ active: state.currentPage.value === item.id }"
        :title="t(item.labelKey)"
        @click="state.navigate(item.id)"
      >
        <span class="nav-icon">{{ item.icon }}</span>
        <span class="nav-label">{{ t(item.labelKey) }}</span>

        <!-- Live contextual badges -->
        <span
          v-if="item.id === 'matrix' && state.matrixAlertCount.value > 0"
          class="nav-badge warn"
        >
          {{ state.matrixAlertCount.value }}
        </span>
        <span
          v-else-if="item.id === 'security' && state.consistencyReport.value"
          :class="['nav-badge', state.consistencyReport.value.ready ? 'ok' : 'warn']"
        >
          {{ state.consistencyReport.value.ready ? 'OK' : '!' }}
        </span>
      </button>

      <div class="sidebar-spacer"></div>

      <div class="sidebar-footer">
        <div style="display: flex; align-items: center; gap: 6px;">
          <span :class="['status-dot', state.isOnline.value ? 'ok' : 'fail']"></span>
          <span>{{ state.isOnline.value ? t('status.online') : t('status.offline') }}</span>
        </div>
        <div v-if="state.companion.value?.core_version" class="mono" style="font-size: 10px; opacity: 0.8;">
          Core {{ state.companion.value.core_version }}
        </div>
      </div>
    </nav>

    <!-- Main Area -->
    <div class="main-area">
      <header class="header">
        <div class="header-left">
          <span class="header-title">{{ currentTitle }}</span>
        </div>
        <div class="header-right">
          <span :class="['pill', state.isOnline.value ? 'ok' : '']">
            <span :class="['status-dot', state.isOnline.value ? 'ok' : 'fail']"></span>
            <span>{{ modeSummary }}</span>
          </span>
          <button
            class="btn-ghost"
            :disabled="state.companionLoading.value"
            @click="state.refreshCompanion()"
          >
            {{ state.companionLoading.value ? '...' : '↻ ' + t('common.refresh') }}
          </button>
        </div>
      </header>

      <main class="content">
        <KeepAlive>
          <component :is="currentComponent" :key="state.currentPage.value" />
        </KeepAlive>
      </main>

      <Toast />

      <footer class="status-bar">
        <div class="status-bar-group">
          <span>Vibe-Pairing v{{ state.appVersion.value }}</span>
          <span v-if="state.companion.value?.active_ai_leaf">
            AI → <strong style="color: var(--text-secondary);">{{ state.companion.value.active_ai_leaf }}</strong>
          </span>
        </div>
        <div class="status-bar-group mono">
          <span v-if="state.consistencyReport.value?.ai_exit?.ip">
            AI IP: {{ state.consistencyReport.value.ai_exit.ip }}
          </span>
          <span v-if="state.companion.value?.proxy_addr">
            Proxy: {{ state.companion.value.proxy_addr }}
          </span>
        </div>
      </footer>
    </div>
  </div>
</template>
