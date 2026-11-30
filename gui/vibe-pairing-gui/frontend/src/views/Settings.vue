<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  GetSettings,
  SaveSettings,
} from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'
import { useAppState } from '../store/appState'
import { useToast } from '../store/toast'

const { t, locale } = useI18n()
const state = useAppState()
const toast = useToast()

const language = ref('zh')
const theme = ref<'dark' | 'light'>('dark')
const controllerUrl = ref('')
const controllerSecret = ref('')
const proxyAddr = ref('')
const saving = ref(false)

const languages = [
  { value: 'zh', label: '中文' },
  { value: 'en', label: 'English' },
  { value: 'ja', label: '日本語' },
]

async function load() {
  try {
    const s = await GetSettings()
    language.value = s.language || 'zh'
    theme.value = s.theme === 'light' ? 'light' : 'dark'
    controllerUrl.value = s.controller_url || ''
    controllerSecret.value = s.controller_secret || ''
    proxyAddr.value = s.proxy_addr || ''
  } catch {}
}

async function persist(showToast = true) {
  saving.value = true
  try {
    locale.value = language.value
    state.applyTheme(theme.value)
    const err = await SaveSettings({
      language: language.value,
      theme: theme.value,
      controller_url: controllerUrl.value.trim(),
      controller_secret: controllerSecret.value.trim(),
      proxy_addr: proxyAddr.value.trim(),
    })
    if (err) {
      toast.error(err)
    } else {
      if (showToast) toast.success(t('settings.saved'))
      await state.refreshCompanion()
    }
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  load()
})
</script>

<template>
  <div class="fade-enter settings-page">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('settings.title') }}</h1>
        <p class="page-subtitle">{{ t('settings.subtitle') }}</p>
      </div>
      <button class="btn-primary" :disabled="saving" @click="persist(true)">
        {{ t('config.save') }}
      </button>
    </div>

    <!-- Appearance & Language -->
    <div class="card">
      <div class="card-title" style="margin-bottom: 12px;">{{ t('settings.appearance') }}</div>
      <div class="grid-2">
        <div>
          <label class="input-label">{{ t('settings.language') }}</label>
          <select v-model="language" class="input-field" @change="persist(false)">
            <option v-for="l in languages" :key="l.value" :value="l.value">{{ l.label }}</option>
          </select>
        </div>
        <div>
          <label class="input-label">{{ t('settings.theme') }}</label>
          <select v-model="theme" class="input-field" @change="persist(false)">
            <option value="dark">{{ t('settings.dark') }}</option>
            <option value="light">{{ t('settings.light') }}</option>
          </select>
        </div>
      </div>
    </div>

    <!-- Optional Companion Controller Overrides -->
    <div class="card">
      <div class="card-header">
        <span class="card-title">{{ t('settings.controller_override') }}</span>
        <span class="badge muted">{{ t('settings.auto_discover_hint') }}</span>
      </div>
      <div class="grid-2" style="margin-bottom: 10px;">
        <div>
          <label class="input-label">{{ t('settings.controller_url') }}</label>
          <input
            v-model="controllerUrl"
            class="input-field mono"
            placeholder="http://127.0.0.1:9090"
          />
        </div>
        <div>
          <label class="input-label">{{ t('settings.controller_secret') }}</label>
          <input
            v-model="controllerSecret"
            class="input-field mono"
            type="password"
            :placeholder="t('config.optional')"
          />
        </div>
      </div>
      <div>
        <label class="input-label">{{ t('settings.proxy_addr') }}</label>
        <input
          v-model="proxyAddr"
          class="input-field mono"
          placeholder="127.0.0.1:7897"
        />
      </div>
    </div>

    <!-- About -->
    <div class="card">
      <div class="card-title" style="margin-bottom: 10px;">{{ t('settings.about') }}</div>
      <div class="about-body">
        <div><strong>Vibe-Pairing</strong> <span class="mono">v{{ state.appVersion.value }}</span></div>
        <div class="about-desc">{{ t('settings.about_desc') }}</div>
        <div class="mono about-meta">
          Wails v3 · Vue 3 · Go {{ state.goVersion.value || '1.26' }} · MIT License
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.about-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 13px;
  color: var(--text-primary);
}

.about-desc {
  color: var(--text-secondary);
  font-size: 12.5px;
}

.about-meta {
  color: var(--text-muted);
  font-size: 11px;
  margin-top: 4px;
}
</style>
