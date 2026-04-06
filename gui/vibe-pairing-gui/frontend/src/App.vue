<script setup lang="ts">
import { ref, computed, shallowRef, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import Dashboard from './views/Dashboard.vue'
import Security from './views/Security.vue'
import Config from './views/Config.vue'
import Logs from './views/Logs.vue'
import Settings from './views/Settings.vue'
import Debug from './views/Debug.vue'
import Toast from './components/Toast.vue'
import { GetAppInfo } from '../bindings/github.com/AlainChen/vibe-pairing/gui/app'

const { t } = useI18n()

const currentPage = ref('dashboard')
const connected = ref(false)
const appVersion = ref('')

onMounted(async () => {
  try {
    const info = await GetAppInfo()
    if (info && info.version) {
      appVersion.value = 'v' + info.version
    }
  } catch (e) {
    console.error("Failed to load app version:", e)
    appVersion.value = "v0.?.?"
  }
})

const pageComponents: Record<string, any> = {
  dashboard: Dashboard,
  security: Security,
  config: Config,
  logs: Logs,
  settings: Settings,
  debug: Debug,
}

const currentComponent = computed(() => pageComponents[currentPage.value])

const pages = [
  { id: 'dashboard', icon: '⊞', labelKey: 'nav.dashboard' },
  { id: 'security', icon: '⛨', labelKey: 'nav.security' },
  { id: 'config', icon: '⚙', labelKey: 'nav.config' },
  { id: 'logs', icon: '☰', labelKey: 'nav.logs' },
  { id: 'debug', icon: '🔧', labelKey: 'nav.debug' },
  { id: 'settings', icon: '◎', labelKey: 'nav.settings' },
]
</script>

<template>
  <div class="app-layout">
    <!-- Sidebar -->
    <nav class="sidebar">
      <div class="sidebar-logo">VP</div>
      <button
        v-for="page in pages"
        :key="page.id"
        class="nav-item"
        :class="{ active: currentPage === page.id }"
        :title="t(page.labelKey, page.id)"
        @click="currentPage = page.id"
      >
        {{ page.icon }}
      </button>
    </nav>

    <!-- Main Area -->
    <div class="main-area">
      <header class="header">
        <span class="header-title">Vibe-Pairing</span>
        <div class="header-status">
          <span :class="['status-dot', connected ? 'connected' : 'disconnected']"></span>
          <span>{{ connected ? t('connection.connected', 'Connected') : t('connection.disconnected', 'Disconnected') }}</span>
        </div>
      </header>

      <main class="content">
        <KeepAlive>
          <component
            :is="currentComponent"
            :key="currentPage"
            v-model:connected="connected"
          />
        </KeepAlive>
      </main>

      <!-- Global Toast Notifications -->
      <Toast />

      <footer class="status-bar">
        <span>Vibe-Pairing {{ appVersion }}</span>
        <span>|</span>
        <span>{{ connected ? '● ' + t('connection.connected', 'Online') : '○ ' + t('connection.disconnected', 'Offline') }}</span>
      </footer>
    </div>
  </div>
</template>
