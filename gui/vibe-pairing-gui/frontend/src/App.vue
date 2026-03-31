<script setup lang="ts">
import { ref } from 'vue'
import Dashboard from './views/Dashboard.vue'
import Security from './views/Security.vue'
import Config from './views/Config.vue'
import Logs from './views/Logs.vue'
import Settings from './views/Settings.vue'
import Toast from './components/Toast.vue'

const currentPage = ref('dashboard')
const connected = ref(false)

const pages = [
  { id: 'dashboard', icon: '⊞', label: 'Dashboard' },
  { id: 'security', icon: '⛨', label: 'Security' },
  { id: 'config', icon: '⚙', label: 'Config' },
  { id: 'logs', icon: '☰', label: 'Logs' },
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
        <Dashboard v-if="currentPage === 'dashboard'" v-model:connected="connected" />
        <Security v-else-if="currentPage === 'security'" />
        <Config v-else-if="currentPage === 'config'" />
        <Logs v-else-if="currentPage === 'logs'" />
        <Settings v-else-if="currentPage === 'settings'" />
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
