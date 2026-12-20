<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onUnmounted, ref, watch } from 'vue'
import { Activity, HardDrive, Info, Minus, Plus, X } from 'lucide-vue-next'
import { useAuthStore } from '../../stores/auth'
import {
  DESKTOP_APPS,
  DSM_APP_DRAG_MIME,
  isValidAppId,
  useDesktopStore,
  type AppId,
  type DesktopAppDefinition,
  type DsmAppDragPayload,
} from '../../stores/desktop'
import { useMountsStore } from '../../stores/mounts'
import { useSettingsStore } from '../../stores/settings'
import { api } from '../../api/client'
import type { MonitorSnapshot } from '../../types/api'
import { formatBytes, formatDuration } from '../../utils/format'
import DsmAppIcon from './DsmAppIcon.vue'
import DsmTaskbar from './DsmTaskbar.vue'
import DsmWallpaper from './DsmWallpaper.vue'
import DsmWindow from './DsmWindow.vue'
import DsmConfirmModal from './DsmConfirmModal.vue'

const FileStationApp = defineAsyncComponent(() => import('../../apps/file-station/FileStationApp.vue'))
const VideoPlayerApp = defineAsyncComponent(() => import('../../apps/video-player/VideoPlayerApp.vue'))
const AudioPlayerApp = defineAsyncComponent(() => import('../../apps/audio-player/AudioPlayerApp.vue'))
const ImageViewerApp = defineAsyncComponent(() => import('../../apps/image-viewer/ImageViewerApp.vue'))
const PdfViewerApp = defineAsyncComponent(() => import('../../apps/pdf-viewer/PdfViewerApp.vue'))
const CodeEditorApp = defineAsyncComponent(() => import('../../apps/code-editor/CodeEditorApp.vue'))
const MountManagerApp = defineAsyncComponent(() => import('../../apps/mount-manager/MountManagerApp.vue'))
const DockerManagerApp = defineAsyncComponent(() => import('../../apps/docker-manager/DockerManagerApp.vue'))
const MonitorApp = defineAsyncComponent(() => import('../../apps/monitor/MonitorApp.vue'))
const StorageManagerApp = defineAsyncComponent(() => import('../../apps/storage-manager/StorageManagerApp.vue'))
const LogCenterApp = defineAsyncComponent(() => import('../../apps/log-center/LogCenterApp.vue'))
const WargameRunnerApp = defineAsyncComponent(() => import('../../apps/wargame/WargameRunnerApp.vue'))
const WebTerminalApp = defineAsyncComponent(() => import('../../apps/terminal/WebTerminalApp.vue'))
const ShareManagerApp = defineAsyncComponent(() => import('../../apps/shares/ShareManagerApp.vue'))
const QuickDropApp = defineAsyncComponent(() => import('../../apps/quick-drop/QuickDropApp.vue'))
const ServiceHubApp = defineAsyncComponent(() => import('../../apps/service-hub/ServiceHubApp.vue'))
const SettingsApp = defineAsyncComponent(() => import('../../apps/settings/SettingsApp.vue'))

interface NetPoint {
  readonly rxKBps: number
  readonly txKBps: number
}

const MAX_NET_POINTS = 20

const authStore = useAuthStore()
const desktopStore = useDesktopStore()
const mountsStore = useMountsStore()
const settingsStore = useSettingsStore()

const widgetOpen = ref(true)
const snapshot = ref<MonitorSnapshot | null>(null)
const netHistory = ref<readonly NetPoint[]>([])
const toastMessage = ref('')
let snapshotTimer: ReturnType<typeof setInterval> | null = null
let toastTimer: ReturnType<typeof setTimeout> | null = null

function handleToggleWidget(): void {
  widgetOpen.value = !widgetOpen.value
}

function showToast(msg: string): void {
  toastMessage.value = msg
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toastMessage.value = ''
  }, 4000)
}

async function refreshSnapshot(): Promise<void> {
  try {
    const snap = await api.fetchMonitorSnapshot()
    snapshot.value = snap
    const nextPoint: NetPoint = {
      rxKBps: Math.max(0, snap.netRxBytesPerSec / 1024),
      txKBps: Math.max(0, snap.netTxBytesPerSec / 1024),
    }
    const combined = [...netHistory.value, nextPoint]
    netHistory.value =
      combined.length > MAX_NET_POINTS ? combined.slice(combined.length - MAX_NET_POINTS) : combined
  } catch {
    return
  }
}

function handleVisibilityChange(): void {
  if (!document.hidden && widgetOpen.value) {
    void refreshSnapshot()
  }
}

onMounted(() => {
  void refreshSnapshot()
  document.addEventListener('visibilitychange', handleVisibilityChange)
  snapshotTimer = setInterval(() => {
    if (!widgetOpen.value || document.hidden) return
    void refreshSnapshot()
  }, 3000)
})

watch(widgetOpen, (open) => {
  if (open && !document.hidden) {
    void refreshSnapshot()
  }
})

watch(
  () => mountsStore.version,
  () => {
    void refreshSnapshot()
  },
)

onUnmounted(() => {
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  if (snapshotTimer) clearInterval(snapshotTimer)
  if (toastTimer) clearTimeout(toastTimer)
})

const visibleDesktopApps = computed<readonly DesktopAppDefinition[]>(() => {
  const byId = new Map<AppId, DesktopAppDefinition>()
  for (const app of DESKTOP_APPS) {
    if (
      app.showOnDesktop &&
      (!app.requiresAdmin || authStore.isAdmin) &&
      (!app.requiresPrivate || (authStore.accessTier === 'private' && authStore.isAdmin))
    ) {
      byId.set(app.id, app)
    }
  }
  const ordered: DesktopAppDefinition[] = []
  for (const id of desktopStore.desktopIconIds) {
    const def = byId.get(id)
    if (def) ordered.push(def)
  }
  return ordered
})

const dragOverIconId = ref<AppId | null>(null)
const desktopDropActive = ref(false)
const desktopContextMenu = ref<{
  readonly open: boolean
  readonly x: number
  readonly y: number
  readonly app: DesktopAppDefinition | null
}>({ open: false, x: 0, y: 0, app: null })

function closeDesktopMenu(): void {
  if (desktopContextMenu.value.open) {
    desktopContextMenu.value = { open: false, x: 0, y: 0, app: null }
  }
}

function openDesktopIconMenu(ev: MouseEvent, app: DesktopAppDefinition): void {
  ev.preventDefault()
  ev.stopPropagation()
  const x = Math.min(ev.clientX, window.innerWidth - 190)
  const y = Math.min(ev.clientY, window.innerHeight - 130)
  desktopContextMenu.value = { open: true, x: Math.max(8, x), y: Math.max(48, y), app }
}

function openDesktopBlankMenu(ev: MouseEvent): void {
  if (ev.target !== ev.currentTarget) return
  ev.preventDefault()
  const x = Math.min(ev.clientX, window.innerWidth - 190)
  const y = Math.min(ev.clientY, window.innerHeight - 90)
  desktopContextMenu.value = { open: true, x: Math.max(8, x), y: Math.max(48, y), app: null }
}

function readDragPayload(dt: DataTransfer | null): DsmAppDragPayload | null {
  if (desktopStore.draggingApp) return desktopStore.draggingApp
  if (!dt) return null
  const raw = dt.getData(DSM_APP_DRAG_MIME)
  if (raw) {
    try {
      const parsed: unknown = JSON.parse(raw)
      if (
        typeof parsed === 'object' &&
        parsed !== null &&
        'appId' in parsed &&
        'source' in parsed &&
        isValidAppId(parsed.appId) &&
        (parsed.source === 'desktop' || parsed.source === 'launcher')
      ) {
        return { source: parsed.source, appId: parsed.appId }
      }
    } catch {
      return null
    }
  }
  return null
}

function handleDesktopIconDragStart(ev: DragEvent, app: DesktopAppDefinition): void {
  closeDesktopMenu()
  if (ev.dataTransfer) {
    ev.dataTransfer.setData(
      DSM_APP_DRAG_MIME,
      JSON.stringify({ source: 'desktop', appId: app.id }),
    )
    ev.dataTransfer.setData('text/plain', app.id)
    ev.dataTransfer.effectAllowed = 'move'
  }
  desktopStore.setDraggingApp({ source: 'desktop', appId: app.id })
}

function handleDesktopIconDragOver(ev: DragEvent, targetApp: DesktopAppDefinition): void {
  const payload = readDragPayload(ev.dataTransfer)
  if (!payload) return
  ev.preventDefault()
  ev.stopPropagation()
  if (ev.dataTransfer) {
    ev.dataTransfer.dropEffect = payload.source === 'launcher' ? 'copy' : 'move'
  }
  dragOverIconId.value = targetApp.id
  desktopDropActive.value = false
}

function handleDesktopIconDragLeave(targetApp: DesktopAppDefinition): void {
  if (dragOverIconId.value === targetApp.id) {
    dragOverIconId.value = null
  }
}

function handleDesktopIconDrop(ev: DragEvent, targetApp: DesktopAppDefinition): void {
  const payload = readDragPayload(ev.dataTransfer)
  dragOverIconId.value = null
  desktopDropActive.value = false
  desktopStore.setDraggingApp(null)
  if (!payload) return
  ev.preventDefault()
  ev.stopPropagation()
  if (payload.source === 'launcher') {
    desktopStore.addDesktopIcon(payload.appId, targetApp.id)
    showToast('바탕화면에 바로가기를 추가했습니다.')
    return
  }
  desktopStore.reorderDesktopIcon(payload.appId, targetApp.id)
}

function handleDesktopIconDragEnd(): void {
  dragOverIconId.value = null
  desktopDropActive.value = false
  desktopStore.setDraggingApp(null)
}

function handleDesktopAreaDragOver(ev: DragEvent): void {
  const payload = readDragPayload(ev.dataTransfer)
  if (!payload) return
  ev.preventDefault()
  if (ev.dataTransfer) {
    ev.dataTransfer.dropEffect = payload.source === 'launcher' ? 'copy' : 'move'
  }
  desktopDropActive.value = payload.source === 'launcher'
}

function handleDesktopAreaDragLeave(ev: DragEvent): void {
  const current = ev.currentTarget
  const related = ev.relatedTarget
  if (current instanceof Node && related instanceof Node && current.contains(related)) return
  desktopDropActive.value = false
}

function handleDesktopAreaDrop(ev: DragEvent): void {
  const payload = readDragPayload(ev.dataTransfer)
  dragOverIconId.value = null
  desktopDropActive.value = false
  desktopStore.setDraggingApp(null)
  if (!payload) return
  ev.preventDefault()
  if (payload.source === 'launcher') {
    const already = desktopStore.isOnDesktop(payload.appId)
    desktopStore.addDesktopIcon(payload.appId)
    showToast(already ? '아이콘을 바탕화면 끝으로 이동했습니다.' : '바탕화면에 바로가기를 추가했습니다.')
  }
}

function handleRemoveDesktopIcon(app: DesktopAppDefinition): void {
  closeDesktopMenu()
  desktopStore.removeDesktopIcon(app.id)
  showToast(`'${app.title}' 아이콘을 숨겼습니다. 상단 메인 메뉴에서 드래그해 다시 추가할 수 있습니다.`)
}

function handleResetDesktopIcons(): void {
  closeDesktopMenu()
  desktopStore.resetDesktopIcons()
  showToast('바탕화면 아이콘 배치를 기본값으로 복원했습니다.')
}

function handleLaunchApp(app: DesktopAppDefinition): void {
  if (app.requiresPrivate && authStore.accessTier === 'public') {
    showToast(`${app.title} 앱은 Tailscale 내부 관리망 접속 시에만 실행할 수 있습니다.`)
    return
  }
  switch (app.id) {
    case 'file-station':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'file-station' } })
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
    case 'monitor':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'monitor' } })
      return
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
    case 'settings':
      desktopStore.openWindow({ title: app.title, payload: { kind: 'settings' } })
      return
    case 'video-player':
    case 'audio-player':
    case 'image-viewer':
    case 'pdf-viewer':
    case 'code-editor':
      return
    default: {
      const _exhaustive: never = app.id
      return _exhaustive
    }
  }
}

function clampPercent(value: number): number {
  if (!Number.isFinite(value)) return 0
  return Math.min(100, Math.max(0, value))
}

function diskUsagePercent(total: number, free: number): number {
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, Math.round(((total - free) / total) * 100)))
}

function diskUsedBytes(total: number, free: number): number {
  return Math.max(0, total - free)
}

function formatNetSpeed(bytesPerSec: number): string {
  if (!Number.isFinite(bytesPerSec) || bytesPerSec <= 0) return '0 KB/s'
  const kbps = bytesPerSec / 1024
  if (kbps >= 1024) {
    return `${(kbps / 1024).toFixed(2)} MB/s`
  }
  return `${kbps.toFixed(1)} KB/s`
}

const netMaxKBps = computed<number>(() => {
  let maxVal = 10
  for (const pt of netHistory.value) {
    if (pt.rxKBps > maxVal) maxVal = pt.rxKBps
    if (pt.txKBps > maxVal) maxVal = pt.txKBps
  }
  return maxVal * 1.15
})

function buildSparkline(values: readonly number[], maxVal: number, width: number, height: number): string {
  if (values.length === 0) return ''
  const safeMax = maxVal > 0 ? maxVal : 1
  const pad = 2
  const usableW = width - pad * 2
  const usableH = height - pad * 2
  const stepX = MAX_NET_POINTS > 1 ? usableW / (MAX_NET_POINTS - 1) : usableW
  const startOffset = MAX_NET_POINTS - values.length

  if (values.length === 1) {
    const v = values[0] ?? 0
    const y = height - pad - Math.min(1, Math.max(0, v / safeMax)) * usableH
    return `${pad.toFixed(1)},${y.toFixed(1)} ${(width - pad).toFixed(1)},${y.toFixed(1)}`
  }

  return values
    .map((v, idx) => {
      const x = pad + (startOffset + idx) * stepX
      const y = height - pad - Math.min(1, Math.max(0, v / safeMax)) * usableH
      return `${x.toFixed(1)},${y.toFixed(1)}`
    })
    .join(' ')
}

const rxSparkline = computed<string>(() =>
  buildSparkline(
    netHistory.value.map((p) => p.rxKBps),
    netMaxKBps.value,
    220,
    56,
  ),
)

const txSparkline = computed<string>(() =>
  buildSparkline(
    netHistory.value.map((p) => p.txKBps),
    netMaxKBps.value,
    220,
    56,
  ),
)
</script>

<template>
  <div class="relative flex h-full w-full flex-col overflow-hidden bg-[#061325]">
    <DsmWallpaper
      :theme="settingsStore.wallpaperPreset"
      :custom-url="settingsStore.wallpaperMode === 'custom' ? settingsStore.customWallpaperUrl : null"
    />

    <DsmTaskbar
      :widget-open="widgetOpen"
      @launch-app="handleLaunchApp"
      @toggle-widget="handleToggleWidget"
    />

    <main
      class="relative flex-1 overflow-hidden pt-[41px]"
      @click="closeDesktopMenu"
      @contextmenu="openDesktopBlankMenu"
      @dragover="handleDesktopAreaDragOver"
      @dragleave="handleDesktopAreaDragLeave"
      @drop="handleDesktopAreaDrop"
    >
      <div
        v-if="desktopDropActive"
        class="pointer-events-none fixed top-[54px] left-1/2 z-[900] -translate-x-1/2 rounded-full border border-[#38bdf8]/70 bg-[#0c4a6e]/90 px-4 py-1.5 text-[12px] font-medium text-white shadow-lg backdrop-blur-md"
      >
        여기에 놓아 바탕화면에 바로가기 추가
      </div>

      <!-- Synology DSM 7 Left-aligned Vertical-first Desktop Icon Grid -->
      <div
        class="inline-grid h-full grid-flow-col auto-cols-[102px] grid-rows-[repeat(auto-fill,114px)] content-start gap-x-1.5 gap-y-1 p-3.5"
        :class="snapshot && widgetOpen ? 'max-w-full md:max-w-[calc(100%-356px)]' : 'max-w-full'"
        @contextmenu="openDesktopBlankMenu"
      >
        <div
          v-for="app in visibleDesktopApps"
          :key="app.id"
          draggable="true"
          class="group relative flex min-h-[106px] w-[96px] cursor-pointer select-none flex-col items-center justify-start gap-1.5 rounded-[6px] border px-1.5 pt-2 pb-2.5 transition-all"
          :class="
            dragOverIconId === app.id
              ? 'scale-105 border-[#38bdf8] bg-white/24 ring-2 ring-[#38bdf8]/60'
              : 'border-transparent hover:border-white/20 hover:bg-white/14 active:bg-white/22'
          "
          @click="handleLaunchApp(app)"
          @contextmenu="openDesktopIconMenu($event, app)"
          @dragstart="handleDesktopIconDragStart($event, app)"
          @dragover="handleDesktopIconDragOver($event, app)"
          @dragleave="handleDesktopIconDragLeave(app)"
          @drop="handleDesktopIconDrop($event, app)"
          @dragend="handleDesktopIconDragEnd"
        >
          <button
            type="button"
            class="absolute top-1 right-1 z-10 flex h-4.5 w-4.5 cursor-pointer items-center justify-center rounded-full bg-black/55 text-white/90 opacity-0 transition-opacity hover:bg-[#e0314b] group-hover:opacity-100"
            title="바탕화면에서 숨기기"
            @click.stop="handleRemoveDesktopIcon(app)"
          >
            <X class="h-3 w-3" />
          </button>
          <div class="relative shrink-0 transition-transform duration-150 group-hover:scale-105">
            <DsmAppIcon :app-id="app.id" size="lg" />
          </div>
          <span class="dsm-icon-label w-full break-keep text-center text-[11.5px] leading-[1.35] font-medium text-white">
            {{ app.title }}
          </span>
        </div>
      </div>

      <!-- Desktop Icon / Blank Area Context Menu -->
      <div
        v-if="desktopContextMenu.open"
        class="fixed z-[1210] w-44 overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white py-1 text-[12px] text-[#333f4d] shadow-[0_12px_32px_rgba(0,0,0,0.28)]"
        :style="{ left: `${desktopContextMenu.x}px`, top: `${desktopContextMenu.y}px` }"
        @click.stop
      >
        <template v-if="desktopContextMenu.app">
          <button
            type="button"
            class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left hover:bg-[#eef2f6]"
            @click="handleLaunchApp(desktopContextMenu.app); closeDesktopMenu()"
          >
            <span>열기</span>
          </button>
          <button
            type="button"
            class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[#d9304f] hover:bg-[#fff0f2]"
            @click="handleRemoveDesktopIcon(desktopContextMenu.app)"
          >
            <span>바탕화면에서 숨기기</span>
          </button>
          <div class="my-1 border-t border-[#eef2f6]" />
        </template>
        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left hover:bg-[#eef2f6]"
          @click="handleResetDesktopIcons"
        >
          <span>아이콘 기본 배치 복원</span>
        </button>
      </div>

      <!-- Official Synology DSM 7 Dark-Framed White Widget Container -->
      <aside
        v-if="snapshot && widgetOpen"
        class="pointer-events-auto absolute top-[55px] right-4 hidden w-[332px] flex-col overflow-hidden rounded-[5px] border border-white/15 bg-[#3c4551]/92 p-1.5 shadow-[0_16px_42px_rgba(0,0,0,0.45)] backdrop-blur-md md:flex"
      >
        <!-- Dark Widget Frame Header -->
        <div class="flex items-center justify-between px-1.5 pt-0.5 pb-2 text-white/75">
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded hover:bg-white/15 hover:text-white"
            title="설정"
            @click="desktopStore.openWindow({ title: '설정', payload: { kind: 'settings' } })"
          >
            <Plus class="h-4 w-4" />
          </button>
          <div class="flex items-center gap-0.5">
            <button
              type="button"
              class="flex h-6 w-6 cursor-pointer items-center justify-center rounded hover:bg-white/15 hover:text-white"
              title="위젯 숨기기"
              @click="widgetOpen = false"
            >
              <Minus class="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              class="flex h-6 w-6 cursor-pointer items-center justify-center rounded hover:bg-white/15 hover:text-white"
              title="닫기"
              @click="widgetOpen = false"
            >
              <X class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>

        <!-- Stacked White Widget Cards -->
        <div class="flex max-h-[calc(100vh-120px)] flex-col gap-2 overflow-y-auto">
          <!-- Card 1: System Health -->
          <div class="rounded-[4px] bg-white px-4 py-3.5 text-[#333f4d] shadow-xs">
            <div class="flex items-center gap-2 text-[13px] font-semibold text-[#2b3643]">
              <span class="flex h-4.5 w-4.5 items-center justify-center rounded-full bg-[#0086e5] text-white">
                <Info class="h-3 w-3" />
              </span>
              <span>시스템 상태</span>
            </div>

            <div class="mt-3 flex items-center gap-3.5">
              <div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#3ec253] text-white shadow-xs">
                <svg
                  viewBox="0 0 20 20"
                  class="h-6.5 w-6.5"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.4"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                >
                  <path d="M4.5 10.5l3.5 3.5 7.5-8" />
                </svg>
              </div>
              <div class="min-w-0">
                <div class="text-[19px] leading-tight font-semibold text-[#2fb344]">정상</div>
                <div class="mt-0.5 text-[12px] text-[#5a6776]">서버가 정상적으로 작동하고 있습니다.</div>
              </div>
            </div>

            <div class="mt-3.5 space-y-1.5 border-t border-[#eef2f6] pt-3 text-[12.5px]">
              <div class="flex items-center justify-between gap-2">
                <span class="font-medium text-[#5a6776]">서버 이름</span>
                <span class="truncate font-mono text-[#2b3643]">{{ snapshot.hostname || settingsStore.siteTitle }}</span>
              </div>
              <div class="flex items-center justify-between gap-2">
                <span class="font-medium text-[#5a6776]">시스템</span>
                <span class="font-mono text-[#2b3643]">{{ snapshot.os }} · {{ snapshot.cpuPerCore.length }}코어</span>
              </div>
              <div class="flex items-center justify-between gap-2">
                <span class="font-medium text-[#5a6776]">가동 시간</span>
                <span class="font-mono tabular-nums text-[#2b3643]">{{ formatDuration(snapshot.uptimeSeconds) }}</span>
              </div>
            </div>
          </div>

          <!-- Card 2: Resource Monitor with Live Network Sparkline -->
          <button
            type="button"
            class="w-full cursor-pointer rounded-[4px] bg-white px-4 py-3.5 text-left text-[#333f4d] shadow-xs transition hover:bg-[#fafcff]"
            @click="desktopStore.openWindow({ title: '리소스 모니터', payload: { kind: 'monitor' } })"
          >
            <div class="mb-3 flex items-center justify-between">
              <div class="flex items-center gap-2 text-[13px] font-semibold text-[#2b3643]">
                <span class="flex h-4.5 w-4.5 items-center justify-center rounded-[3px] bg-[#3c4551] text-white">
                  <Activity class="h-3 w-3" />
                </span>
                <span>리소스 모니터</span>
              </div>
              <span class="text-[11.5px] font-medium text-[#0086e5]">열기</span>
            </div>

            <div class="space-y-2.5 text-[12px]">
              <div class="flex items-center gap-2.5">
                <span class="w-11 shrink-0 font-semibold text-[#5a6776]">CPU</span>
                <div class="h-2 flex-1 overflow-hidden rounded-[2px] bg-[#e6ebf1]">
                  <div
                    class="h-full transition-all duration-300"
                    :class="clampPercent(snapshot.cpuTotalPercent) >= 85 ? 'bg-[#e0314b]' : 'bg-[#0086e5]'"
                    :style="{ width: `${clampPercent(snapshot.cpuTotalPercent)}%` }"
                  />
                </div>
                <span class="w-10 shrink-0 text-right font-mono tabular-nums text-[#333f4d]">
                  {{ Math.round(clampPercent(snapshot.cpuTotalPercent)) }}%
                </span>
              </div>

              <div class="flex items-center gap-2.5">
                <span class="w-11 shrink-0 font-semibold text-[#5a6776]">RAM</span>
                <div class="h-2 flex-1 overflow-hidden rounded-[2px] bg-[#e6ebf1]">
                  <div
                    class="h-full transition-all duration-300"
                    :class="clampPercent(snapshot.memUsedPercent) >= 85 ? 'bg-[#f59e0b]' : 'bg-[#0086e5]'"
                    :style="{ width: `${clampPercent(snapshot.memUsedPercent)}%` }"
                  />
                </div>
                <span class="w-10 shrink-0 text-right font-mono tabular-nums text-[#333f4d]">
                  {{ Math.round(clampPercent(snapshot.memUsedPercent)) }}%
                </span>
              </div>

              <div class="flex items-center justify-between pt-0.5 text-[11.5px] tabular-nums">
                <span class="font-semibold text-[#5a6776]">네트워크</span>
                <div class="flex items-center gap-3 font-mono">
                  <span class="text-[#0086e5]">↓ {{ formatNetSpeed(snapshot.netRxBytesPerSec) }}</span>
                  <span class="text-[#2fb344]">↑ {{ formatNetSpeed(snapshot.netTxBytesPerSec) }}</span>
                </div>
              </div>

              <!-- DSM 7 Mini Live Sparkline Chart -->
              <div class="mt-1 h-[72px] w-full overflow-hidden rounded-[3px] border border-[#e5e9ef] bg-[#fafbfc]">
                <svg viewBox="0 0 220 56" preserveAspectRatio="none" class="h-full w-full">
                  <line x1="0" y1="14" x2="220" y2="14" stroke="#edf1f5" stroke-width="1" />
                  <line x1="0" y1="28" x2="220" y2="28" stroke="#edf1f5" stroke-width="1" />
                  <line x1="0" y1="42" x2="220" y2="42" stroke="#edf1f5" stroke-width="1" />
                  <polyline
                    v-if="rxSparkline"
                    :points="rxSparkline"
                    fill="none"
                    stroke="#0086e5"
                    stroke-width="1.6"
                    stroke-linejoin="round"
                  />
                  <polyline
                    v-if="txSparkline"
                    :points="txSparkline"
                    fill="none"
                    stroke="#2fb344"
                    stroke-width="1.6"
                    stroke-linejoin="round"
                  />
                </svg>
              </div>
            </div>
          </button>

          <!-- Card 3: Storage -->
          <button
            type="button"
            class="w-full cursor-pointer rounded-[4px] bg-white px-4 py-3.5 text-left text-[#333f4d] shadow-xs transition hover:bg-[#fafcff]"
            @click="desktopStore.openWindow({ title: '저장소 관리자', payload: { kind: 'storage-manager' } })"
          >
            <div class="mb-2.5 flex items-center justify-between">
              <div class="flex items-center gap-2 text-[13px] font-semibold text-[#2b3643]">
                <span class="flex h-4.5 w-4.5 items-center justify-center rounded-[3px] bg-[#0ea5a0] text-white">
                  <HardDrive class="h-3 w-3" />
                </span>
                <span>스토리지</span>
              </div>
              <span class="text-[11.5px] font-medium text-[#0086e5]">관리</span>
            </div>

            <div class="space-y-2.5 text-[12px]">
              <div v-for="disk in snapshot.disks" :key="disk.id">
                <div class="flex items-center justify-between gap-2">
                  <span class="truncate font-medium text-[#333f4d]">{{ disk.name }}</span>
                  <span class="shrink-0 font-mono tabular-nums text-[#5a6776]">
                    {{ diskUsagePercent(disk.totalBytes, disk.freeBytes) }}%
                  </span>
                </div>
                <div class="mt-1 mb-1 h-2 w-full overflow-hidden rounded-[2px] bg-[#e6ebf1]">
                  <div
                    class="h-full transition-all"
                    :class="diskUsagePercent(disk.totalBytes, disk.freeBytes) > 85 ? 'bg-[#f59e0b]' : 'bg-[#0086e5]'"
                    :style="{ width: `${diskUsagePercent(disk.totalBytes, disk.freeBytes)}%` }"
                  />
                </div>
                <div class="text-[11px] tabular-nums text-[#7f8c9a]">
                  {{ formatBytes(diskUsedBytes(disk.totalBytes, disk.freeBytes)) }} / {{ formatBytes(disk.totalBytes) }}
                </div>
              </div>
            </div>
          </button>
        </div>
      </aside>

      <DsmWindow
        v-for="win in desktopStore.windows"
        :key="win.id"
        :win="win"
        :is-active="desktopStore.activeWindowId === win.id"
      >
        <FileStationApp
          v-if="win.payload.kind === 'file-station'"
          :window-id="win.id"
          :initial-root-id="win.payload.initialRootId"
          :initial-path="win.payload.initialPath"
        />
        <VideoPlayerApp
          v-else-if="win.payload.kind === 'video-player'"
          :window-id="win.id"
          :root-id="win.payload.rootId"
          :rel-path="win.payload.relPath"
          :file-name="win.payload.fileName"
        />
        <AudioPlayerApp
          v-else-if="win.payload.kind === 'audio-player'"
          :window-id="win.id"
          :root-id="win.payload.rootId"
          :rel-path="win.payload.relPath"
          :file-name="win.payload.fileName"
        />
        <ImageViewerApp
          v-else-if="win.payload.kind === 'image-viewer'"
          :window-id="win.id"
          :root-id="win.payload.rootId"
          :rel-path="win.payload.relPath"
          :file-name="win.payload.fileName"
        />
        <PdfViewerApp
          v-else-if="win.payload.kind === 'pdf-viewer'"
          :window-id="win.id"
          :root-id="win.payload.rootId"
          :rel-path="win.payload.relPath"
          :file-name="win.payload.fileName"
        />
        <CodeEditorApp
          v-else-if="win.payload.kind === 'code-editor'"
          :window-id="win.id"
          :root-id="win.payload.rootId"
          :rel-path="win.payload.relPath"
          :file-name="win.payload.fileName"
        />
        <MountManagerApp v-else-if="win.payload.kind === 'mounts'" />
        <DockerManagerApp v-else-if="win.payload.kind === 'docker'" />
        <MonitorApp v-else-if="win.payload.kind === 'monitor'" />
        <StorageManagerApp v-else-if="win.payload.kind === 'storage-manager'" />
        <LogCenterApp v-else-if="win.payload.kind === 'log-center'" />
        <WargameRunnerApp
          v-else-if="win.payload.kind === 'wargame'"
          :launch-source="win.payload.launchSource"
        />
        <WebTerminalApp
          v-else-if="win.payload.kind === 'terminal'"
          :initial-target="win.payload.initialTarget"
        />
        <ShareManagerApp v-else-if="win.payload.kind === 'shares'" />
        <QuickDropApp v-else-if="win.payload.kind === 'quick-drop'" />
        <ServiceHubApp v-else-if="win.payload.kind === 'service-hub'" />
        <SettingsApp v-else-if="win.payload.kind === 'settings'" />
      </DsmWindow>

      <div
        v-if="toastMessage"
        class="fixed bottom-5 left-1/2 z-[1100] -translate-x-1/2 rounded-[5px] border border-white/15 bg-[#232b36]/92 px-4 py-2 text-[12px] font-medium text-white shadow-xl backdrop-blur-md"
      >
        {{ toastMessage }}
      </div>

      <DsmConfirmModal />
    </main>
  </div>
</template>
