<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { GetSettings, SaveSettings, GetAppInfo, GetKillSwitchStatus } from '../../bindings/github.com/AlainChen/vibe-pairing/gui/app'

const language = ref('en')
const theme = ref('dark')
const autoConnect = ref(false)
const checkInterval = ref(10)
const maxFailures = ref(3)
const saveStatus = ref<string | null>(null)

const appVersion = ref('...')
const appGo = ref('...')
const killSwitchState = ref('...')

const languages = [
  { value: 'en', label: 'English' },
  { value: 'zh', label: '中文' },
  { value: 'ja', label: '日本語' },
]

async function loadSettings() {
  try {
    const settings = await GetSettings()
    language.value = settings.language || 'en'
    theme.value = settings.theme || 'dark'
    autoConnect.value = settings.auto_connect || false
    checkInterval.value = settings.check_interval || 10
    maxFailures.value = settings.max_failures || 3
  } catch (err) {
    console.error('Load settings failed:', err)
  }
}

async function saveSettingsToBackend() {
  const err = await SaveSettings({
    language: language.value,
    theme: theme.value,
    auto_connect: autoConnect.value,
    check_interval: checkInterval.value,
    max_failures: maxFailures.value,
  })
  if (err) {
    saveStatus.value = '❌ ' + err
  } else {
    saveStatus.value = '✅ Settings saved'
    setTimeout(() => { saveStatus.value = null }, 2000)
  }
}

async function loadAppInfo() {
  try {
    const info = await GetAppInfo()
    appVersion.value = info?.version || '0.4.0'
    appGo.value = info?.go || '1.26.1'
  } catch (err) {
    appVersion.value = '0.4.0'
  }
}

async function loadKillSwitchStatus() {
  try {
    const ks = await GetKillSwitchStatus()
    killSwitchState.value = ks.state || 'disabled'
  } catch {
    killSwitchState.value = 'disabled'
  }
}

// Auto-save settings on change
watch([language, theme, autoConnect, checkInterval, maxFailures], () => {
  saveSettingsToBackend()
}, { deep: true })

onMounted(() => {
  loadSettings()
  loadAppInfo()
  loadKillSwitchStatus()
})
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

      <div v-if="saveStatus" style="margin-top: 12px; font-size: 12px; color: var(--success);">
        {{ saveStatus }}
      </div>
    </div>

    <!-- Kill Switch -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">Kill Switch</div>
      <div style="margin-bottom: 12px; font-size: 13px; color: var(--text-secondary);">
        Status:
        <span :style="{ color: killSwitchState === 'tripped' ? 'var(--error)' : killSwitchState === 'armed' ? 'var(--success)' : 'var(--text-muted)' }">
          {{ killSwitchState.toUpperCase() }}
        </span>
      </div>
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
        <div><strong style="color: var(--text-primary);">Vibe-Pairing</strong> v{{ appVersion }}</div>
        <div>Secure Nested Proxy Tunnel</div>
        <div style="margin-top: 8px; color: var(--text-muted);">
          github.com/AlainChen/Vibe-Pairing
        </div>
        <div style="margin-top: 4px; color: var(--text-muted); font-size: 11px;">
          Wails v3 + Vue3 + Go {{ appGo }} | MIT License
        </div>
      </div>
    </div>
  </div>
</template>
