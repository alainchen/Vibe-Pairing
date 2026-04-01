<script setup lang="ts">
import { ref, computed, shallowRef, watch } from 'vue'
import Dashboard from './views/Dashboard.vue'
import Security from './views/Security.vue'
import Config from './views/Config.vue'
import Logs from './views/Logs.vue'
import Settings from './views/Settings.vue'
import Debug from './views/Debug.vue'
import Toast from './components/Toast.vue'

const currentPage = ref('dashboard')
const connected = ref(false)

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
  { id: 'dashboard', icon: '⊞', label: 'Dashboard' },
  { id: 'security', icon: '⛨', label: 'Security' },
  { id: 'config', icon: '⚙', label: 'Config' },
  { id: 'logs', icon: '☰', label: 'Logs' },
  { id: 'debug', icon: '🔧', label: 'Debug' },
  { id: 'settings', icon: '◎', label: 'Settings' },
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
        :title="page.label"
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
          <span>{{ connected ? 'Connected' : 'Disconnected' }}</span>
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
        <span>Vibe-Pairing v0.5.0</span>
        <span>|</span>
        <span>{{ connected ? '● Online' : '○ Offline' }}</span>
      </footer>
    </div>
  </div>
</template>
