<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppState } from '../store/appState'

const { t } = useI18n()
const state = useAppState()

const groupFilter = ref('')
const switchingKey = ref('')

const report = computed(() => state.matrixReport.value)

const filteredGroups = computed(() => {
  if (!report.value) return []
  const q = groupFilter.value.trim().toLowerCase()
  if (!q) return report.value.groups
  return report.value.groups.filter(g => g.name.toLowerCase().includes(q))
})

function delayBarWidth(ms: number): string {
  const pct = Math.min(100, Math.max(8, Math.round((ms / 300) * 100)))
  return pct + '%'
}

function delayColor(ms: number): string {
  if (ms <= 80) return 'var(--success)'
  if (ms <= 180) return 'var(--accent)'
  return 'var(--warning)'
}

function isSelectable(groupType: string): boolean {
  return groupType.toLowerCase() === 'selector'
}

async function handleSwitch(groupName: string, nodeName: string) {
  switchingKey.value = `${groupName}::${nodeName}`
  await state.switchNode(groupName, nodeName)
  switchingKey.value = ''
}

onMounted(() => {
  if (!state.matrixReport.value && state.companion.value?.controller_available && !state.matrixLoading.value) {
    state.runMatrix()
  }
})
</script>

<template>
  <div class="fade-enter matrix-page">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('matrix.title') }}</h1>
        <p class="page-subtitle">
          <template v-if="report">
            Core {{ report.core_version }} · {{ report.groups.length }} {{ t('matrix.groups_count') }}
          </template>
          <template v-else>
            {{ t('matrix.subtitle') }}
          </template>
        </p>
      </div>
      <div class="header-controls">
        <input
          v-model="groupFilter"
          class="input-field filter-input"
          :placeholder="t('matrix.filter_placeholder')"
        />
        <button
          class="btn-primary"
          :disabled="state.matrixLoading.value"
          @click="state.runMatrix('')"
        >
          {{ state.matrixLoading.value ? t('common.running') : '◈ ' + t('matrix.probe_all') }}
        </button>
      </div>
    </div>

    <!-- Error banner -->
    <div v-if="state.matrixError.value" class="banner fail">
      <span>✕</span>
      <span>{{ state.matrixError.value }}</span>
    </div>

    <!-- Automated Diagnostics -->
    <div v-if="report && report.diagnoses && report.diagnoses.length > 0" class="diag-stack">
      <div v-for="(d, idx) in report.diagnoses" :key="idx" class="banner warn">
        <span>!</span>
        <span>{{ d }}</span>
      </div>
    </div>

    <!-- Group Cards -->
    <div v-if="filteredGroups.length > 0" class="groups-stack">
      <div v-for="group in filteredGroups" :key="group.name" class="card group-card">
        <div class="card-header">
          <div class="group-title-wrap">
            <span class="group-name">{{ group.name }}</span>
            <span class="badge muted">{{ group.type }}</span>
            <span
              :class="[
                'badge',
                group.alive_nodes === 0 ? 'fail' : group.alive_nodes < group.total_nodes ? 'warn' : 'ok',
              ]"
            >
              {{ group.alive_nodes }}/{{ group.total_nodes }} {{ t('matrix.alive') }}
            </span>
          </div>
          <span class="group-active-hint">
            {{ t('matrix.active') }}: <strong>{{ group.active_now }}</strong>
          </span>
        </div>

        <div class="node-table">
          <div
            v-for="node in group.nodes"
            :key="node.name"
            :class="['node-row', { active: node.active, dead: !node.ok }]"
          >
            <div class="node-name-col">
              <span class="active-star">{{ node.active ? '★' : '·' }}</span>
              <span class="node-name">{{ node.name }}</span>
            </div>

            <span class="badge accent proto-badge">{{ node.protocol || node.type }}</span>

            <div class="latency-col">
              <template v-if="node.ok">
                <div class="latency-bar-track">
                  <div
                    class="latency-bar-fill"
                    :style="{ width: delayBarWidth(node.delay_ms), background: delayColor(node.delay_ms) }"
                  ></div>
                </div>
                <span class="mono latency-num" :style="{ color: delayColor(node.delay_ms) }">
                  {{ node.delay_ms }}ms
                </span>
              </template>
              <template v-else>
                <span class="badge fail">{{ t('matrix.timeout') }}</span>
                <span class="node-err mono">{{ node.error }}</span>
              </template>
            </div>

            <div class="action-col">
              <button
                v-if="isSelectable(group.type) && !node.active"
                class="btn-ghost"
                :disabled="switchingKey === `${group.name}::${node.name}`"
                @click="handleSwitch(group.name, node.name)"
              >
                {{ t('matrix.use') }}
              </button>
              <span v-else-if="node.active" class="badge ok">{{ t('matrix.in_use') }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="!state.matrixLoading.value" class="card empty-card">
      <p>{{ t('matrix.empty_hint') }}</p>
      <button class="btn-primary" style="margin-top: 12px;" @click="state.runMatrix('')">
        ◈ {{ t('matrix.probe_all') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.matrix-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.header-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-input {
  width: 190px;
}

.diag-stack,
.groups-stack {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.group-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.group-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-primary);
}

.group-active-hint {
  font-size: 11.5px;
  color: var(--text-muted);
}

.group-active-hint strong {
  color: var(--text-secondary);
}

.node-table {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.node-row {
  display: grid;
  grid-template-columns: minmax(200px, 1.5fr) 92px minmax(180px, 1.2fr) 78px;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: var(--radius-sm);
  background: var(--bg-input);
  border: 1px solid var(--border);
}

.node-row.active {
  border-color: var(--border-active);
  background: var(--accent-glow);
}

.node-row.dead {
  opacity: 0.78;
}

.node-name-col {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.active-star {
  color: var(--warning);
  font-size: 13px;
  width: 14px;
  text-align: center;
  flex-shrink: 0;
}

.node-name {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.proto-badge {
  justify-content: center;
}

.latency-col {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.latency-bar-track {
  flex: 1;
  height: 6px;
  border-radius: 999px;
  background: var(--bg-elevated);
  overflow: hidden;
}

.latency-bar-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.25s ease;
}

.latency-num {
  width: 50px;
  text-align: right;
  font-size: 11.5px;
  font-weight: 600;
  flex-shrink: 0;
}

.node-err {
  font-size: 10.5px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.action-col {
  display: flex;
  justify-content: flex-end;
}

.empty-card {
  text-align: center;
  padding: 40px 20px;
  color: var(--text-muted);
}
</style>
