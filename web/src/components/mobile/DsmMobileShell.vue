<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onUnmounted, ref } from 'vue'
import {
  Activity,
  ArrowLeft,
  ArrowUpToLine,
  Bell,
  CheckCheck,
  CheckCircle2,
  Folder,
  LayoutGrid,
  ListChecks,
  Loader2,
  LogOut,
  Monitor,
  Settings,
  Trash2,
  User,
  X,
  XCircle,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { DESKTOP_APPS, useDesktopStore, type DesktopAppDefinition } from '../../stores/desktop'
import { useSettingsStore } from '../../stores/settings'
import { useTasksStore } from '../../stores/tasks'
import { useUiStore } from '../../stores/ui'
import type { NotificationItem } from '../../types/api'
import { formatBytes } from '../../utils/format'
import DsmAppIcon from '../desktop/DsmAppIcon.vue'
import DsmConfirmModal from '../desktop/DsmConfirmModal.vue'
import FileStationApp from '../../apps/file-station/FileStationApp.vue'

const VideoPlayerApp = defineAsyncComponent(() => import('../../apps/video-player/VideoPlayerApp.vue'))
const AudioPlayerApp = defineAsyncComponent(() => import('../../apps/audio-player/AudioPlayerApp.vue'))
const ImageViewerApp = defineAsyncComponent(() => import('../../apps/image-viewer/ImageViewerApp.vue'))
const PdfViewerApp = defineAsyncComponent(() => import('../../apps/pdf-viewer/PdfViewerApp.vue'))
const CodeEditorApp = defineAsyncComponent(() => import('../../apps/code-editor/CodeEditorApp.vue'))
const MonitorApp = defineAsyncComponent(() => import('../../apps/monitor/MonitorApp.vue'))
const StorageManagerApp = defineAsyncComponent(() => import('../../apps/storage-manager/StorageManagerApp.vue'))
const LogCenterApp = defineAsyncComponent(() => import('../../apps/log-center/LogCenterApp.vue'))
const ShareManagerApp = defineAsyncComponent(() => import('../../apps/shares/ShareManagerApp.vue'))
const QuickDropApp = defineAsyncComponent(() => import('../../apps/quick-drop/QuickDropApp.vue'))
const ServiceHubApp = defineAsyncComponent(() => import('../../apps/service-hub/ServiceHubApp.vue'))
const SettingsApp = defineAsyncComponent(() => import('../../apps/settings/SettingsApp.vue'))
const MountManagerApp = defineAsyncComponent(() => import('../../apps/mount-manager/MountManagerApp.vue'))
const DockerManagerApp = defineAsyncComponent(() => import('../../apps/docker-manager/DockerManagerApp.vue'))
const WargameRunnerApp = defineAsyncComponent(() => import('../../apps/wargame/WargameRunnerApp.vue'))
const WebTerminalApp = defineAsyncComponent(() => import('../../apps/terminal/WebTerminalApp.vue'))

type MobileTab = 'files' | 'monitor' | 'apps' | 'settings'

const authStore = useAuthStore()
const desktopStore = useDesktopStore()
const settingsStore = useSettingsStore()
const tasksStore = useTasksStore()
const uiStore = useUiStore()

const activeTab = ref<MobileTab>('files')
const drawerKind = ref<'none' | 'tasks' | 'notifs' | 'account'>('none')
const notifications = ref<readonly NotificationItem[]>([])
const unreadCount = ref(0)

let notifTimer: ReturnType<typeof setInterval> | null = null

// Top-most window opened by File Station (e.g. Video Player, PDF Viewer, Audio Player, or an App from Apps tab)
const activeOverlayWindow = computed(() => {
  let top = null
  for (const w of desktopStore.windows) {
    if (w.minimized) continue
    if (!top || w.zIndex > top.zIndex) {
      top = w
    }
  }
  return top
})

const availableApps = computed(() =>
  DESKTOP_APPS.filter(
    (a) =>
      a.showOnDesktop &&
      a.id !== 'file-station' &&
      a.id !== 'monitor' &&
      a.id !== 'settings' &&
      (!a.requiresAdmin || authStore.isAdmin) &&
      (!a.requiresPrivate || (authStore.accessTier === 'private' && authStore.isAdmin)),
  ),
)

const totalRunningTransfers = computed(
  () => tasksStore.activeUploadCount + tasksStore.activeTaskCount,
)

const headerTitle = computed(() => {
  if (activeOverlayWindow.value) {
    return activeOverlayWindow.value.title
  }
  switch (activeTab.value) {
    case 'files':
      return 'File Station'
    case 'monitor':
      return '리소스 모니터'
    case 'apps':
      return '응용 프로그램'
    case 'settings':
      return '제어판'
    default: {
      const _exhaustive: never = activeTab.value
      return _exhaustive
    }
  }
})

function switchTab(tab: MobileTab): void {
  drawerKind.value = 'none'
  // Close any open overlay window so the user returns cleanly to the chosen tab
  if (activeOverlayWindow.value) {
    desktopStore.resetAll()
  }
  activeTab.value = tab
}

function closeOverlayWindow(): void {
  if (activeOverlayWindow.value) {
    void desktopStore.requestCloseWindow(activeOverlayWindow.value.id)
  }
}

function launchMobileApp(app: DesktopAppDefinition): void {
  switch (app.id) {
    case 'storage-manager':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'storage-manager' } })
      return
    case 'log-center':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'log-center' } })
      return
    case 'shares':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'shares' } })
      return
    case 'quick-drop':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'quick-drop' } })
      return
    case 'service-hub':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'service-hub' } })
      return
    case 'mounts':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'mounts' } })
      return
    case 'docker':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'docker' } })
      return
    case 'wargame':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'wargame' } })
      return
    case 'terminal':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'terminal' } })
      return
    default:
      return
  }
}

async function refreshNotifications(): Promise<void> {
  if (!authStore.isAdmin) return
  try {
    const res = await api.fetchNotifications()
    notifications.value = res.notifications
    unreadCount.value = res.unreadCount
  } catch {
    return
  }
}

async function handleMarkAllRead(): Promise<void> {
  try {
    await api.markAllNotificationsRead()
    await refreshNotifications()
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

async function handleLogout(): Promise<void> {
  drawerKind.value = 'none'
  tasksStore.resetAll()
  desktopStore.resetAll()
  await authStore.logout()
}

function switchToDesktopMode(): void {
  drawerKind.value = 'none'
  uiStore.setOverride('desktop')
}

onMounted(() => {
  void refreshNotifications()
  notifTimer = setInterval(() => {
    if (document.hidden) return
    void refreshNotifications()
  }, 30000)
})

onUnmounted(() => {
  if (notifTimer) clearInterval(notifTimer)
})
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-[#f6f8fa] text-[#1f2937] select-none">
    <!-- Mobile Top App Bar -->
    <header
      class="flex h-12 shrink-0 items-center justify-between gap-2 border-b px-3 transition-colors"
      :class="
        activeOverlayWindow?.payload.kind === 'video-player'
          ? 'border-white/10 bg-[#0f172a] text-white'
          : 'border-[#e5e9ef] bg-white text-[#1f2937]'
      "
    >
      <div class="flex min-w-0 flex-1 items-center gap-2">
        <button
          v-if="activeOverlayWindow"
          type="button"
          class="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-full active:bg-black/10"
          :class="activeOverlayWindow.payload.kind === 'video-player' ? 'hover:bg-white/10 text-white' : 'hover:bg-[#eef2f6] text-[#334155]'"
          @click="closeOverlayWindow"
        >
          <ArrowLeft class="h-5 w-5" />
        </button>
        <div v-else class="flex h-7 w-7 shrink-0 items-center justify-center">
          <DsmAppIcon
            :app-id="
              activeTab === 'files'
                ? 'file-station'
                : activeTab === 'monitor'
                  ? 'monitor'
                  : activeTab === 'settings'
                    ? 'settings'
                    : 'storage-manager'
            "
            size="sm"
          />
        </div>
        <span class="truncate text-[15px] font-semibold">{{ headerTitle }}</span>
      </div>

      <div class="flex shrink-0 items-center gap-1">
        <!-- Active uploads / background tasks pill -->
        <button
          v-if="totalRunningTransfers > 0 || tasksStore.uploads.length > 0 || tasksStore.tasks.length > 0"
          type="button"
          class="relative flex h-9 cursor-pointer items-center gap-1 rounded-full px-2.5 text-[12px] font-semibold"
          :class="
            totalRunningTransfers > 0
              ? 'bg-[#e7f3ff] text-[#0086e5]'
              : activeOverlayWindow?.payload.kind === 'video-player'
                ? 'text-white/80 hover:bg-white/10'
                : 'text-[#5a6776] hover:bg-[#eef2f6]'
          "
          @click="drawerKind = drawerKind === 'tasks' ? 'none' : 'tasks'"
        >
          <Loader2 v-if="totalRunningTransfers > 0" class="h-4 w-4 animate-spin" />
          <ListChecks v-else class="h-4 w-4" />
          <span v-if="totalRunningTransfers > 0">{{ totalRunningTransfers }}</span>
        </button>

        <!-- Notifications -->
        <button
          v-if="authStore.isAdmin"
          type="button"
          class="relative flex h-9 w-9 cursor-pointer items-center justify-center rounded-full"
          :class="
            activeOverlayWindow?.payload.kind === 'video-player'
              ? 'text-white/85 hover:bg-white/10'
              : 'text-[#475569] hover:bg-[#eef2f6]'
          "
          @click="
            drawerKind = drawerKind === 'notifs' ? 'none' : 'notifs';
            if (drawerKind === 'notifs') refreshNotifications()
          "
        >
          <Bell class="h-[18px] w-[18px]" />
          <span
            v-if="unreadCount > 0"
            class="absolute top-1.5 right-1.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-[#ef4444] px-1 text-[10px] font-bold text-white"
          >
            {{ unreadCount > 9 ? '9+' : unreadCount }}
          </span>
        </button>

        <!-- Account / Mode menu -->
        <button
          type="button"
          class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-full"
          :class="
            activeOverlayWindow?.payload.kind === 'video-player'
              ? 'text-white/85 hover:bg-white/10'
              : 'text-[#475569] hover:bg-[#eef2f6]'
          "
          @click="drawerKind = drawerKind === 'account' ? 'none' : 'account'"
        >
          <User class="h-[18px] w-[18px]" />
        </button>
      </div>
    </header>

    <!-- Main Mobile Content Area -->
    <main class="relative min-h-0 flex-1 overflow-hidden bg-white">
      <!-- Keep FileStation mounted so folder state & scroll position persist when watching a video! -->
      <div v-show="!activeOverlayWindow && activeTab === 'files'" class="h-full w-full">
        <FileStationApp window-id="mobile-files" />
      </div>

      <div v-if="!activeOverlayWindow && activeTab === 'monitor'" class="h-full w-full overflow-y-auto">
        <MonitorApp />
      </div>

      <div v-else-if="!activeOverlayWindow && activeTab === 'apps'" class="h-full w-full overflow-y-auto bg-[#f6f8fa] p-4">
        <div class="mb-3 text-[12px] font-semibold text-[#64748b]">설치된 패키지 및 도구</div>
        <div class="grid grid-cols-3 gap-3">
          <button
            v-for="app in availableApps"
            :key="app.id"
            type="button"
            class="flex cursor-pointer flex-col items-center gap-2 rounded-2xl border border-[#e5e9ef] bg-white p-3.5 text-center shadow-2xs active:scale-[0.98] active:bg-[#f1f5f9]"
            @click="launchMobileApp(app)"
          >
            <DsmAppIcon :app-id="app.id" size="lg" />
            <span class="line-clamp-2 text-[12px] leading-tight font-semibold text-[#1e293b]">
              {{ app.title }}
            </span>
          </button>
        </div>
      </div>

      <div v-else-if="!activeOverlayWindow && activeTab === 'settings'" class="h-full w-full">
        <SettingsApp />
      </div>

      <!-- Full-Screen Overlay for Opened Viewers & Secondary Apps -->
      <div v-if="activeOverlayWindow" class="absolute inset-0 z-20 h-full w-full bg-white">
        <VideoPlayerApp
          v-if="activeOverlayWindow.payload.kind === 'video-player'"
          :window-id="activeOverlayWindow.id"
          :root-id="activeOverlayWindow.payload.rootId"
          :rel-path="activeOverlayWindow.payload.relPath"
          :file-name="activeOverlayWindow.payload.fileName"
        />
        <AudioPlayerApp
          v-else-if="activeOverlayWindow.payload.kind === 'audio-player'"
          :window-id="activeOverlayWindow.id"
          :root-id="activeOverlayWindow.payload.rootId"
          :rel-path="activeOverlayWindow.payload.relPath"
          :file-name="activeOverlayWindow.payload.fileName"
        />
        <ImageViewerApp
          v-else-if="activeOverlayWindow.payload.kind === 'image-viewer'"
          :window-id="activeOverlayWindow.id"
          :root-id="activeOverlayWindow.payload.rootId"
          :rel-path="activeOverlayWindow.payload.relPath"
          :file-name="activeOverlayWindow.payload.fileName"
        />
        <PdfViewerApp
          v-else-if="activeOverlayWindow.payload.kind === 'pdf-viewer'"
          :window-id="activeOverlayWindow.id"
          :root-id="activeOverlayWindow.payload.rootId"
          :rel-path="activeOverlayWindow.payload.relPath"
          :file-name="activeOverlayWindow.payload.fileName"
        />
        <CodeEditorApp
          v-else-if="activeOverlayWindow.payload.kind === 'code-editor'"
          :window-id="activeOverlayWindow.id"
          :root-id="activeOverlayWindow.payload.rootId"
          :rel-path="activeOverlayWindow.payload.relPath"
          :file-name="activeOverlayWindow.payload.fileName"
        />
        <StorageManagerApp v-else-if="activeOverlayWindow.payload.kind === 'storage-manager'" />
        <LogCenterApp v-else-if="activeOverlayWindow.payload.kind === 'log-center'" />
        <ShareManagerApp v-else-if="activeOverlayWindow.payload.kind === 'shares'" />
        <QuickDropApp v-else-if="activeOverlayWindow.payload.kind === 'quick-drop'" />
        <ServiceHubApp v-else-if="activeOverlayWindow.payload.kind === 'service-hub'" />
        <MountManagerApp v-else-if="activeOverlayWindow.payload.kind === 'mounts'" />
        <DockerManagerApp v-else-if="activeOverlayWindow.payload.kind === 'docker'" />
        <WargameRunnerApp
          v-else-if="activeOverlayWindow.payload.kind === 'wargame'"
          :launch-source="activeOverlayWindow.payload.launchSource"
        />
        <WebTerminalApp
          v-else-if="activeOverlayWindow.payload.kind === 'terminal'"
          :initial-target="activeOverlayWindow.payload.initialTarget"
        />
        <FileStationApp
          v-else-if="activeOverlayWindow.payload.kind === 'file-station'"
          :window-id="activeOverlayWindow.id"
          :initial-root-id="activeOverlayWindow.payload.initialRootId"
          :initial-path="activeOverlayWindow.payload.initialPath"
        />
      </div>
    </main>

    <!-- Bottom Tab Navigation Bar (Hidden while watching fullscreen media) -->
    <nav
      v-if="!activeOverlayWindow"
      class="grid shrink-0 grid-cols-4 border-t border-[#e5e9ef] bg-white pb-[env(safe-area-inset-bottom)]"
    >
      <button
        type="button"
        class="flex h-14 cursor-pointer flex-col items-center justify-center gap-0.5 text-[11px] font-medium transition-colors"
        :class="activeTab === 'files' ? 'text-[#0086e5] font-semibold' : 'text-[#64748b]'"
        @click="switchTab('files')"
      >
        <Folder class="h-5 w-5" />
        <span>파일</span>
      </button>

      <button
        type="button"
        class="flex h-14 cursor-pointer flex-col items-center justify-center gap-0.5 text-[11px] font-medium transition-colors"
        :class="activeTab === 'monitor' ? 'text-[#0086e5] font-semibold' : 'text-[#64748b]'"
        @click="switchTab('monitor')"
      >
        <Activity class="h-5 w-5" />
        <span>모니터</span>
      </button>

      <button
        type="button"
        class="flex h-14 cursor-pointer flex-col items-center justify-center gap-0.5 text-[11px] font-medium transition-colors"
        :class="activeTab === 'apps' ? 'text-[#0086e5] font-semibold' : 'text-[#64748b]'"
        @click="switchTab('apps')"
      >
        <LayoutGrid class="h-5 w-5" />
        <span>앱</span>
      </button>

      <button
        type="button"
        class="flex h-14 cursor-pointer flex-col items-center justify-center gap-0.5 text-[11px] font-medium transition-colors"
        :class="activeTab === 'settings' ? 'text-[#0086e5] font-semibold' : 'text-[#64748b]'"
        @click="switchTab('settings')"
      >
        <Settings class="h-5 w-5" />
        <span>제어판</span>
      </button>
    </nav>

    <!-- Bottom Sheets for Tasks / Notifications / Account -->
    <Teleport to="body">
      <div
        v-if="drawerKind !== 'none'"
        class="fixed inset-0 z-[1350] flex flex-col justify-end bg-black/45"
        @click.self="drawerKind = 'none'"
      >
        <!-- Uploads & Background Tasks Sheet -->
        <div
          v-if="drawerKind === 'tasks'"
          class="flex max-h-[75vh] flex-col rounded-t-2xl bg-white pb-[env(safe-area-inset-bottom)] shadow-2xl"
        >
          <div class="flex items-center justify-between border-b border-[#e5e9ef] px-4 py-3">
            <span class="text-[14px] font-semibold text-[#1f2937]">업로드 및 백그라운드 작업</span>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="rounded px-2 py-1 text-[12px] text-[#5a6776] hover:bg-[#eef2f6]"
                @click="tasksStore.clearFinishedUploads(); tasksStore.clearFinishedTasks()"
              >
                완료 지우기
              </button>
              <button type="button" class="p-1 text-[#64748b]" @click="drawerKind = 'none'">
                <X class="h-5 w-5" />
              </button>
            </div>
          </div>
          <div class="min-h-0 flex-1 divide-y divide-[#eef2f6] overflow-y-auto">
            <div
              v-if="tasksStore.uploads.length === 0 && tasksStore.tasks.length === 0"
              class="py-12 text-center text-[13px] text-[#7f8c9a]"
            >
              진행 중인 작업이 없습니다.
            </div>
            <div v-for="up in tasksStore.uploads" :key="up.id" class="space-y-1.5 px-4 py-3">
              <div class="flex items-center justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <div class="truncate text-[13px] font-semibold">{{ up.fileName }}</div>
                  <div class="text-[11.5px] text-[#64748b]">
                    {{ formatBytes(up.uploadedBytes) }} / {{ formatBytes(up.totalBytes) }} ({{ up.percent }}%)
                  </div>
                </div>
                <button
                  v-if="up.status === 'uploading' || up.status === 'queued'"
                  type="button"
                  class="rounded px-2 py-1 text-[11.5px] text-[#d9304f]"
                  @click="tasksStore.cancelUpload(up.id)"
                >
                  취소
                </button>
                <ArrowUpToLine v-else class="h-4 w-4 text-[#2fb344]" />
              </div>
              <div class="h-1.5 w-full overflow-hidden rounded-full bg-[#e6ebf1]">
                <div class="h-full bg-[#0086e5]" :style="{ width: `${up.percent}%` }" />
              </div>
            </div>
            <div v-for="task in tasksStore.tasks" :key="task.id" class="space-y-1.5 px-4 py-3">
              <div class="flex items-center justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <div class="truncate text-[13px] font-semibold">{{ task.title }}</div>
                  <div v-if="task.detail" class="truncate text-[11.5px] text-[#64748b]">{{ task.detail }}</div>
                </div>
                <div class="flex items-center gap-2">
                  <span v-if="task.status === 'running' && task.progress !== null" class="font-mono text-[12px] font-semibold text-[#0086e5]">
                    {{ task.progress }}%
                  </span>
                  <button
                    v-if="task.status === 'running' && task.cancelable"
                    type="button"
                    class="rounded px-2 py-1 text-[11.5px] text-[#d9304f]"
                    @click="tasksStore.cancelTask(task.id)"
                  >
                    취소
                  </button>
                  <button
                    v-if="task.openLabel"
                    type="button"
                    class="rounded px-2 py-1 text-[11.5px] font-medium text-[#0086e5]"
                    @click="tasksStore.openTaskResult(task.id); drawerKind = 'none'"
                  >
                    {{ task.openLabel }}
                  </button>
                  <Loader2 v-if="task.status === 'running'" class="h-4 w-4 animate-spin text-[#0086e5]" />
                  <CheckCircle2 v-else-if="task.status === 'done'" class="h-4 w-4 text-[#2fb344]" />
                  <XCircle v-else class="h-4 w-4 text-[#d9304f]" />
                </div>
              </div>
              <div v-if="task.status === 'running' && task.progress !== null" class="h-1.5 w-full overflow-hidden rounded-full bg-[#e6ebf1]">
                <div class="h-full bg-[#0086e5]" :style="{ width: `${task.progress}%` }" />
              </div>
            </div>
          </div>
        </div>

        <!-- Notifications Sheet -->
        <div
          v-else-if="drawerKind === 'notifs'"
          class="flex max-h-[75vh] flex-col rounded-t-2xl bg-white pb-[env(safe-area-inset-bottom)] shadow-2xl"
        >
          <div class="flex items-center justify-between border-b border-[#e5e9ef] px-4 py-3">
            <span class="text-[14px] font-semibold text-[#1f2937]">알림</span>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded px-2 py-1 text-[12px] text-[#5a6776]"
                @click="handleMarkAllRead"
              >
                <CheckCheck class="h-3.5 w-3.5" />
                모두 읽음
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded px-2 py-1 text-[12px] text-[#5a6776]"
                @click="handleClearNotifications"
              >
                <Trash2 class="h-3.5 w-3.5" />
                비우기
              </button>
              <button type="button" class="p-1 text-[#64748b]" @click="drawerKind = 'none'">
                <X class="h-5 w-5" />
              </button>
            </div>
          </div>
          <div class="min-h-0 flex-1 divide-y divide-[#eef2f6] overflow-y-auto">
            <div v-if="notifications.length === 0" class="py-12 text-center text-[13px] text-[#7f8c9a]">
              새로운 알림이 없습니다.
            </div>
            <div
              v-for="n in notifications"
              :key="n.id"
              class="px-4 py-3"
              :class="n.read ? 'bg-white' : 'bg-[#f0f7ff]'"
            >
              <div class="text-[13px] font-semibold text-[#1f2937]">{{ n.title }}</div>
              <div class="mt-0.5 text-[12px] text-[#5a6776]">{{ n.message }}</div>
            </div>
          </div>
        </div>

        <!-- Account & Mode Sheet -->
        <div
          v-else-if="drawerKind === 'account'"
          class="rounded-t-2xl bg-white p-4 pb-[calc(1rem+env(safe-area-inset-bottom))] shadow-2xl"
        >
          <div class="mb-3 flex items-center justify-between border-b border-[#e5e9ef] pb-3">
            <div>
              <div class="text-[15px] font-semibold text-[#1f2937]">{{ authStore.username }}</div>
              <div class="text-[12px] text-[#64748b]">{{ settingsStore.siteTitle }}</div>
            </div>
            <button type="button" class="p-1 text-[#64748b]" @click="drawerKind = 'none'">
              <X class="h-5 w-5" />
            </button>
          </div>

          <div class="space-y-1.5">
            <button
              type="button"
              class="flex h-11 w-full cursor-pointer items-center gap-3 rounded-xl px-3.5 text-left text-[13.5px] font-medium text-[#334155] active:bg-[#eef2f6]"
              @click="switchToDesktopMode"
            >
              <Monitor class="h-4.5 w-4.5 text-[#0086e5]" />
              <span>데스크톱 화면으로 보기</span>
            </button>

            <button
              type="button"
              class="flex h-11 w-full cursor-pointer items-center gap-3 rounded-xl px-3.5 text-left text-[13.5px] font-medium text-[#d9304f] active:bg-[#fff0f2]"
              @click="handleLogout"
            >
              <LogOut class="h-4.5 w-4.5" />
              <span>로그아웃</span>
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <DsmConfirmModal />
  </div>
</template>
