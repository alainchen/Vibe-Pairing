<script setup lang="ts">
import { ref } from 'vue'

const language = ref('en')
const theme = ref('dark')
const autoConnect = ref(false)
const checkInterval = ref(10)
const maxFailures = ref(3)

const languages = [
  { value: 'en', label: 'English' },
  { value: 'zh', label: '中文' },
  { value: 'ja', label: '日本語' },
]
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">Settings</h1>
    </div>

    <!-- General -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">General</div>

      <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px;">
        <div>
          <label class="input-label">Language</label>
          <select v-model="language" class="input-field">
            <option v-for="lang in languages" :key="lang.value" :value="lang.value">
              {{ lang.label }}
            </option>
          </select>
        </div>
        <div>
          <label class="input-label">Theme</label>
          <select v-model="theme" class="input-field">
            <option value="dark">Dark</option>
            <option value="light">Light (coming soon)</option>
          </select>
        </div>
      </div>

      <div style="margin-top: 16px; display: flex; align-items: center; gap: 8px;">
        <input type="checkbox" v-model="autoConnect" id="autoConnect" style="accent-color: var(--accent);" />
        <label for="autoConnect" style="font-size: 13px; color: var(--text-secondary); cursor: pointer;">
          Auto-connect on startup
        </label>
      </div>
    </div>

    <!-- Kill Switch -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">Kill Switch</div>
      <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px;">
        <div>
          <label class="input-label">Check interval (seconds)</label>
          <input v-model.number="checkInterval" class="input-field" type="number" min="5" max="60" />
        </div>
        <div>
          <label class="input-label">Max failures before trip</label>
          <input v-model.number="maxFailures" class="input-field" type="number" min="1" max="10" />
        </div>
      </div>
    </div>

    <!-- About -->
    <div class="card">
      <div class="card-title">About</div>
      <div style="font-size: 13px; color: var(--text-secondary); line-height: 1.8;">
        <div><strong style="color: var(--text-primary);">Vibe-Pairing</strong> v0.3.0</div>
        <div>Secure Nested Proxy Tunnel</div>
        <div style="margin-top: 8px; color: var(--text-muted);">
          github.com/AlainChen/Vibe-Pairing
        </div>
        <div style="margin-top: 4px; color: var(--text-muted); font-size: 11px;">
          Wails v3 + Vue3 + Go | MIT License
        </div>
      </div>
    </div>
  </div>
</template>
