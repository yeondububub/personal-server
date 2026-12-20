<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  Archive,
  Bell,
  CalendarClock,
  Check,
  Clock,
  Copy,
  Globe,
  History,
  Image as ImageIcon,
  Info,
  LogOut,
  MonitorSmartphone,
  Network,
  RefreshCw,
  RotateCcw,
  Save,
  Server,
  Shield,
  ShieldCheck,
  ShieldOff,
  Trash2,
  Upload,
  Users,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useSettingsStore } from '../../stores/settings'
import type {
  ClockFormat,
  LoginHistoryEntry,
  SessionInfo,
  SystemInfo,
  TotpSetupData,
  WallpaperPreset,
} from '../../types/api'
import { formatBytes, formatDuration } from '../../utils/format'
import DsmWallpaper from '../../components/desktop/DsmWallpaper.vue'
import FirewallPanel from './FirewallPanel.vue'
import NetworkPanel from './NetworkPanel.vue'
import ServicesPanel from './ServicesPanel.vue'
import UsersPanel from './UsersPanel.vue'
import SchedulerPanel from './SchedulerPanel.vue'
import BackupPanel from './BackupPanel.vue'
import NotificationPanel from './NotificationPanel.vue'

type SettingsSection =
  | 'info'
  | 'services'
  | 'network'
  | 'firewall'
  | 'users'
  | 'notifications'
  | 'scheduler'
  | 'backup'
  | 'branding'
  | 'wallpaper'
  | 'clock'
  | 'sessions'
  | 'history'
  | 'totp'

const authStore = useAuthStore()
const settingsStore = useSettingsStore()

const activeSection = ref<SettingsSection>('info')
const systemInfo = ref<SystemInfo | null>(null)
const systemInfoLoading = ref(false)
const mediaCache = ref<{ readonly thumbFiles: number; readonly thumbBytes: number; readonly hlsBytes: number } | null>(null)
const clearingCache = ref(false)
const siteTitleInput = ref(settingsStore.siteTitle)
const busy = ref(false)
const statusMessage = ref('')
const errorMessage = ref('')

const sessions = ref<readonly SessionInfo[]>([])
const sessionsLoading = ref(false)
const loginHistory = ref<readonly LoginHistoryEntry[]>([])
const historyLoading = ref(false)

const totpEnabled = ref(false)
const totpLoading = ref(false)
const totpSetup = ref<TotpSetupData | null>(null)
const totpVerifyCode = ref('')
const totpDisablePassword = ref('')
const totpDisableOpen = ref(false)

const faviconInputRef = ref<HTMLInputElement | null>(null)
const wallpaperInputRef = ref<HTMLInputElement | null>(null)

const WALLPAPER_PRESETS: readonly { readonly id: WallpaperPreset; readonly label: string; readonly desc: string }[] = [
  { id: 'ocean', label: 'DSM 7 캐니언', desc: '기본 앤텔로프 캐니언 테마' },
  { id: 'mist', label: '노르딕 미스트', desc: '부드러운 청록색 데이라이트' },
  { id: 'slate', label: '딥 슬레이트', desc: '차분한 다크 네이비' },
]

watch(
  () => settingsStore.siteTitle,
  (next) => {
    siteTitleInput.value = next
  },
)

function formatDatePrefix(): string {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

const clockPreview24 = computed(() => {
  const timeStr = new Date().toLocaleTimeString('ko-KR', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
  return `${formatDatePrefix()} ${timeStr}`
})

const clockPreview12 = computed(() => {
  const timeStr = new Date().toLocaleTimeString('ko-KR', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: true,
  })
  return `${formatDatePrefix()} ${timeStr}`
})

function showSuccess(msg: string): void {
  errorMessage.value = ''
  statusMessage.value = msg
  setTimeout(() => {
    if (statusMessage.value === msg) {
      statusMessage.value = ''
    }
  }, 2600)
}

async function handleSaveTitle(): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.save({ siteTitle: siteTitleInput.value.trim() || 'Personal Server' })
    showSuccess('브라우저 탭 이름이 저장되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '탭 이름 저장에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleFaviconPicked(ev: Event): Promise<void> {
  if (!(ev.target instanceof HTMLInputElement)) return
  const file = ev.target.files?.[0]
  ev.target.value = ''
  if (!file || busy.value) return

  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.uploadFavicon(file)
    showSuccess('파비콘이 변경되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '파비콘 업로드에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleResetFavicon(): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.resetFavicon()
    showSuccess('기본 파비콘으로 복원되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '파비콘 복원에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleSelectPreset(preset: WallpaperPreset): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.save({ wallpaperMode: 'preset', wallpaperPreset: preset })
    showSuccess('배경화면 테마가 적용되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '배경화면 변경에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleUseCustomWallpaper(): Promise<void> {
  if (busy.value || !settingsStore.hasCustomWallpaper) return
  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.save({ wallpaperMode: 'custom' })
    showSuccess('업로드한 배경화면이 적용되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '배경화면 변경에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleWallpaperPicked(ev: Event): Promise<void> {
  if (!(ev.target instanceof HTMLInputElement)) return
  const file = ev.target.files?.[0]
  ev.target.value = ''
  if (!file || busy.value) return

  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.uploadWallpaper(file)
    showSuccess('새 배경화면이 업로드되어 적용되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '배경화면 업로드에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleDeleteWallpaper(): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.resetWallpaper()
    showSuccess('사용자 배경화면이 삭제되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '배경화면 삭제에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleSelectClockFormat(format: ClockFormat): Promise<void> {
  if (busy.value || settingsStore.clockFormat === format) return
  busy.value = true
  errorMessage.value = ''
  try {
    await settingsStore.save({ clockFormat: format })
    showSuccess(format === '12h' ? '12시간제로 변경되었습니다.' : '24시간제로 변경되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '시간 형식 변경에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

function formatUnixDateTime(unixSec: number): string {
  if (!unixSec) return '-'
  const d = new Date(unixSec * 1000)
  const y = d.getFullYear()
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  const ss = String(d.getSeconds()).padStart(2, '0')
  return `${y}-${mo}-${day} ${hh}:${mm}:${ss}`
}

const qrDataUrl = computed<string>(() => {
  if (!totpSetup.value?.qrSvg) return ''
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(totpSetup.value.qrSvg)}`
})

async function loadSessions(): Promise<void> {
  sessionsLoading.value = true
  errorMessage.value = ''
  try {
    sessions.value = await api.fetchSessions()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '활성 세션 목록을 불러오지 못했습니다.'
  } finally {
    sessionsLoading.value = false
  }
}

async function handleRevokeSession(session: SessionInfo): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    const res = await api.revokeSession(session.id)
    if (res.revokedSelf) {
      await authStore.refreshSession()
      return
    }
    await loadSessions()
    showSuccess('선택한 세션을 종료했습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '세션 종료에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleRevokeOtherSessions(): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    const res = await api.revokeOtherSessions()
    await loadSessions()
    showSuccess(
      res.revokedCount > 0
        ? `현재 세션 외 ${res.revokedCount}개 세션을 모두 종료했습니다.`
        : '종료할 다른 활성 세션이 없습니다.',
    )
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '다른 세션 종료에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function loadLoginHistory(): Promise<void> {
  historyLoading.value = true
  errorMessage.value = ''
  try {
    loginHistory.value = await api.fetchLoginHistory()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '로그인 이력을 불러오지 못했습니다.'
  } finally {
    historyLoading.value = false
  }
}

async function loadTotpStatus(): Promise<void> {
  totpLoading.value = true
  errorMessage.value = ''
  try {
    totpEnabled.value = await api.fetchTotpStatus()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '2단계 인증 상태를 불러오지 못했습니다.'
  } finally {
    totpLoading.value = false
  }
}

async function handleStartTotpSetup(): Promise<void> {
  if (busy.value) return
  busy.value = true
  errorMessage.value = ''
  try {
    totpSetup.value = await api.setupTotp()
    totpVerifyCode.value = ''
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '2단계 인증 설정을 시작하지 못했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleCopyTotpSecret(): Promise<void> {
  if (!totpSetup.value?.secret) return
  try {
    await navigator.clipboard.writeText(totpSetup.value.secret)
    showSuccess('시크릿 키가 클립보드에 복사되었습니다.')
  } catch {
    errorMessage.value = '클립보드 복사에 실패했습니다.'
  }
}

async function handleEnableTotp(): Promise<void> {
  if (busy.value) return
  if (totpVerifyCode.value.trim().length < 6) {
    errorMessage.value = '인증 앱의 6자리 코드를 입력하세요.'
    return
  }
  busy.value = true
  errorMessage.value = ''
  try {
    totpEnabled.value = await api.enableTotp(totpVerifyCode.value.trim())
    totpSetup.value = null
    totpVerifyCode.value = ''
    showSuccess('2단계 인증(TOTP)이 활성화되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '2단계 인증 활성화에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleDisableTotp(): Promise<void> {
  if (busy.value) return
  if (!totpDisablePassword.value) {
    errorMessage.value = '현재 비밀번호를 입력하세요.'
    return
  }
  busy.value = true
  errorMessage.value = ''
  try {
    totpEnabled.value = await api.disableTotp(totpDisablePassword.value)
    totpDisablePassword.value = ''
    totpDisableOpen.value = false
    showSuccess('2단계 인증(TOTP)이 해제되었습니다.')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '2단계 인증 해제에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function loadSystemInfo(): Promise<void> {
  systemInfoLoading.value = true
  errorMessage.value = ''
  try {
    systemInfo.value = await api.fetchSystemInfo()
    if (authStore.isAdmin) {
      try {
        mediaCache.value = await api.fetchMediaCacheStats()
      } catch {
        mediaCache.value = null
      }
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '시스템 정보를 불러오지 못했습니다.'
  } finally {
    systemInfoLoading.value = false
  }
}

async function handleClearThumbnailCache(): Promise<void> {
  if (clearingCache.value) return
  clearingCache.value = true
  errorMessage.value = ''
  try {
    const res = await api.clearThumbnailCache()
    mediaCache.value = await api.fetchMediaCacheStats()
    showSuccess(`썸네일 캐시 ${res.deletedFiles}개(${formatBytes(res.freedBytes)})를 정리했습니다.`)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '썸네일 캐시 정리에 실패했습니다.'
  } finally {
    clearingCache.value = false
  }
}

watch(
  activeSection,
  (next) => {
    errorMessage.value = ''
    if (next === 'info') {
      void loadSystemInfo()
    } else if (next === 'sessions') {
      void loadSessions()
    } else if (next === 'history') {
      void loadLoginHistory()
    } else if (next === 'totp') {
      void loadTotpStatus()
    }
  },
  { immediate: true },
)
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-[#f6f8fa] text-[12px] text-[#333f4d] sm:flex-row">
    <aside class="flex w-full shrink-0 flex-row items-center gap-1 overflow-x-auto border-b border-[#e5e9ef] bg-white p-2 sm:w-48 sm:flex-col sm:items-stretch sm:gap-0 sm:overflow-y-auto sm:border-r sm:border-b-0 sm:p-2.5">
      <div class="mb-1.5 hidden px-2.5 pt-1 text-[11px] font-semibold text-[#7f8c9a] sm:block">시스템</div>
      <nav class="flex shrink-0 flex-row gap-1 sm:flex-col sm:gap-0 sm:space-y-0.5">
        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'info'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'info'"
        >
          <Info class="h-4 w-4 shrink-0" />
          <span class="truncate">정보 센터</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'services'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'services'"
        >
          <Server class="h-4 w-4 shrink-0" />
          <span class="truncate">시스템 서비스</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'network'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'network'"
        >
          <Network class="h-4 w-4 shrink-0" />
          <span class="truncate">네트워크</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'firewall'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'firewall'"
        >
          <Shield class="h-4 w-4 shrink-0" />
          <span class="truncate">방화벽 (UFW)</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'users'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'users'"
        >
          <Users class="h-4 w-4 shrink-0" />
          <span class="truncate">사용자 및 권한</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'notifications'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'notifications'"
        >
          <Bell class="h-4 w-4 shrink-0" />
          <span class="truncate">알림 (푸시 웹훅)</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'scheduler'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'scheduler'"
        >
          <CalendarClock class="h-4 w-4 shrink-0" />
          <span class="truncate">작업 스케줄러</span>
        </button>

        <button
          v-if="authStore.isAdmin"
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'backup'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'backup'"
        >
          <Archive class="h-4 w-4 shrink-0" />
          <span class="truncate">백업 및 복원</span>
        </button>
      </nav>

      <div v-if="authStore.isAdmin" class="mt-4 mb-1.5 hidden px-2.5 pt-1 text-[11px] font-semibold text-[#7f8c9a] sm:block">개인화 및 표시</div>
      <nav v-if="authStore.isAdmin" class="flex shrink-0 flex-row gap-1 sm:flex-col sm:gap-0 sm:space-y-0.5">
        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'branding'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'branding'"
        >
          <Globe class="h-4 w-4 shrink-0" />
          <span class="truncate">탭 이름 · 파비콘</span>
        </button>

        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'wallpaper'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'wallpaper'"
        >
          <ImageIcon class="h-4 w-4 shrink-0" />
          <span class="truncate">배경화면</span>
        </button>

        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'clock'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'clock'"
        >
          <Clock class="h-4 w-4 shrink-0" />
          <span class="truncate">시계 형식</span>
        </button>
      </nav>

      <div class="mt-4 mb-1.5 hidden px-2.5 pt-1 text-[11px] font-semibold text-[#7f8c9a] sm:block">보안 및 세션</div>
      <nav class="flex shrink-0 flex-row gap-1 sm:flex-col sm:gap-0 sm:space-y-0.5">
        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'sessions'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'sessions'"
        >
          <MonitorSmartphone class="h-4 w-4 shrink-0" />
          <span class="truncate">활성 세션</span>
        </button>

        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'history'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'history'"
        >
          <History class="h-4 w-4 shrink-0" />
          <span class="truncate">로그인 이력</span>
        </button>

        <button
          type="button"
          class="flex shrink-0 cursor-pointer items-center gap-2 whitespace-nowrap rounded-[4px] px-2.5 py-2 text-left text-[12px] transition sm:w-full"
          :class="
            activeSection === 'totp'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeSection = 'totp'"
        >
          <ShieldCheck class="h-4 w-4 shrink-0" />
          <span class="truncate">2단계 인증 (2FA)</span>
        </button>
      </nav>
    </aside>

    <div class="min-w-0 flex-1 overflow-y-auto p-4">
      <div
        v-if="errorMessage"
        class="mb-3 rounded-[4px] border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[12px] font-medium text-[#be123c]"
      >
        {{ errorMessage }}
      </div>
      <div
        v-if="statusMessage"
        class="mb-3 flex items-center gap-1.5 rounded-[4px] border border-[#bbf7d0] bg-[#f0fdf4] px-3 py-2 text-[12px] font-medium text-[#15803d]"
      >
        <Check class="h-3.5 w-3.5 shrink-0" />
        <span>{{ statusMessage }}</span>
      </div>

      <ServicesPanel v-if="activeSection === 'services'" />
      <NetworkPanel v-else-if="activeSection === 'network'" />
      <FirewallPanel v-else-if="activeSection === 'firewall'" />
      <UsersPanel v-else-if="activeSection === 'users'" />
      <NotificationPanel v-else-if="activeSection === 'notifications'" />
      <SchedulerPanel v-else-if="activeSection === 'scheduler'" />
      <BackupPanel v-else-if="activeSection === 'backup'" />

      <div v-else-if="activeSection === 'info'" class="space-y-4">
        <section class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs">
          <div class="flex items-center justify-between border-b border-dashed border-[#dce2ea] pb-2.5">
            <div class="flex items-center gap-2">
              <Server class="h-4 w-4 text-[#0086e5]" />
              <h3 class="text-[13.5px] font-semibold text-[#0086e5]">일반 시스템 정보</h3>
            </div>
            <button type="button" class="dsm-btn" :disabled="systemInfoLoading" @click="loadSystemInfo">
              <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': systemInfoLoading }" />
              <span>새로고침</span>
            </button>
          </div>

          <div v-if="systemInfoLoading && !systemInfo" class="py-10 text-center text-[#7f8c9a]">
            시스템 정보를 불러오는 중...
          </div>

          <div v-else-if="systemInfo" class="mt-3 grid grid-cols-1 gap-x-6 gap-y-2.5 text-[12px] sm:grid-cols-2">
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">서버 이름</span>
              <span class="font-mono font-semibold text-[#1f2937]">{{ systemInfo.hostname || '-' }}</span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">운영체제</span>
              <span class="font-mono text-[#1f2937]">
                {{ systemInfo.platform }} {{ systemInfo.platformVersion }} ({{ systemInfo.arch }})
              </span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">커널 버전</span>
              <span class="truncate font-mono text-[#1f2937]">{{ systemInfo.kernelVersion || '-' }}</span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">CPU</span>
              <span class="truncate font-mono text-[#1f2937]">
                {{ systemInfo.cpuModel || `${systemInfo.cpuCores}코어` }} ({{ systemInfo.cpuCores }}코어)
              </span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">메모리</span>
              <span class="font-mono tabular-nums text-[#1f2937]">
                {{ formatBytes(systemInfo.memUsedBytes) }} / {{ formatBytes(systemInfo.memTotalBytes) }}
              </span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">시스템 가동 시간</span>
              <span class="font-mono tabular-nums text-[#1f2937]">{{ formatDuration(systemInfo.uptimeSeconds) }}</span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">Tailscale IP</span>
              <span class="font-mono font-semibold text-[#0086e5]">{{ systemInfo.tailscaleIp || '미연결' }}</span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">리스너 주소</span>
              <span class="font-mono text-[#1f2937]">{{ systemInfo.publicAddr }}</span>
            </div>
          </div>
        </section>

        <section
          v-if="authStore.isAdmin && mediaCache"
          class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs"
        >
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-dashed border-[#dce2ea] pb-2.5">
            <div class="flex items-center gap-2">
              <ImageIcon class="h-4 w-4 text-[#0086e5]" />
              <h3 class="text-[13.5px] font-semibold text-[#0086e5]">미디어 캐시 관리</h3>
            </div>
            <button
              type="button"
              class="dsm-btn"
              :disabled="clearingCache || mediaCache.thumbFiles === 0"
              @click="handleClearThumbnailCache"
            >
              <Trash2 class="h-3.5 w-3.5 text-[#d9304f]" />
              <span>{{ clearingCache ? '정리 중...' : '썸네일 캐시 비우기' }}</span>
            </button>
          </div>
          <div class="mt-3 grid grid-cols-1 gap-x-6 gap-y-2 text-[12px] sm:grid-cols-2">
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">썸네일 캐시 (30일 자동 정리)</span>
              <span class="font-mono tabular-nums text-[#1f2937]">
                {{ mediaCache.thumbFiles }}개 · {{ formatBytes(mediaCache.thumbBytes) }}
              </span>
            </div>
            <div class="flex justify-between gap-2 border-b border-[#f1f5f9] pb-1.5">
              <span class="text-[#5a6776]">HLS 스트리밍 임시 캐시</span>
              <span class="font-mono tabular-nums text-[#1f2937]">
                {{ formatBytes(mediaCache.hlsBytes) }}
              </span>
            </div>
          </div>
        </section>

        <section v-if="systemInfo" class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs">
          <div class="flex items-center gap-2 border-b border-dashed border-[#dce2ea] pb-2.5">
            <Network class="h-4 w-4 text-[#0086e5]" />
            <h3 class="text-[13.5px] font-semibold text-[#0086e5]">네트워크 인터페이스</h3>
          </div>

          <div v-if="systemInfo.interfaces.length === 0" class="py-6 text-center text-[#7f8c9a]">
            감지된 네트워크 인터페이스가 없습니다.
          </div>
          <div v-else class="mt-3 overflow-x-auto">
            <table class="w-full border-collapse text-left text-[11.5px]">
              <thead>
                <tr class="border-b border-[#e5e9ef] text-[#5a6776]">
                  <th class="px-2.5 py-1.5 font-medium">인터페이스</th>
                  <th class="px-2.5 py-1.5 font-medium">IPv4 주소</th>
                  <th class="px-2.5 py-1.5 font-medium">MAC</th>
                  <th class="px-2.5 py-1.5 font-medium">상태</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[#f1f5f9]">
                <tr v-for="iface in systemInfo.interfaces" :key="iface.name">
                  <td class="px-2.5 py-2 font-mono font-semibold text-[#1f2937]">
                    {{ iface.name }}
                    <span
                      v-if="iface.isTailscale"
                      class="ml-1 rounded bg-[#e7f3ff] px-1.5 py-0.5 text-[10px] font-semibold text-[#0086e5]"
                    >
                      Tailscale
                    </span>
                  </td>
                  <td class="px-2.5 py-2 font-mono text-[#333f4d]">{{ iface.ipv4.join(', ') }}</td>
                  <td class="px-2.5 py-2 font-mono text-[#7f8c9a]">{{ iface.mac || '-' }}</td>
                  <td class="px-2.5 py-2">
                    <span
                      class="rounded-[3px] px-1.5 py-0.5 text-[10.5px] font-semibold"
                      :class="iface.up ? 'bg-[#dcfce7] text-[#15803d]' : 'bg-[#f1f5f9] text-[#64748b]'"
                    >
                      {{ iface.up ? '연결됨' : '비활성' }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>

      <div v-else-if="activeSection === 'branding'" class="space-y-4">
        <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
          <h3 class="text-[13px] font-semibold text-[#1e293b]">브라우저 탭 이름</h3>
          <p class="mt-0.5 text-[11.5px] text-[#64748b]">
            크롬 브라우저 탭과 로그인 화면 제목에 표시되는 서버 이름입니다.
          </p>

          <form class="mt-3 flex flex-nowrap items-center gap-2" @submit.prevent="handleSaveTitle">
            <input
              v-model="siteTitleInput"
              type="text"
              maxlength="60"
              placeholder="Personal Server"
              class="dsm-input max-w-sm flex-1"
            />
            <button type="submit" class="dsm-btn dsm-btn-primary shrink-0" :disabled="busy">
              <Save class="h-3.5 w-3.5" />
              <span>저장</span>
            </button>
          </form>

          <div class="mt-3 inline-flex items-center gap-2 rounded-t-[6px] border border-[#dce2ea] bg-[#f8fafc] px-3 py-1.5 text-[11.5px] text-[#334155]">
            <img
              v-if="settingsStore.customFaviconUrl"
              :src="settingsStore.customFaviconUrl"
              alt=""
              class="h-3.5 w-3.5 rounded-[2px] object-contain"
            />
            <Globe v-else class="h-3.5 w-3.5 text-[#0572ec]" />
            <span class="max-w-[200px] truncate font-medium">{{ siteTitleInput.trim() || 'Personal Server' }}</span>
          </div>
        </section>

        <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
          <h3 class="text-[13px] font-semibold text-[#1e293b]">파비콘 (Favicon)</h3>
          <p class="mt-0.5 text-[11.5px] text-[#64748b]">
            브라우저 탭 왼쪽에 표시되는 아이콘을 직접 업로드할 수 있습니다. (.ico, .png, .svg, .jpg, .webp / 최대 2MB)
          </p>

          <input
            ref="faviconInputRef"
            type="file"
            accept=".ico,.png,.svg,.jpg,.jpeg,.webp,image/*"
            class="hidden"
            @change="handleFaviconPicked"
          />

          <div class="mt-3 flex flex-nowrap items-center gap-3">
            <div class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-[6px] border border-[#dce2ea] bg-[#f8fafc]">
              <img
                v-if="settingsStore.customFaviconUrl"
                :src="settingsStore.customFaviconUrl"
                alt="현재 파비콘"
                class="h-8 w-8 object-contain"
              />
              <Globe v-else class="h-6 w-6 text-[#0572ec]" />
            </div>

            <div class="flex flex-nowrap items-center gap-2">
              <button
                type="button"
                class="dsm-btn dsm-btn-primary"
                :disabled="busy"
                @click="faviconInputRef?.click()"
              >
                <Upload class="h-3.5 w-3.5" />
                <span>파비콘 업로드</span>
              </button>

              <button
                v-if="settingsStore.hasCustomFavicon"
                type="button"
                class="dsm-btn"
                :disabled="busy"
                @click="handleResetFavicon"
              >
                <RotateCcw class="h-3.5 w-3.5" />
                <span>기본값 복원</span>
              </button>
            </div>
          </div>
        </section>
      </div>

      <div v-else-if="activeSection === 'wallpaper'" class="space-y-4">
        <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
          <h3 class="text-[13px] font-semibold text-[#1e293b]">기본 배경화면 테마</h3>
          <p class="mt-0.5 text-[11.5px] text-[#64748b]">
            로그인 화면과 바탕화면에 즉시 반영됩니다.
          </p>

          <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
            <button
              v-for="preset in WALLPAPER_PRESETS"
              :key="preset.id"
              type="button"
              class="group flex cursor-pointer flex-col overflow-hidden rounded-[6px] border text-left transition"
              :class="
                settingsStore.wallpaperMode === 'preset' && settingsStore.wallpaperPreset === preset.id
                  ? 'border-[#0572ec] ring-2 ring-[#0572ec]/25'
                  : 'border-[#dce2ea] hover:border-[#94a3b8]'
              "
              :disabled="busy"
              @click="handleSelectPreset(preset.id)"
            >
              <div class="relative h-24 w-full overflow-hidden">
                <DsmWallpaper :theme="preset.id" />
                <span
                  v-if="settingsStore.wallpaperMode === 'preset' && settingsStore.wallpaperPreset === preset.id"
                  class="absolute top-2 right-2 flex h-5 w-5 items-center justify-center rounded-full bg-[#0572ec] text-white shadow"
                >
                  <Check class="h-3 w-3" />
                </span>
              </div>
              <div class="bg-white px-2.5 py-2">
                <div class="text-[12px] font-semibold text-[#1e293b]">{{ preset.label }}</div>
                <div class="text-[10.5px] text-[#64748b]">{{ preset.desc }}</div>
              </div>
            </button>
          </div>
        </section>

        <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
          <div class="flex flex-nowrap items-center justify-between gap-2">
            <div>
              <h3 class="text-[13px] font-semibold text-[#1e293b]">사용자 지정 배경화면</h3>
              <p class="mt-0.5 text-[11.5px] text-[#64748b]">
                원하는 이미지를 업로드해 배경화면으로 사용합니다. (.jpg, .png, .webp / 최대 15MB)
              </p>
            </div>

            <input
              ref="wallpaperInputRef"
              type="file"
              accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp"
              class="hidden"
              @change="handleWallpaperPicked"
            />

            <button
              type="button"
              class="dsm-btn dsm-btn-primary shrink-0"
              :disabled="busy"
              @click="wallpaperInputRef?.click()"
            >
              <Upload class="h-3.5 w-3.5" />
              <span>이미지 업로드</span>
            </button>
          </div>

          <div
            v-if="settingsStore.customWallpaperUrl"
            class="mt-3 flex flex-col gap-2.5 sm:flex-row sm:items-center"
          >
            <div
              class="relative h-28 w-48 shrink-0 overflow-hidden rounded-[6px] border"
              :class="
                settingsStore.wallpaperMode === 'custom'
                  ? 'border-[#0572ec] ring-2 ring-[#0572ec]/25'
                  : 'border-[#dce2ea]'
              "
            >
              <img :src="settingsStore.customWallpaperUrl" alt="사용자 배경화면" class="h-full w-full object-cover" />
              <span
                v-if="settingsStore.wallpaperMode === 'custom'"
                class="absolute top-2 right-2 flex h-5 w-5 items-center justify-center rounded-full bg-[#0572ec] text-white shadow"
              >
                <Check class="h-3 w-3" />
              </span>
            </div>

            <div class="flex flex-nowrap items-center gap-2">
              <button
                v-if="settingsStore.wallpaperMode !== 'custom'"
                type="button"
                class="dsm-btn"
                :disabled="busy"
                @click="handleUseCustomWallpaper"
              >
                <Check class="h-3.5 w-3.5 text-[#0572ec]" />
                <span>이 이미지 적용</span>
              </button>

              <button
                type="button"
                class="dsm-btn dsm-btn-danger"
                :disabled="busy"
                @click="handleDeleteWallpaper"
              >
                <Trash2 class="h-3.5 w-3.5" />
                <span>삭제</span>
              </button>
            </div>
          </div>
        </section>
      </div>

      <div v-else-if="activeSection === 'clock'" class="space-y-4">
        <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
          <h3 class="text-[13px] font-semibold text-[#1e293b]">상단 바 시계 표시 형식</h3>
          <p class="mt-0.5 text-[11.5px] text-[#64748b]">
            바탕화면 상단 메뉴바 오른쪽 시계의 표기 방식을 선택합니다.
          </p>

          <div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
            <button
              type="button"
              class="flex cursor-pointer items-center justify-between rounded-[6px] border px-4 py-3 text-left transition"
              :class="
                settingsStore.clockFormat === '24h'
                  ? 'border-[#0572ec] bg-[#e6f0ff]/60 ring-2 ring-[#0572ec]/20'
                  : 'border-[#dce2ea] bg-white hover:bg-[#f8fafc]'
              "
              :disabled="busy"
              @click="handleSelectClockFormat('24h')"
            >
              <div>
                <div class="text-[12.5px] font-semibold text-[#1e293b]">24시간제</div>
                <div class="mt-0.5 font-mono text-[13px] tabular-nums text-[#475569]">{{ clockPreview24 }}</div>
              </div>
              <span
                v-if="settingsStore.clockFormat === '24h'"
                class="flex h-5 w-5 items-center justify-center rounded-full bg-[#0572ec] text-white"
              >
                <Check class="h-3 w-3" />
              </span>
            </button>

            <button
              type="button"
              class="flex cursor-pointer items-center justify-between rounded-[6px] border px-4 py-3 text-left transition"
              :class="
                settingsStore.clockFormat === '12h'
                  ? 'border-[#0572ec] bg-[#e6f0ff]/60 ring-2 ring-[#0572ec]/20'
                  : 'border-[#dce2ea] bg-white hover:bg-[#f8fafc]'
              "
              :disabled="busy"
              @click="handleSelectClockFormat('12h')"
            >
              <div>
                <div class="text-[12.5px] font-semibold text-[#1e293b]">12시간제 (오전/오후)</div>
                <div class="mt-0.5 font-mono text-[13px] tabular-nums text-[#475569]">{{ clockPreview12 }}</div>
              </div>
              <span
                v-if="settingsStore.clockFormat === '12h'"
                class="flex h-5 w-5 items-center justify-center rounded-full bg-[#0572ec] text-white"
              >
                <Check class="h-3 w-3" />
              </span>
            </button>
          </div>
        </section>
      </div>

      <div v-else-if="activeSection === 'sessions'" class="space-y-4">
        <section class="rounded-[6px] border border-[#dce2ea] bg-white shadow-2xs">
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[#dce2ea] bg-[#f8fafc] px-4 py-3">
            <div>
              <h3 class="text-[13px] font-semibold text-[#1e293b]">활성 로그인 세션</h3>
              <p class="mt-0.5 text-[11.5px] text-[#64748b]">
                현재 계정에 로그인된 기기와 IP 목록입니다. 의심스러운 세션을 원격으로 종료할 수 있습니다.
              </p>
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="dsm-btn"
                :disabled="sessionsLoading || busy"
                @click="loadSessions"
              >
                <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': sessionsLoading }" />
                <span>새로고침</span>
              </button>
              <button
                type="button"
                class="dsm-btn dsm-btn-danger"
                :disabled="busy || sessions.length <= 1"
                @click="handleRevokeOtherSessions"
              >
                <LogOut class="h-3.5 w-3.5" />
                <span>현재 외 모두 종료</span>
              </button>
            </div>
          </div>

          <div v-if="sessionsLoading && sessions.length === 0" class="py-10 text-center text-[#64748b]">
            세션 목록을 불러오는 중...
          </div>
          <div v-else-if="sessions.length === 0" class="py-10 text-center text-[#64748b]">
            활성 세션이 없습니다.
          </div>
          <div v-else class="divide-y divide-[#eef2f6]">
            <div
              v-for="session in sessions"
              :key="session.id"
              class="flex flex-wrap items-center justify-between gap-3 px-4 py-3"
            >
              <div class="min-w-0 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-[12.5px] font-semibold text-[#1e293b]">{{ session.deviceLabel }}</span>
                  <span
                    v-if="session.isCurrent"
                    class="rounded-[3px] border border-[#bfdbfe] bg-[#eff6ff] px-1.5 py-0.5 text-[10.5px] font-semibold text-[#0058cc]"
                  >
                    현재 세션
                  </span>
                  <span
                    class="rounded-[3px] border border-[#dce2ea] bg-[#f8fafc] px-1.5 py-0.5 font-mono text-[10.5px] text-[#475569]"
                  >
                    {{ session.ipAddress || 'IP 없음' }}
                  </span>
                </div>
                <div class="flex flex-wrap items-center gap-3 text-[11px] tabular-nums text-[#64748b]">
                  <span>로그인 {{ formatUnixDateTime(session.createdAt) }}</span>
                  <span>최근 활동 {{ formatUnixDateTime(session.lastSeenAt) }}</span>
                  <span>만료 {{ formatUnixDateTime(session.expiresAt) }}</span>
                </div>
              </div>

              <button
                type="button"
                class="dsm-btn dsm-btn-danger shrink-0"
                :disabled="busy"
                @click="handleRevokeSession(session)"
              >
                <LogOut class="h-3.5 w-3.5" />
                <span>{{ session.isCurrent ? '로그아웃' : '종료' }}</span>
              </button>
            </div>
          </div>
        </section>
      </div>

      <div v-else-if="activeSection === 'history'" class="space-y-4">
        <section class="rounded-[6px] border border-[#dce2ea] bg-white shadow-2xs">
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[#dce2ea] bg-[#f8fafc] px-4 py-3">
            <div>
              <h3 class="text-[13px] font-semibold text-[#1e293b]">최근 로그인 이력</h3>
              <p class="mt-0.5 text-[11.5px] text-[#64748b]">
                최근 50건의 로그인 성공 및 실패 기록을 표시합니다.
              </p>
            </div>
            <button
              type="button"
              class="dsm-btn"
              :disabled="historyLoading"
              @click="loadLoginHistory"
            >
              <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': historyLoading }" />
              <span>새로고침</span>
            </button>
          </div>

          <div v-if="historyLoading && loginHistory.length === 0" class="py-10 text-center text-[#64748b]">
            로그인 이력을 불러오는 중...
          </div>
          <div v-else-if="loginHistory.length === 0" class="py-10 text-center text-[#64748b]">
            기록된 로그인 이력이 없습니다.
          </div>
          <div v-else class="overflow-x-auto">
            <table class="w-full border-collapse text-left text-[11.5px]">
              <thead>
                <tr class="border-b border-[#dce2ea] bg-[#f8fafc] text-[#475569]">
                  <th class="px-3.5 py-2 font-semibold whitespace-nowrap">시각</th>
                  <th class="px-3.5 py-2 font-semibold whitespace-nowrap">결과</th>
                  <th class="px-3.5 py-2 font-semibold whitespace-nowrap">계정</th>
                  <th class="px-3.5 py-2 font-semibold whitespace-nowrap">IP</th>
                  <th class="px-3.5 py-2 font-semibold whitespace-nowrap">기기</th>
                  <th class="px-3.5 py-2 font-semibold whitespace-nowrap">비고</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[#eef2f6]">
                <tr v-for="entry in loginHistory" :key="entry.id" class="hover:bg-[#f8fafc]">
                  <td class="px-3.5 py-2 font-mono tabular-nums whitespace-nowrap text-[#475569]">
                    {{ formatUnixDateTime(entry.createdAt) }}
                  </td>
                  <td class="px-3.5 py-2 whitespace-nowrap">
                    <span
                      class="inline-flex rounded-[3px] border px-1.5 py-0.5 text-[10.5px] font-semibold"
                      :class="
                        entry.success
                          ? 'border-[#bbf7d0] bg-[#f0fdf4] text-[#15803d]'
                          : 'border-[#fecdd3] bg-[#fff1f2] text-[#be123c]'
                      "
                    >
                      {{ entry.success ? '성공' : '실패' }}
                    </span>
                  </td>
                  <td class="px-3.5 py-2 font-medium whitespace-nowrap text-[#1e293b]">
                    {{ entry.username || '-' }}
                  </td>
                  <td class="px-3.5 py-2 font-mono whitespace-nowrap text-[#475569]">
                    {{ entry.ipAddress || '-' }}
                  </td>
                  <td class="px-3.5 py-2 whitespace-nowrap text-[#475569]">
                    {{ entry.deviceLabel }}
                  </td>
                  <td class="px-3.5 py-2 text-[#64748b]">
                    {{ entry.reason || '-' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </div>

      <div v-else class="space-y-4">
        <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-[13px] font-semibold text-[#1e293b]">2단계 인증 (TOTP)</h3>
              <p class="mt-0.5 text-[11.5px] text-[#64748b]">
                Google Authenticator, 1Password 등 OTP 앱의 6자리 코드를 로그인 시 추가로 요구합니다.
              </p>
            </div>
            <span
              class="inline-flex items-center gap-1 rounded-[3px] border px-2 py-0.5 text-[11px] font-semibold"
              :class="
                totpEnabled
                  ? 'border-[#bbf7d0] bg-[#f0fdf4] text-[#15803d]'
                  : 'border-[#dce2ea] bg-[#f8fafc] text-[#64748b]'
              "
            >
              <ShieldCheck v-if="totpEnabled" class="h-3.5 w-3.5" />
              <ShieldOff v-else class="h-3.5 w-3.5" />
              <span>{{ totpEnabled ? '활성화됨' : '미사용' }}</span>
            </span>
          </div>

          <div v-if="totpLoading" class="mt-4 text-[12px] text-[#64748b]">
            상태를 불러오는 중...
          </div>

          <div v-else-if="!totpEnabled && !totpSetup" class="mt-4">
            <button
              type="button"
              class="dsm-btn dsm-btn-primary"
              :disabled="busy"
              @click="handleStartTotpSetup"
            >
              <ShieldCheck class="h-3.5 w-3.5" />
              <span>2단계 인증 설정 시작</span>
            </button>
          </div>

          <div v-else-if="!totpEnabled && totpSetup" class="mt-4 space-y-4">
            <div class="flex flex-col gap-4 sm:flex-row sm:items-start">
              <div class="shrink-0 rounded-[6px] border border-[#dce2ea] bg-white p-2">
                <img
                  v-if="qrDataUrl"
                  :src="qrDataUrl"
                  alt="TOTP QR Code"
                  class="h-44 w-44"
                />
              </div>

              <div class="min-w-0 flex-1 space-y-3">
                <div class="text-[12px] text-[#334155]">
                  1. OTP 앱으로 왼쪽 QR 코드를 스캔하거나 아래 시크릿 키를 수동으로 입력하세요.
                </div>

                <div class="flex items-center gap-2">
                  <code class="flex-1 truncate rounded-[4px] border border-[#dce2ea] bg-[#f8fafc] px-2.5 py-1.5 font-mono text-[12px] text-[#1e293b]">
                    {{ totpSetup.secret }}
                  </code>
                  <button type="button" class="dsm-btn shrink-0" @click="handleCopyTotpSecret">
                    <Copy class="h-3.5 w-3.5" />
                    <span>복사</span>
                  </button>
                </div>

                <div class="text-[12px] text-[#334155]">
                  2. 앱에 생성된 6자리 인증 코드를 입력해 활성화하세요.
                </div>

                <form class="flex flex-wrap items-center gap-2" @submit.prevent="handleEnableTotp">
                  <input
                    v-model="totpVerifyCode"
                    type="text"
                    inputmode="numeric"
                    maxlength="8"
                    class="dsm-input w-40 font-mono text-center tracking-[0.2em]"
                    placeholder="000000"
                  />
                  <button type="submit" class="dsm-btn dsm-btn-primary" :disabled="busy">
                    <Check class="h-3.5 w-3.5" />
                    <span>활성화</span>
                  </button>
                  <button
                    type="button"
                    class="dsm-btn"
                    :disabled="busy"
                    @click="totpSetup = null"
                  >
                    <span>취소</span>
                  </button>
                </form>
              </div>
            </div>
          </div>

          <div v-else class="mt-4 space-y-3">
            <div class="rounded-[4px] border border-[#bbf7d0] bg-[#f0fdf4] px-3 py-2 text-[12px] text-[#15803d]">
              현재 계정에 2단계 인증이 적용되어 있습니다.
            </div>

            <div v-if="!totpDisableOpen">
              <button
                type="button"
                class="dsm-btn dsm-btn-danger"
                :disabled="busy"
                @click="totpDisableOpen = true"
              >
                <ShieldOff class="h-3.5 w-3.5" />
                <span>2단계 인증 해제</span>
              </button>
            </div>

            <form v-else class="flex flex-wrap items-center gap-2" @submit.prevent="handleDisableTotp">
              <input
                v-model="totpDisablePassword"
                type="password"
                autocomplete="current-password"
                class="dsm-input w-56"
                placeholder="현재 비밀번호 확인"
              />
              <button type="submit" class="dsm-btn dsm-btn-danger" :disabled="busy">
                <span>해제 확인</span>
              </button>
              <button
                type="button"
                class="dsm-btn"
                :disabled="busy"
                @click="totpDisableOpen = false"
              >
                <span>취소</span>
              </button>
            </form>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>
