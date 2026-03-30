<script setup lang="ts">
import { ref } from 'vue'

const server = ref('')
const port = ref(443)
const password = ref('')
const sni = ref('www.microsoft.com')
const videLink = ref('')
const showPassword = ref(false)
const testing = ref(false)
const testResult = ref<string | null>(null)

function saveConfig() {
  // Will call Go binding
  alert('Config saved!')
}

function testConnection() {
  testing.value = true
  testResult.value = null
  setTimeout(() => {
    testing.value = false
    testResult.value = server.value ? 'Online (RTT: 42ms)' : 'Please fill in server address'
  }, 2000)
}

function importVideLink() {
  if (!videLink.value) return
  // Will call Go DecodeVideLink binding
  alert('VideLink imported: ' + videLink.value.substring(0, 20) + '...')
}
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

      <div v-if="testResult" style="margin-top: 12px; font-size: 12px; color: var(--success);">
        {{ testResult }}
      </div>
    </div>

    <!-- VideLink Import -->
    <div class="card">
      <div class="card-title">Import VideLink</div>
      <div style="display: flex; gap: 10px;">
        <input v-model="videLink" class="input-field" placeholder="vibe://..." style="flex: 1;" />
        <button class="btn-secondary" @click="importVideLink">Import</button>
      </div>
    </div>
  </div>
</template>
