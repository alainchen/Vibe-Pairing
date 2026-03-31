<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { SaveConfig, LoadConfig, ImportVideLink, ExportVideLink, CheckHealth } from '../../bindings/github.com/AlainChen/vibe-pairing/gui/app'

const server = ref('')
const port = ref(443)
const password = ref('')
const sni = ref('www.microsoft.com')
const vibeLink = ref('')
const showPassword = ref(false)
const testing = ref(false)
const testResult = ref<string | null>(null)
const saveStatus = ref<string | null>(null)

async function loadSavedConfig() {
  try {
    const cfg = await LoadConfig()
    if (cfg.server) server.value = cfg.server
    if (cfg.port) port.value = cfg.port
    if (cfg.password) password.value = cfg.password
    if (cfg.sni) sni.value = cfg.sni
  } catch (err) {
    console.error('Load config failed:', err)
  }
}

async function saveConfig() {
  saveStatus.value = null
  const err = await SaveConfig({ server: server.value, port: port.value, password: password.value, sni: sni.value })
  if (err) {
    saveStatus.value = '❌ ' + err
  } else {
    saveStatus.value = '✅ Saved to ~/.vibe-pairing/config.yaml'
    setTimeout(() => { saveStatus.value = null }, 3000)
  }
}

async function testConnection() {
  if (!server.value) {
    testResult.value = '⚠️ Please fill in server address'
    return
  }
  testing.value = true
  testResult.value = null
  try {
    const result = await CheckHealth(server.value, port.value, sni.value)
    if (result.status === 'online') {
      testResult.value = `✅ Online (RTT: ${result.rtt_ms}ms)`
    } else if (result.status === 'degraded') {
      testResult.value = `⚠️ Degraded (RTT: ${result.rtt_ms}ms)`
    } else {
      testResult.value = `❌ Offline: ${result.error}`
    }
  } catch (err) {
    testResult.value = `❌ Error: ${err}`
  } finally {
    testing.value = false
  }
}

async function importVL() {
  if (!vibeLink.value) return
  try {
    const [node, err] = await ImportVideLink(vibeLink.value)
    if (err) {
      alert('Import failed: ' + err)
      return
    }
    server.value = node.server
    port.value = node.port
    password.value = node.password
    if (node.sni) sni.value = node.sni
    vibeLink.value = ''
    alert('✅ VibeLink imported!')
  } catch (err) {
    alert('Import error: ' + err)
  }
}

async function exportVL() {
  try {
    const [link, err] = await ExportVideLink({ server: server.value, port: port.value, password: password.value, sni: sni.value })
    if (err) {
      alert('Export failed: ' + err)
      return
    }
    vibeLink.value = link
    navigator.clipboard?.writeText(link)
    alert('✅ VibeLink copied to clipboard!')
  } catch (err) {
    alert('Export error: ' + err)
  }
}

onMounted(() => {
  loadSavedConfig()
})
</script>

<template>
  <div class="fade-enter">
    <div class="page-header">
      <h1 class="page-title">Configuration</h1>
    </div>

    <!-- Server Config -->
    <div class="card" style="margin-bottom: 16px;">
      <div class="card-title">Server Connection</div>

      <div style="display: grid; grid-template-columns: 2fr 1fr; gap: 12px; margin-bottom: 12px;">
        <div>
          <label class="input-label">Server</label>
          <input v-model="server" class="input-field" placeholder="e.g. 1.2.3.4" />
        </div>
        <div>
          <label class="input-label">Port</label>
          <input v-model.number="port" class="input-field" type="number" />
        </div>
      </div>

      <div style="margin-bottom: 12px;">
        <label class="input-label">Password</label>
        <div style="position: relative;">
          <input
            v-model="password"
            class="input-field"
            :type="showPassword ? 'text' : 'password'"
            placeholder="Enter password"
          />
          <button
            style="position: absolute; right: 8px; top: 50%; transform: translateY(-50%); background: none; border: none; color: var(--text-muted); cursor: pointer; font-size: 14px;"
            @click="showPassword = !showPassword"
          >
            {{ showPassword ? '◉' : '◎' }}
          </button>
        </div>
      </div>

      <div style="margin-bottom: 16px;">
        <label class="input-label">SNI</label>
        <input v-model="sni" class="input-field" />
      </div>

      <div style="display: flex; gap: 10px;">
        <button class="btn-primary" @click="saveConfig">Save</button>
        <button class="btn-secondary" @click="testConnection" :disabled="testing">
          {{ testing ? 'Testing...' : 'Test Connection' }}
        </button>
      </div>

      <div v-if="saveStatus" style="margin-top: 12px; font-size: 12px; color: var(--success);">
        {{ saveStatus }}
      </div>
      <div v-if="testResult" style="margin-top: 12px; font-size: 12px; color: var(--success);">
        {{ testResult }}
      </div>
    </div>

    <!-- VibeLink Import/Export -->
    <div class="card">
      <div class="card-title">VibeLink</div>
      <div style="display: flex; gap: 10px; margin-bottom: 10px;">
        <input v-model="vibeLink" class="input-field" placeholder="vibe://..." style="flex: 1;" />
        <button class="btn-secondary" @click="importVL">Import</button>
      </div>
      <button class="btn-secondary" @click="exportVL" style="font-size: 12px;">
        Export Current Config as VibeLink
      </button>
    </div>
  </div>
</template>
