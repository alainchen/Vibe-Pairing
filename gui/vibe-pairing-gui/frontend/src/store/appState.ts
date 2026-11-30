import { ref, computed } from 'vue'
import { Events } from '@wailsio/runtime'
import {
  GetAppInfo,
  GetCompanionStatus,
  GetSettings,
  RunExitConsistencyAudit,
  RunMatrixProbe,
  RunSecurityAudit,
  SwitchControllerNode,
} from '../../bindings/github.com/alainchen/vibe-pairing/gui/app'
import type {
  ActivityEvent,
  AuditResult,
  CompanionStatus,
} from '../../bindings/github.com/alainchen/vibe-pairing/gui/models'
import type {
  ConsistencyReport,
  MatrixReport,
} from '../../bindings/github.com/alainchen/vibe-pairing/internal/probe/models'
import { useToast } from './toast'

const currentPage = ref('dashboard')
const appVersion = ref('dev')
const goVersion = ref('')
const theme = ref<'dark' | 'light'>('dark')

const companion = ref<CompanionStatus | null>(null)
const companionLoading = ref(false)

const matrixReport = ref<MatrixReport | null>(null)
const matrixLoading = ref(false)
const matrixError = ref('')

const consistencyReport = ref<ConsistencyReport | null>(null)
const localAudit = ref<AuditResult | null>(null)
const auditLoading = ref(false)
const auditError = ref('')

const activities = ref<ActivityEvent[]>([])

let initialized = false
let pollTimer: ReturnType<typeof setInterval> | null = null
const unlisteners: Array<() => void> = []

function nowTime(): string {
  return new Date().toLocaleTimeString('en-GB')
}

function pushLog(category: string, level: string, message: string) {
  activities.value.unshift({
    time: nowTime(),
    category,
    level,
    message,
  })
  if (activities.value.length > 300) {
    activities.value = activities.value.slice(0, 300)
  }
}

function clearLogs() {
  activities.value = []
}

function applyTheme(next: string) {
  const normalized: 'dark' | 'light' = next === 'light' ? 'light' : 'dark'
  theme.value = normalized
  document.documentElement.setAttribute('data-theme', normalized)
}

function navigate(page: string) {
  currentPage.value = page
}

async function refreshCompanion() {
  companionLoading.value = true
  try {
    companion.value = await GetCompanionStatus()
  } catch (e: any) {
    pushLog('CONTROLLER', 'error', `Status check failed: ${e?.message || e}`)
  } finally {
    companionLoading.value = false
  }
}

async function runMatrix(groupFilter = '') {
  const toast = useToast()
  matrixLoading.value = true
  matrixError.value = ''
  try {
    const res = await RunMatrixProbe(groupFilter)
    if (res.error) {
      matrixError.value = res.error
      toast.error(res.error)
    } else if (res.report) {
      matrixReport.value = res.report
      if (res.report.diagnoses && res.report.diagnoses.length > 0) {
        toast.warn(`Matrix scan: ${res.report.diagnoses.length} diagnostic alert(s)`)
      } else {
        toast.success('All probed relay paths are healthy')
      }
      await refreshCompanion()
    }
  } catch (e: any) {
    matrixError.value = e?.message || String(e)
    toast.error(matrixError.value)
  } finally {
    matrixLoading.value = false
  }
}

async function switchNode(groupName: string, proxyName: string): Promise<boolean> {
  const toast = useToast()
  try {
    const err = await SwitchControllerNode(groupName, proxyName)
    if (err) {
      toast.error(err)
      return false
    }
    toast.success(`${groupName} → ${proxyName}`)
    // Update local matrix state immediately for snappy UX
    if (matrixReport.value) {
      for (const g of matrixReport.value.groups) {
        if (g.name === groupName) {
          g.active_now = proxyName
          g.active_leaf = proxyName
          for (const n of g.nodes) {
            n.active = n.name === proxyName
          }
        }
      }
    }
    await refreshCompanion()
    return true
  } catch (e: any) {
    toast.error(e?.message || String(e))
    return false
  }
}

async function runFullAudit() {
  const toast = useToast()
  auditLoading.value = true
  auditError.value = ''
  try {
    const [exitRes, secRes] = await Promise.all([
      RunExitConsistencyAudit(),
      RunSecurityAudit(),
    ])
    localAudit.value = secRes
    if (exitRes.error) {
      auditError.value = exitRes.error
      toast.error(exitRes.error)
    } else if (exitRes.report) {
      consistencyReport.value = exitRes.report
      if (exitRes.report.ready) {
        toast.success('Exit consistency audit PASSED')
      } else {
        toast.warn(`Audit finished with ${exitRes.report.warnings?.length || 1} warning(s)`)
      }
    }
  } catch (e: any) {
    auditError.value = e?.message || String(e)
    toast.error(auditError.value)
  } finally {
    auditLoading.value = false
  }
}

async function bootstrap(setLocale: (loc: string) => void) {
  if (initialized) return
  initialized = true

  pushLog('SYSTEM', 'info', 'Vibe-Pairing initialized')

  try {
    const settings = await GetSettings()
    if (settings.language) setLocale(settings.language)
    applyTheme(settings.theme || 'dark')
  } catch {}

  try {
    const info = await GetAppInfo()
    if (info?.version) appVersion.value = info.version
    if (info?.go) goVersion.value = info.go
  } catch {}

  await refreshCompanion()

  // Subscribe to backend events
  unlisteners.push(
    Events.On('activity_event', (event: any) => {
      const payload = event?.data?.[0] as ActivityEvent | undefined
      if (payload && payload.message) {
        activities.value.unshift(payload)
        if (activities.value.length > 300) {
          activities.value = activities.value.slice(0, 300)
        }
      }
    }),
    Events.On('tunnel_status_update', () => {
      refreshCompanion()
    }),
    Events.On('tunnel_log', (event: any) => {
      const raw = (event?.data?.[0] as string) || ''
      // eslint-disable-next-line no-control-regex
      const clean = raw.replace(/\x1b\[[0-9;]*[a-zA-Z]/g, '').replace(/[\x00-\x08\x0b\x0c\x0e-\x1f\x7f]/g, '')
      for (const line of clean.split('\n')) {
        const trimmed = line.trim()
        if (trimmed.length >= 2) {
          pushLog('TUNNEL', 'info', trimmed)
        }
      }
    }),
  )

  pollTimer = setInterval(() => {
    refreshCompanion()
  }, 15000)
}

function teardown() {
  for (const fn of unlisteners) fn()
  unlisteners.length = 0
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
  initialized = false
}

// Derived computed status across all pages
const isOnline = computed(() => {
  return Boolean(
    companion.value?.controller_available ||
    companion.value?.standalone_state === 'running',
  )
})

const matrixAlertCount = computed(() => matrixReport.value?.diagnoses?.length || 0)

export function useAppState() {
  return {
    currentPage,
    appVersion,
    goVersion,
    theme,
    companion,
    companionLoading,
    matrixReport,
    matrixLoading,
    matrixError,
    consistencyReport,
    localAudit,
    auditLoading,
    auditError,
    activities,
    isOnline,
    matrixAlertCount,
    applyTheme,
    navigate,
    pushLog,
    clearLogs,
    refreshCompanion,
    runMatrix,
    switchNode,
    runFullAudit,
    bootstrap,
    teardown,
  }
}
