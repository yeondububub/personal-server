<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  AlertTriangle,
  ArrowUpToLine,
  CheckCheck,
  CheckCircle2,
  Database,
  Info,
  KeyRound,
  ListChecks,
  Loader2,
  LogOut,
  MessageSquare,
  Search,
  Settings,
  ShieldAlert,
  Smartphone,
  Trash2,
  User,
  X,
  XCircle,
} from 'lucide-vue-next'
import { useAuthStore } from '../../stores/auth'
import {
  DESKTOP_APPS,
  DSM_APP_DRAG_MIME,
  useDesktopStore,
  type DesktopAppDefinition,
} from '../../stores/desktop'
import { useSettingsStore } from '../../stores/settings'
import { useTasksStore } from '../../stores/tasks'
import { useUiStore } from '../../stores/ui'
import { api } from '../../api/client'
import type { NotificationItem } from '../../types/api'
import { formatBytes } from '../../utils/format'
import DsmAppIcon from './DsmAppIcon.vue'

const props = defineProps<{
  readonly widgetOpen: boolean
}>()

const emit = defineEmits<{
  launchApp: [app: DesktopAppDefinition]
  toggleWidget: []
}>()

const authStore = useAuthStore()
const desktopStore = useDesktopStore()
const settingsStore = useSettingsStore()
const tasksStore = useTasksStore()
const uiStore = useUiStore()

const launcherOpen = ref(false)
const searchQuery = ref('')
const userMenuOpen = ref(false)
const notifOpen = ref(false)
const uploadQueueOpen = ref(false)
const bgTasksOpen = ref(false)
const notifications = ref<readonly NotificationItem[]>([])
const unreadCount = ref(0)
const notifLoading = ref(false)

const pwModalOpen = ref(false)
const currentPassword = ref('')
const newPassword = ref('')
const pwStatus = ref('')
const pwSaving = ref(false)
const clockText = ref('')

const launcherInputRef = ref<HTMLInputElement | null>(null)
const pwInputRef = ref<HTMLInputElement | null>(null)

watch(launcherOpen, (open) => {
  if (open) {
    void nextTick(() => {
      launcherInputRef.value?.focus()
    })
  }
})

watch(pwModalOpen, (open) => {
  if (open) {
    void nextTick(() => {
      pwInputRef.value?.focus()
    })
  }
})

let clockTimer: ReturnType<typeof setInterval> | null = null
let notifTimer: ReturnType<typeof setInterval> | null = null

const filteredApps = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const base = DESKTOP_APPS.filter(
    (a) =>
      a.showOnDesktop &&
      (!a.requiresAdmin || authStore.isAdmin) &&
      (!a.requiresPrivate || (authStore.accessTier === 'private' && authStore.isAdmin)),
  )
  if (!q) return base
  return base.filter(
    (app) =>
      app.title.toLowerCase().includes(q) ||
      app.subtitle.toLowerCase().includes(q),
  )
})

function updateClock(): void {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  const timeStr = now.toLocaleTimeString('ko-KR', {
    hour: '2-digit',
    minute: '2-digit',
    hour12: settingsStore.clockFormat === '12h',
  })
  clockText.value = `${y}-${m}-${d} ${timeStr}`
}

watch(
  () => settingsStore.clockFormat,
  () => {
    updateClock()
  },
)

async function refreshNotifications(silent = false): Promise<void> {
  if (!authStore.isAdmin) return
  if (!silent) notifLoading.value = true
  try {
    const res = await api.fetchNotifications()
    notifications.value = res.notifications
    unreadCount.value = res.unreadCount
  } catch {
    return
  } finally {
    if (!silent) notifLoading.value = false
  }
}

function closeAllMenus(): void {
  launcherOpen.value = false
  searchQuery.value = ''
  userMenuOpen.value = false
  notifOpen.value = false
  uploadQueueOpen.value = false
  bgTasksOpen.value = false
}

function toggleLauncher(): void {
  const next = !launcherOpen.value
  closeAllMenus()
  launcherOpen.value = next
}

function toggleUserMenu(): void {
  const next = !userMenuOpen.value
  closeAllMenus()
  userMenuOpen.value = next
}

function toggleNotifications(): void {
  const next = !notifOpen.value
  closeAllMenus()
  notifOpen.value = next
  if (next) {
    void refreshNotifications()
  }
}

function toggleUploadQueue(): void {
  const next = !uploadQueueOpen.value
  closeAllMenus()
  uploadQueueOpen.value = next
}

function toggleBgTasks(): void {
  const next = !bgTasksOpen.value
  closeAllMenus()
  bgTasksOpen.value = next
}

function formatTransferSpeed(bps: number): string {
  if (!Number.isFinite(bps) || bps <= 0) return '0 B/s'
  return `${formatBytes(bps)}/s`
}

function formatEta(sec: number | null): string {
  if (sec === null || !Number.isFinite(sec) || sec <= 0) return ''
  if (sec < 60) return `${sec}초 남음`
  const mins = Math.floor(sec / 60)
  const rem = sec % 60
  return rem > 0 ? `${mins}분 ${rem}초 남음` : `${mins}분 남음`
}

async function handleMarkAllRead(): Promise<void> {
  try {
    await api.markAllNotificationsRead()
    await refreshNotifications(true)
  } catch {
    return
  }
}

async function handleClearNotifications(): Promise<void> {
  try {
    await api.clearNotifications()
    notifications.value = []
    unreadCount.value = 0
  } catch {
    return
  }
}

async function handleDeleteNotification(id: number): Promise<void> {
  try {
    await api.deleteNotification(id)
    await refreshNotifications(true)
  } catch {
    return
  }
}

async function handleClickNotification(item: NotificationItem): Promise<void> {
  if (!item.read) {
    try {
      await api.markNotificationRead(item.id)
      await refreshNotifications(true)
    } catch {
      // ignore
    }
  }
  notifOpen.value = false
  if (item.category === 'storage') {
    desktopStore.openWindow({ title: '저장소 관리자', payload: { kind: 'storage-manager' } })
  } else if (item.category === 'security') {
    desktopStore.openWindow({ title: '설정', payload: { kind: 'settings' } })
  }
}

function formatNotifTime(unixSec: number): string {
  if (!unixSec) return ''
  const d = new Date(unixSec * 1000)
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${mo}-${day} ${hh}:${mm}`
}

function handleKeydown(ev: KeyboardEvent): void {
  if (ev.key !== 'Escape') return
  if (pwModalOpen.value) {
    pwModalOpen.value = false
    return
  }
  closeAllMenus()
}

onMounted(() => {
  updateClock()
  clockTimer = setInterval(updateClock, 15000)
  void refreshNotifications(true)
  notifTimer = setInterval(() => {
    if (document.hidden) return
    void refreshNotifications(true)
  }, 30000)
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  if (clockTimer) clearInterval(clockTimer)
  if (notifTimer) clearInterval(notifTimer)
  window.removeEventListener('keydown', handleKeydown)
})

function handleSelectApp(app: DesktopAppDefinition): void {
  closeAllMenus()
  emit('launchApp', app)
}

function handleLauncherDragStart(ev: DragEvent, app: DesktopAppDefinition): void {
  if (ev.dataTransfer) {
    ev.dataTransfer.setData(
      DSM_APP_DRAG_MIME,
      JSON.stringify({ source: 'launcher', appId: app.id }),
    )
    ev.dataTransfer.setData('text/plain', app.id)
    ev.dataTransfer.effectAllowed = 'copyMove'
  }
  desktopStore.setDraggingApp({ source: 'launcher', appId: app.id })
  // Close launcher overlay after browser captures drag preview so desktop drop target is exposed.
  setTimeout(() => {
    launcherOpen.value = false
    searchQuery.value = ''
  }, 0)
}

function handleLauncherDragEnd(): void {
  desktopStore.setDraggingApp(null)
}

function handleOpenSettings(): void {
  closeAllMenus()
  desktopStore.openWindow({ title: '설정', payload: { kind: 'settings' } })
}

function handleOpenStorage(): void {
  closeAllMenus()
  desktopStore.openWindow({ title: '저장소 관리자', payload: { kind: 'storage-manager' } })
}

async function handleLogout(): Promise<void> {
  closeAllMenus()
  tasksStore.resetAll()
  desktopStore.resetAll()
  await authStore.logout()
}

function handleLauncherSearchEnter(): void {
  const first = filteredApps.value[0]
  if (first) {
    handleSelectApp(first)
  }
}

function handleTaskbarIconAuxClick(ev: MouseEvent, winId: string): void {
  if (ev.button === 1) {
    ev.preventDefault()
    void desktopStore.requestCloseWindow(winId)
  }
}

async function handlePasswordSave(): Promise<void> {
  if (pwSaving.value) return
  pwStatus.value = ''
  if (!currentPassword.value || newPassword.value.length < 8) {
    pwStatus.value = '현재 비밀번호와 8자 이상의 새 비밀번호를 입력하세요.'
    return
  }
  pwSaving.value = true
  try {
    await api.changePassword({
      currentPassword: currentPassword.value,
      newPassword: newPassword.value,
    })
    currentPassword.value = ''
    newPassword.value = ''
    pwModalOpen.value = false
  } catch (err) {
    pwStatus.value = err instanceof Error ? err.message : '비밀번호 변경 실패'
  } finally {
    pwSaving.value = false
  }
}
</script>

<template>
  <!-- Official Synology DSM 7 Split Floating Top Taskbar -->
  <div class="pointer-events-none fixed top-0 right-0 left-0 z-[1000] flex h-[41px] items-start justify-between select-none">
    <!-- Left Dock: (1) Show Desktop | (2) Main Menu | (3) Open App Icons -->
    <div
      class="pointer-events-auto flex h-[41px] max-w-[64vw] items-center overflow-hidden rounded-br-[5px] border-r border-b border-white/12 bg-[#232b36]/86 text-white shadow-[0_4px_18px_rgba(0,0,0,0.34)] backdrop-blur-md"
    >
      <!-- 1. Show Desktop Strip -->
      <button
        type="button"
        class="h-full w-3 shrink-0 cursor-pointer border-r border-white/15 bg-white/5 transition-colors hover:bg-white/24"
        title="바탕화면 표시 (모든 창 최소화)"
        @click="closeAllMenus(); desktopStore.toggleShowDesktop()"
      />

      <!-- 2. Main Menu -->
      <button
        type="button"
        class="flex h-full w-10 shrink-0 cursor-pointer items-center justify-center border-r border-white/12 text-white/90 transition-colors hover:bg-white/15"
        :class="{ 'bg-white/22 text-white': launcherOpen }"
        title="메인 메뉴"
        @click="toggleLauncher"
      >
        <svg viewBox="0 0 16 16" class="h-[18px] w-[18px]" fill="currentColor">
          <rect x="2" y="2" width="5" height="5" rx="0.9" />
          <rect x="9" y="2" width="5" height="5" rx="0.9" />
          <rect x="2" y="9" width="5" height="5" rx="0.9" />
          <rect x="9" y="9" width="5" height="5" rx="0.9" />
        </svg>
      </button>

      <!-- 3. Running Applications -->
      <div v-if="desktopStore.windows.length > 0" class="flex h-full items-center overflow-x-auto px-1">
        <button
          v-for="win in desktopStore.windows"
          :key="win.id"
          type="button"
          class="relative flex h-full w-10 shrink-0 cursor-pointer items-center justify-center transition-colors"
          :class="
            desktopStore.activeWindowId === win.id && !win.minimized
              ? 'bg-white/20'
              : 'hover:bg-white/12'
          "
          :title="`${win.title} (휠 클릭으로 닫기)`"
          @click="closeAllMenus(); desktopStore.toggleMinimize(win.id)"
          @auxclick="handleTaskbarIconAuxClick($event, win.id)"
        >
          <div class="h-[22px] w-[22px]">
            <DsmAppIcon :app-id="win.appId" size="sm" class="!h-[22px] !w-[22px]" />
          </div>
          <span
            v-if="desktopStore.activeWindowId === win.id && !win.minimized"
            class="pointer-events-none absolute right-1.5 bottom-0 left-1.5 h-[2.5px] bg-[#00a2ff]"
          />
          <span
            v-else
            class="pointer-events-none absolute right-3 bottom-0 left-3 h-[2px] bg-white/45"
          />
        </button>
      </div>
    </div>

    <!-- Right Dock: (5) Upload Queue | (6) Storage | (7) Background Tasks | (8) Notifications | (9) Options | (10) Widget | (11) Search | Clock -->
    <div
      class="pointer-events-auto flex h-[41px] shrink-0 items-center rounded-bl-[5px] border-b border-l border-white/12 bg-[#232b36]/86 px-1 text-white shadow-[0_4px_18px_rgba(0,0,0,0.34)] backdrop-blur-md"
    >
      <!-- 5. Upload Queue (shown when uploads exist) -->
      <button
        v-if="tasksStore.uploads.length > 0"
        type="button"
        class="relative flex h-full w-10 cursor-pointer items-center justify-center text-white/85 transition-colors hover:bg-white/15 hover:text-white"
        :class="{ 'bg-white/22 text-white': uploadQueueOpen }"
        title="업로드 대기열"
        @click="toggleUploadQueue"
      >
        <ArrowUpToLine
          class="h-[17px] w-[17px]"
          :class="{ 'animate-bounce text-[#38bdf8]': tasksStore.activeUploadCount > 0 }"
        />
        <span
          v-if="tasksStore.activeUploadCount > 0"
          class="absolute top-1.5 right-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-[#0086e5] px-1 text-[10px] leading-none font-bold text-white shadow-xs"
        >
          {{ tasksStore.activeUploadCount }}
        </span>
      </button>

      <!-- 6. Storage Manager shortcut -->
      <button
        v-if="authStore.isAdmin"
        type="button"
        class="flex h-full w-10 cursor-pointer items-center justify-center text-white/85 transition-colors hover:bg-white/15 hover:text-white"
        title="저장소 관리자"
        @click="handleOpenStorage"
      >
        <Database class="h-[17px] w-[17px]" />
      </button>

      <!-- 7. Background Tasks (shown when tasks exist) -->
      <button
        v-if="tasksStore.tasks.length > 0"
        type="button"
        class="relative flex h-full w-10 cursor-pointer items-center justify-center text-white/85 transition-colors hover:bg-white/15 hover:text-white"
        :class="{ 'bg-white/22 text-white': bgTasksOpen }"
        title="백그라운드 작업"
        @click="toggleBgTasks"
      >
        <Loader2
          v-if="tasksStore.activeTaskCount > 0"
          class="h-[17px] w-[17px] animate-spin text-[#38bdf8]"
        />
        <ListChecks v-else class="h-[17px] w-[17px]" />
        <span
          v-if="tasksStore.activeTaskCount > 0"
          class="absolute top-1.5 right-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-[#0086e5] px-1 text-[10px] leading-none font-bold text-white shadow-xs"
        >
          {{ tasksStore.activeTaskCount }}
        </span>
      </button>

      <!-- 8. Notifications Center -->
      <button
        v-if="authStore.isAdmin"
        type="button"
        class="relative flex h-full w-10 cursor-pointer items-center justify-center text-white/85 transition-colors hover:bg-white/15 hover:text-white"
        :class="{ 'bg-white/22 text-white': notifOpen }"
        title="알림"
        @click="toggleNotifications"
      >
        <MessageSquare class="h-[17px] w-[17px]" />
        <span
          v-if="unreadCount > 0"
          class="absolute top-1.5 right-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-[#f04452] px-1 text-[10px] leading-none font-bold text-white shadow-xs"
        >
          {{ unreadCount > 99 ? '99+' : unreadCount }}
        </span>
      </button>

      <!-- 9. Options (User menu) -->
      <button
        type="button"
        class="flex h-full w-10 cursor-pointer items-center justify-center text-white/85 transition-colors hover:bg-white/15 hover:text-white"
        :class="{ 'bg-white/22 text-white': userMenuOpen }"
        :title="`옵션 (${authStore.username})`"
        @click="toggleUserMenu"
      >
        <User class="h-[17px] w-[17px]" />
      </button>

      <!-- 10. Widgets Toggle -->
      <button
        type="button"
        class="flex h-full w-10 cursor-pointer items-center justify-center transition-colors hover:bg-white/15"
        :class="props.widgetOpen ? 'bg-white/18 text-white' : 'text-white/80 hover:text-white'"
        title="위젯 표시/숨기기"
        @click="emit('toggleWidget')"
      >
        <svg
          viewBox="0 0 16 16"
          class="h-[17px] w-[17px]"
          fill="none"
          stroke="currentColor"
          stroke-width="1.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <rect x="1.8" y="2.5" width="12.4" height="11" rx="1.4" />
          <path d="M5.5 6h5M5.5 9.5h3" />
        </svg>
      </button>

      <!-- 11. Search (Opens Launcher Search) -->
      <button
        type="button"
        class="flex h-full w-10 cursor-pointer items-center justify-center text-white/85 transition-colors hover:bg-white/15 hover:text-white"
        title="검색"
        @click="toggleLauncher"
      >
        <Search class="h-[17px] w-[17px]" />
      </button>

      <div class="mx-1 h-4 w-px bg-white/15" />

      <span class="hidden whitespace-nowrap px-2.5 text-[14px] font-medium tabular-nums text-white/95 sm:inline">
        {{ clockText }}
      </span>
    </div>

    <!-- Dropdown Backdrop -->
    <div
      v-if="userMenuOpen || notifOpen || uploadQueueOpen || bgTasksOpen"
      class="pointer-events-auto fixed inset-0 z-30"
      @pointerdown="closeAllMenus"
    />

    <!-- 5. DSM 7 Upload Queue Panel -->
    <div
      v-if="uploadQueueOpen"
      class="pointer-events-auto absolute top-[45px] right-3 z-40 flex max-h-[500px] w-[380px] max-w-[calc(100vw-24px)] flex-col overflow-hidden rounded-[6px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-[0_16px_42px_rgba(0,0,0,0.34)]"
    >
      <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-[#f6f8fa] px-4 py-2.5">
        <div class="flex items-center gap-2">
          <span class="text-[13px] font-semibold text-[#1f2937]">업로드 대기열</span>
          <span
            v-if="tasksStore.activeUploadCount > 0"
            class="rounded-full bg-[#e7f3ff] px-2 py-0.5 text-[11px] font-semibold text-[#0086e5]"
          >
            {{ tasksStore.activeUploadCount }}개 전송 중
          </span>
        </div>
        <button
          type="button"
          class="flex h-7 cursor-pointer items-center gap-1 rounded-[4px] px-2 text-[11.5px] text-[#5a6776] hover:bg-[#e8edf3] hover:text-[#1f2937]"
          @click="tasksStore.clearFinishedUploads()"
        >
          <Trash2 class="h-3.5 w-3.5" />
          <span>완료 지우기</span>
        </button>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto divide-y divide-[#eef2f6]">
        <div v-if="tasksStore.uploads.length === 0" class="py-12 text-center text-[12px] text-[#7f8c9a]">
          진행 중인 업로드가 없습니다.
        </div>
        <div
          v-for="item in tasksStore.uploads"
          :key="item.id"
          class="space-y-1.5 px-4 py-3"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0 flex-1">
              <div class="truncate text-[12.5px] font-semibold text-[#1f2937]">{{ item.fileName }}</div>
              <div class="truncate font-mono text-[10.5px] text-[#7f8c9a]">
                {{ item.rootId }}{{ item.dirPath ? `/${item.dirPath}` : '' }}
              </div>
            </div>
            <button
              v-if="item.status === 'queued' || item.status === 'uploading'"
              type="button"
              class="flex h-6 w-6 shrink-0 cursor-pointer items-center justify-center rounded text-[#7f8c9a] hover:bg-[#fff0f2] hover:text-[#d9304f]"
              title="업로드 취소"
              @click="tasksStore.cancelUpload(item.id)"
            >
              <X class="h-3.5 w-3.5" />
            </button>
            <CheckCircle2 v-else-if="item.status === 'done'" class="h-4 w-4 shrink-0 text-[#2fb344]" />
            <XCircle v-else class="h-4 w-4 shrink-0 text-[#d9304f]" />
          </div>

          <div class="h-1.5 w-full overflow-hidden rounded-[2px] bg-[#e6ebf1]">
            <div
              class="h-full transition-all duration-200"
              :class="
                item.status === 'error' || item.status === 'canceled'
                  ? 'bg-[#e0314b]'
                  : item.status === 'done'
                    ? 'bg-[#2fb344]'
                    : 'bg-[#0086e5]'
              "
              :style="{ width: `${item.percent}%` }"
            />
          </div>

          <div class="flex items-center justify-between gap-2 text-[11px] tabular-nums text-[#5a6776]">
            <span>
              {{ formatBytes(item.uploadedBytes) }} / {{ formatBytes(item.totalBytes) }}
            </span>
            <span v-if="item.status === 'uploading'" class="font-mono text-[#0086e5]">
              {{ formatTransferSpeed(item.speedBytesPerSec) }}
              <template v-if="formatEta(item.etaSeconds)"> · {{ formatEta(item.etaSeconds) }}</template>
            </span>
            <span v-else-if="item.status === 'queued'" class="text-[#7f8c9a]">대기 중</span>
            <span v-else-if="item.status === 'done'" class="font-medium text-[#2fb344]">완료</span>
            <span v-else class="truncate text-[#d9304f]">{{ item.error || '취소됨' }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 7. DSM 7 Background Tasks Panel -->
    <div
      v-if="bgTasksOpen"
      class="pointer-events-auto absolute top-[45px] right-3 z-40 flex max-h-[500px] w-[360px] max-w-[calc(100vw-24px)] flex-col overflow-hidden rounded-[6px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-[0_16px_42px_rgba(0,0,0,0.34)]"
    >
      <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-[#f6f8fa] px-4 py-2.5">
        <div class="flex items-center gap-2">
          <span class="text-[13px] font-semibold text-[#1f2937]">백그라운드 작업</span>
          <span
            v-if="tasksStore.activeTaskCount > 0"
            class="rounded-full bg-[#e7f3ff] px-2 py-0.5 text-[11px] font-semibold text-[#0086e5]"
          >
            {{ tasksStore.activeTaskCount }}개 실행 중
          </span>
        </div>
        <button
          type="button"
          class="flex h-7 cursor-pointer items-center gap-1 rounded-[4px] px-2 text-[11.5px] text-[#5a6776] hover:bg-[#e8edf3] hover:text-[#1f2937]"
          @click="tasksStore.clearFinishedTasks()"
        >
          <Trash2 class="h-3.5 w-3.5" />
          <span>완료 지우기</span>
        </button>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto divide-y divide-[#eef2f6]">
        <div v-if="tasksStore.tasks.length === 0" class="py-12 text-center text-[12px] text-[#7f8c9a]">
          진행 중인 백그라운드 작업이 없습니다.
        </div>
        <div
          v-for="task in tasksStore.tasks"
          :key="task.id"
          class="space-y-1.5 px-4 py-3"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0 flex-1">
              <div class="truncate text-[12.5px] font-semibold text-[#1f2937]">{{ task.title }}</div>
              <div v-if="task.detail" class="truncate text-[11px] text-[#5a6776]">{{ task.detail }}</div>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
              <span
                v-if="task.status === 'running' && task.progress !== null"
                class="font-mono text-[11px] font-semibold text-[#0086e5]"
              >
                {{ task.progress }}%
              </span>
              <button
                v-if="task.status === 'running' && task.cancelable"
                type="button"
                class="cursor-pointer rounded px-1.5 py-0.5 text-[10.5px] text-[#d9304f] hover:bg-[#fff0f2]"
                title="작업 취소"
                @click="tasksStore.cancelTask(task.id)"
              >
                취소
              </button>
              <button
                v-if="task.openLabel"
                type="button"
                class="cursor-pointer rounded px-1.5 py-0.5 text-[10.5px] font-medium text-[#0086e5] hover:bg-[#e7f3ff]"
                @click="tasksStore.openTaskResult(task.id); bgTasksOpen = false"
              >
                {{ task.openLabel }}
              </button>
              <Loader2 v-if="task.status === 'running'" class="h-4 w-4 shrink-0 animate-spin text-[#0086e5]" />
              <CheckCircle2 v-else-if="task.status === 'done'" class="h-4 w-4 shrink-0 text-[#2fb344]" />
              <XCircle v-else class="h-4 w-4 shrink-0 text-[#d9304f]" />
            </div>
          </div>

          <div
            v-if="task.status === 'running' && task.progress !== null"
            class="h-1.5 w-full overflow-hidden rounded-[2px] bg-[#e6ebf1]"
          >
            <div class="h-full bg-[#0086e5] transition-all" :style="{ width: `${task.progress}%` }" />
          </div>

          <div v-if="task.status === 'error' && task.error" class="text-[11px] font-medium text-[#d9304f]">
            {{ task.error }}
          </div>
        </div>
      </div>
    </div>

    <!-- 8. DSM 7 Notification Center Panel -->
    <div
      v-if="notifOpen"
      class="pointer-events-auto absolute top-[45px] right-3 z-40 flex max-h-[520px] w-[360px] max-w-[calc(100vw-24px)] flex-col overflow-hidden rounded-[6px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-[0_16px_42px_rgba(0,0,0,0.34)]"
    >
      <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-[#f6f8fa] px-4 py-2.5">
        <div class="flex items-center gap-2">
          <span class="text-[13px] font-semibold text-[#1f2937]">알림</span>
          <span
            v-if="unreadCount > 0"
            class="rounded-full bg-[#e7f3ff] px-2 py-0.5 text-[11px] font-semibold text-[#0086e5]"
          >
            {{ unreadCount }}개 읽지 않음
          </span>
        </div>
        <div class="flex items-center gap-1">
          <button
            type="button"
            class="flex h-7 cursor-pointer items-center gap-1 rounded-[4px] px-2 text-[11.5px] text-[#5a6776] hover:bg-[#e8edf3] hover:text-[#1f2937] disabled:opacity-40"
            :disabled="unreadCount === 0"
            title="모두 읽음으로 표시"
            @click="handleMarkAllRead"
          >
            <CheckCheck class="h-3.5 w-3.5" />
            <span>모두 읽음</span>
          </button>
          <button
            type="button"
            class="flex h-7 cursor-pointer items-center gap-1 rounded-[4px] px-2 text-[11.5px] text-[#d9304f] hover:bg-[#fff0f2] disabled:opacity-40"
            :disabled="notifications.length === 0"
            title="모두 지우기"
            @click="handleClearNotifications"
          >
            <Trash2 class="h-3.5 w-3.5" />
            <span>비우기</span>
          </button>
        </div>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto divide-y divide-[#eef2f6]">
        <div v-if="notifLoading && notifications.length === 0" class="py-12 text-center text-[12px] text-[#7f8c9a]">
          알림을 불러오는 중...
        </div>
        <div v-else-if="notifications.length === 0" class="py-12 text-center text-[12px] text-[#7f8c9a]">
          새로운 알림이 없습니다.
        </div>
        <div
          v-for="item in notifications"
          :key="item.id"
          class="group flex items-start gap-2.5 px-3.5 py-3 transition-colors hover:bg-[#f6f9fc]"
          :class="{ 'bg-[#f0f7ff]/65': !item.read }"
        >
          <button
            type="button"
            class="flex min-w-0 flex-1 cursor-pointer items-start gap-2.5 text-left"
            @click="handleClickNotification(item)"
          >
            <span
              class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full"
              :class="
                item.level === 'critical'
                  ? 'bg-[#ffe4e8] text-[#d9304f]'
                  : item.level === 'warning'
                    ? 'bg-[#fef3c7] text-[#b45309]'
                    : 'bg-[#e7f3ff] text-[#0086e5]'
              "
            >
              <ShieldAlert v-if="item.level === 'critical'" class="h-3.5 w-3.5" />
              <AlertTriangle v-else-if="item.level === 'warning'" class="h-3.5 w-3.5" />
              <Info v-else class="h-3.5 w-3.5" />
            </span>

            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <span class="truncate text-[12.5px] font-semibold text-[#1f2937]">{{ item.title }}</span>
                <span class="shrink-0 font-mono text-[10.5px] tabular-nums text-[#7f8c9a]">
                  {{ formatNotifTime(item.createdAt) }}
                </span>
              </div>
              <p class="mt-0.5 text-[11.5px] leading-snug text-[#5a6776]">{{ item.message }}</p>
            </div>
          </button>

          <button
            type="button"
            class="mt-0.5 flex h-6 w-6 shrink-0 cursor-pointer items-center justify-center rounded text-[#94a3b8] opacity-70 transition sm:opacity-0 sm:group-hover:opacity-100 hover:bg-[#e5e9ef] hover:text-[#333f4d]"
            title="알림 삭제"
            @click.stop="handleDeleteNotification(item.id)"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </div>

    <!-- User Options Dropdown -->
    <div
      v-if="userMenuOpen"
      class="pointer-events-auto absolute top-[45px] right-3 z-40 w-52 overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white py-1 text-[12.5px] text-[#333f4d] shadow-[0_12px_32px_rgba(0,0,0,0.28)]"
    >
      <div class="border-b border-[#e8ecf0] px-3.5 py-2">
        <div class="font-semibold text-[#1f2937]">{{ authStore.username }}</div>
        <div class="text-[11px] text-[#7f8c9a]">{{ settingsStore.siteTitle }}</div>
      </div>

      <button
        type="button"
        class="flex w-full cursor-pointer items-center gap-2 px-3.5 py-2 text-left text-[#333f4d] hover:bg-[#eef2f6]"
        @click="handleOpenSettings"
      >
        <Settings class="h-3.5 w-3.5 text-[#5a6776]" />
        <span>개인 및 시스템 설정</span>
      </button>

      <button
        type="button"
        class="flex w-full cursor-pointer items-center gap-2 px-3.5 py-2 text-left text-[#333f4d] hover:bg-[#eef2f6]"
        @click="pwModalOpen = true; userMenuOpen = false; pwStatus = ''"
      >
        <KeyRound class="h-3.5 w-3.5 text-[#5a6776]" />
        <span>비밀번호 변경...</span>
      </button>

      <button
        type="button"
        class="flex w-full cursor-pointer items-center gap-2 px-3.5 py-2 text-left text-[#333f4d] hover:bg-[#eef2f6]"
        @click="userMenuOpen = false; uiStore.setOverride('mobile')"
      >
        <Smartphone class="h-3.5 w-3.5 text-[#0086e5]" />
        <span>모바일 화면으로 전환</span>
      </button>

      <div class="my-0.5 border-t border-[#e8ecf0]" />

      <button
        type="button"
        class="flex w-full cursor-pointer items-center gap-2 px-3.5 py-2 text-left text-[#d9304f] hover:bg-[#fff0f2]"
        @click="handleLogout"
      >
        <LogOut class="h-3.5 w-3.5" />
        <span>로그아웃</span>
      </button>
    </div>

    <!-- DSM 7 Main Menu Overlay -->
    <div
      v-if="launcherOpen"
      class="pointer-events-auto fixed inset-0 top-[41px] z-40 bg-black/22"
      @click.self="closeAllMenus"
    >
      <div
        class="mt-2 ml-2.5 flex max-h-[calc(100vh-64px)] w-[560px] max-w-[calc(100vw-20px)] flex-col overflow-hidden rounded-[6px] border border-white/15 bg-[#232b36]/92 text-white shadow-[0_24px_60px_rgba(0,0,0,0.48)] backdrop-blur-xl"
      >
        <div class="border-b border-white/12 px-4 py-3">
          <div class="relative">
            <Search class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-white/55" />
            <input
              ref="launcherInputRef"
              v-model="searchQuery"
              type="text"
              placeholder="패키지 및 응용 프로그램 검색... (Enter로 바로 실행)"
              class="h-9 w-full rounded-[4px] border border-white/18 bg-white/10 pr-3 pl-8.5 text-[12.5px] text-white placeholder-white/55 transition focus:border-[#0086e5] focus:bg-white/15 focus:outline-none"
              @keydown.enter.prevent="handleLauncherSearchEnter"
            />
          </div>
        </div>

        <div v-if="filteredApps.length === 0" class="py-12 text-center text-[12.5px] text-white/60">
          '{{ searchQuery.trim() }}'에 일치하는 응용 프로그램이 없습니다.
        </div>

        <div v-else class="grid grid-cols-3 gap-2 overflow-y-auto p-4 sm:grid-cols-4">
          <button
            v-for="app in filteredApps"
            :key="app.id"
            type="button"
            draggable="true"
            class="group flex cursor-grab flex-col items-center gap-2 rounded-[6px] px-2 py-3 text-center transition-colors hover:bg-white/12 active:cursor-grabbing active:bg-white/18"
            @click="handleSelectApp(app)"
            @dragstart="handleLauncherDragStart($event, app)"
            @dragend="handleLauncherDragEnd"
          >
            <div class="relative transition-transform duration-150 group-hover:scale-105">
              <DsmAppIcon :app-id="app.id" size="lg" />
            </div>
            <div class="min-w-0">
              <div class="break-keep text-[12px] leading-snug font-medium text-white">{{ app.title }}</div>
            </div>
          </button>
        </div>

        <div class="border-t border-white/10 bg-black/15 px-4 py-2 text-[11px] text-white/60">
          아이콘을 바탕화면으로 드래그하면 바로가기를 추가할 수 있습니다.
        </div>
      </div>
    </div>

    <!-- Change Password Modal -->
    <div
      v-if="pwModalOpen"
      class="pointer-events-auto fixed inset-0 z-[60] flex items-center justify-center bg-black/40 p-4"
      @click.self="pwModalOpen = false"
    >
      <form
        class="w-full max-w-sm overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-2xl"
        @submit.prevent="handlePasswordSave"
      >
        <div class="flex items-center justify-between border-b border-[#e8ecf0] bg-white px-4 py-3">
          <h3 class="text-[13.5px] font-semibold text-[#2b3643]">비밀번호 변경</h3>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] text-[#7f8c9a] hover:bg-[#eef2f6] hover:text-[#2b3643]"
            @click="pwModalOpen = false"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="space-y-3 p-4">
          <div>
            <label class="mb-1 block text-[12px] font-medium text-[#5a6776]">현재 비밀번호</label>
            <input
              ref="pwInputRef"
              v-model="currentPassword"
              type="password"
              placeholder="현재 비밀번호 입력"
              class="dsm-input w-full"
            />
          </div>
          <div>
            <label class="mb-1 block text-[12px] font-medium text-[#5a6776]">새 비밀번호</label>
            <input
              v-model="newPassword"
              type="password"
              placeholder="새 비밀번호 (8자 이상)"
              class="dsm-input w-full"
            />
          </div>
          <p v-if="pwStatus" class="text-[12px] font-medium text-[#d9304f]">{{ pwStatus }}</p>
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-[#e8ecf0] bg-white px-4 py-3">
          <button type="button" class="dsm-btn !rounded-full !px-4" @click="pwModalOpen = false">취소</button>
          <button type="submit" class="dsm-btn dsm-btn-primary !rounded-full !px-5" :disabled="pwSaving">
            {{ pwSaving ? '적용 중...' : '적용' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
