<script setup lang="ts">
import { ref } from 'vue'

const connected = defineModel<boolean>('connected', { default: false })
const ip = ref('--')
const isp = ref('--')
const country = ref('--')
const rtt = ref(0)

const activities = ref([
  { time: '--:--:--', text: 'Ready to connect' },
])

function toggleConnection() {
  if (connected.value) {
    connected.value = false
    ip.value = '--'
    isp.value = '--'
    country.value = '--'
    rtt.value = 0
    activities.value.unshift({
      time: new Date().toLocaleTimeString('en-GB'),
      text: 'Disconnected'
    })
  } else {
    connected.value = true
    activities.value.unshift({
      time: new Date().toLocaleTimeString('en-GB'),
      text: 'Connecting to tunnel...'
    })
    // Simulate connection (will be replaced by real Go binding)
    setTimeout(() => {
      ip.value = '203.x.x.x'
      isp.value = 'Residential ISP'
      country.value = 'JP'
      rtt.value = 45
      activities.value.unshift({
        time: new Date().toLocaleTimeString('en-GB'),
        text: 'Tunnel connected - audit passed'
      })
    }, 1500)
  }
}
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">Dashboard</h1>
    </div>

    <!-- Connection Card -->
    <div :class="['connection-card', connected ? 'connected' : 'disconnected']">
      <div :class="['connection-icon', connected ? 'connected' : 'disconnected']">
        {{ connected ? '⚡' : '○' }}
      </div>
      <div class="connection-label">
        {{ connected ? 'Connected' : 'Not Connected' }}
      </div>
      <div class="connection-detail" v-if="connected">
        IP: {{ ip }} ({{ isp }}) | RTT: {{ rtt }}ms
      </div>
      <div class="connection-detail" v-else>
        Click below to establish secure tunnel
      </div>
      <button
        :class="['toggle-btn', connected ? 'disconnect' : 'connect']"
        @click="toggleConnection"
      >
        {{ connected ? 'Disconnect' : 'Connect' }}
      </button>
    </div>

    <!-- Stats Row -->
    <div class="stat-grid">
      <div class="stat-card">
        <div class="stat-label">IP Type</div>
        <div class="stat-value" :style="{ color: connected ? 'var(--success)' : 'var(--text-muted)' }">
          {{ connected ? 'Residential' : '--' }}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label">DNS Leak</div>
        <div class="stat-value" :style="{ color: connected ? 'var(--success)' : 'var(--text-muted)' }">
          {{ connected ? 'Clean' : '--' }}
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-label">Kill Switch</div>
        <div class="stat-value" :style="{ color: 'var(--accent)' }">
          {{ connected ? 'Armed' : 'Off' }}
        </div>
      </div>
    </div>

    <!-- Activity Feed -->
    <div class="card" style="margin-top: 16px;">
      <div class="card-title">Recent Activity</div>
      <div class="activity-feed">
        <div class="activity-item" v-for="(item, i) in activities.slice(0, 8)" :key="i">
          <span class="activity-time">{{ item.time }}</span>
          <span class="activity-text">{{ item.text }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
