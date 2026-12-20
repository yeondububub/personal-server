import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export type AppId =
  | 'file-station'
  | 'video-player'
  | 'audio-player'
  | 'image-viewer'
  | 'pdf-viewer'
  | 'code-editor'
  | 'mounts'
  | 'docker'
  | 'wargame'
  | 'terminal'
  | 'monitor'
  | 'storage-manager'
  | 'log-center'
  | 'shares'
  | 'quick-drop'
  | 'service-hub'
  | 'settings'

export interface WargameLaunchSource {
  readonly rootId: string
  readonly relPath: string
  readonly name: string
  readonly nonce: number
}

export interface TerminalLaunchTarget {
  readonly kind: 'host' | 'docker'
  readonly container?: string
  readonly label?: string
  readonly nonce: number
}

export type WindowPayload =
  | { readonly kind: 'file-station'; readonly initialRootId?: string; readonly initialPath?: string }
  | { readonly kind: 'video-player'; readonly rootId: string; readonly relPath: string; readonly fileName: string }
  | { readonly kind: 'audio-player'; readonly rootId: string; readonly relPath: string; readonly fileName: string }
  | { readonly kind: 'image-viewer'; readonly rootId: string; readonly relPath: string; readonly fileName: string }
  | { readonly kind: 'pdf-viewer'; readonly rootId: string; readonly relPath: string; readonly fileName: string }
  | { readonly kind: 'code-editor'; readonly rootId: string; readonly relPath: string; readonly fileName: string }
  | { readonly kind: 'mounts' }
  | { readonly kind: 'docker' }
  | { readonly kind: 'wargame'; readonly launchSource?: WargameLaunchSource }
  | { readonly kind: 'terminal'; readonly initialTarget?: TerminalLaunchTarget }
  | { readonly kind: 'monitor' }
  | { readonly kind: 'storage-manager' }
  | { readonly kind: 'log-center' }
  | { readonly kind: 'shares' }
  | { readonly kind: 'quick-drop' }
  | { readonly kind: 'service-hub' }
  | { readonly kind: 'settings' }

export interface DesktopAppDefinition {
  readonly id: AppId
  readonly title: string
  readonly subtitle: string
  readonly requiresPrivate: boolean
  readonly requiresAdmin?: boolean
  readonly showOnDesktop: boolean
  readonly defaultWidth: number
  readonly defaultHeight: number
}

const FILE_STATION_APP: DesktopAppDefinition = {
  id: 'file-station',
  title: 'File Station',
  subtitle: '공유 폴더 및 파일 관리',
  requiresPrivate: false,
  showOnDesktop: true,
  defaultWidth: 960,
  defaultHeight: 620,
}

export const DESKTOP_APPS: readonly DesktopAppDefinition[] = [
  FILE_STATION_APP,
  {
    id: 'video-player',
    title: 'Media Player',
    subtitle: '영상 스트리밍 플레이어',
    requiresPrivate: false,
    showOnDesktop: false,
    defaultWidth: 900,
    defaultHeight: 560,
  },
  {
    id: 'audio-player',
    title: '오디오 플레이어',
    subtitle: '음악 및 오디오 재생',
    requiresPrivate: false,
    showOnDesktop: false,
    defaultWidth: 460,
    defaultHeight: 500,
  },
  {
    id: 'image-viewer',
    title: '이미지 뷰어',
    subtitle: '이미지 미리보기 및 확대/회전',
    requiresPrivate: false,
    showOnDesktop: false,
    defaultWidth: 880,
    defaultHeight: 600,
  },
  {
    id: 'pdf-viewer',
    title: 'PDF 뷰어',
    subtitle: 'PDF 문서 보기 및 탐색',
    requiresPrivate: false,
    showOnDesktop: false,
    defaultWidth: 920,
    defaultHeight: 660,
  },
  {
    id: 'code-editor',
    title: '텍스트 편집기',
    subtitle: '코드 및 설정 파일 편집',
    requiresPrivate: false,
    showOnDesktop: false,
    defaultWidth: 880,
    defaultHeight: 600,
  },
  {
    id: 'mounts',
    title: '마운트 관리',
    subtitle: '서버 로컬 폴더 마운트 및 권한',
    requiresPrivate: true,
    showOnDesktop: true,
    defaultWidth: 820,
    defaultHeight: 560,
  },
  {
    id: 'docker',
    title: 'Docker 관리',
    subtitle: '컨테이너 · 이미지 · Compose 스택',
    requiresPrivate: true,
    showOnDesktop: true,
    defaultWidth: 980,
    defaultHeight: 640,
  },
  {
    id: 'wargame',
    title: 'Wargame Runner',
    subtitle: 'Docker 워게임 자동 실행기',
    requiresPrivate: true,
    showOnDesktop: true,
    defaultWidth: 860,
    defaultHeight: 560,
  },
  {
    id: 'terminal',
    title: '터미널',
    subtitle: '호스트 및 컨테이너 쉘',
    requiresPrivate: true,
    showOnDesktop: true,
    defaultWidth: 820,
    defaultHeight: 520,
  },
  {
    id: 'monitor',
    title: '리소스 모니터',
    subtitle: '실시간 CPU, 메모리, 네트워크 및 볼륨',
    requiresPrivate: false,
    showOnDesktop: true,
    defaultWidth: 840,
    defaultHeight: 560,
  },
  {
    id: 'storage-manager',
    title: '저장소 관리자',
    subtitle: '디스크 베이 · 볼륨 · S.M.A.R.T. 상태',
    requiresPrivate: false,
    requiresAdmin: true,
    showOnDesktop: true,
    defaultWidth: 920,
    defaultHeight: 610,
  },
  {
    id: 'log-center',
    title: '로그 센터',
    subtitle: '파일 감사 로그 및 systemd 서비스 로그',
    requiresPrivate: false,
    requiresAdmin: true,
    showOnDesktop: true,
    defaultWidth: 880,
    defaultHeight: 560,
  },
  {
    id: 'shares',
    title: '공유 링크 관리',
    subtitle: '외부 공유 링크 및 파일 업로드 요청 관리',
    requiresPrivate: false,
    showOnDesktop: true,
    defaultWidth: 820,
    defaultHeight: 520,
  },
  {
    id: 'quick-drop',
    title: 'Notes',
    subtitle: '간단한 메모 · 링크 · 텍스트 저장',
    requiresPrivate: false,
    showOnDesktop: true,
    defaultWidth: 680,
    defaultHeight: 560,
  },
  {
    id: 'service-hub',
    title: '서비스 런처',
    subtitle: '외부 Docker · 셀프호스팅 웹 서비스 허브',
    requiresPrivate: false,
    showOnDesktop: true,
    defaultWidth: 820,
    defaultHeight: 560,
  },
  {
    id: 'settings',
    title: '설정',
    subtitle: '제어판 · 네트워크 · 방화벽 · 사용자 및 개인화',
    requiresPrivate: false,
    showOnDesktop: true,
    defaultWidth: 920,
    defaultHeight: 620,
  },
]

export interface WindowInstance {
  id: string
  appId: AppId
  title: string
  payload: WindowPayload
  x: number
  y: number
  width: number
  height: number
  minimized: boolean
  maximized: boolean
  zIndex: number
}

const WINDOW_BASE_Z_INDEX = 20
const DESKTOP_ICONS_STORAGE_KEY = 'ps_desktop_icons_v1'

export const DSM_APP_DRAG_MIME = 'application/x-dsm-app'

export interface DsmAppDragPayload {
  readonly source: 'desktop' | 'launcher'
  readonly appId: AppId
}

export function isValidAppId(val: unknown): val is AppId {
  return typeof val === 'string' && DESKTOP_APPS.some((a) => a.id === val)
}

function defaultDesktopIconIds(): AppId[] {
  return DESKTOP_APPS.filter((a) => a.showOnDesktop).map((a) => a.id)
}

function loadSavedDesktopIconIds(): AppId[] {
  if (typeof window === 'undefined') return defaultDesktopIconIds()
  try {
    const raw = window.localStorage.getItem(DESKTOP_ICONS_STORAGE_KEY)
    if (!raw) return defaultDesktopIconIds()
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return defaultDesktopIconIds()
    const valid = parsed.filter((item): item is AppId => isValidAppId(item))
    const unique: AppId[] = []
    for (const id of valid) {
      if (!unique.includes(id)) unique.push(id)
    }
    return unique
  } catch {
    return defaultDesktopIconIds()
  }
}

function saveDesktopIconIds(ids: readonly AppId[]): void {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(DESKTOP_ICONS_STORAGE_KEY, JSON.stringify(ids))
  } catch {
    // Ignore storage quota errors
  }
}

export const useDesktopStore = defineStore('desktop', () => {
  const windows = ref<WindowInstance[]>([])
  const counter = ref(1)
  const desktopIconIds = ref<AppId[]>(loadSavedDesktopIconIds())
  const draggingApp = ref<DsmAppDragPayload | null>(null)
  const closeGuards = new Map<string, () => Promise<boolean>>()

  function setWindowCloseGuard(windowId: string, guard: (() => Promise<boolean>) | null): void {
    if (guard) {
      closeGuards.set(windowId, guard)
    } else {
      closeGuards.delete(windowId)
    }
  }

  function setDraggingApp(payload: DsmAppDragPayload | null): void {
    draggingApp.value = payload
  }

  function isOnDesktop(appId: AppId): boolean {
    return desktopIconIds.value.includes(appId)
  }

  function addDesktopIcon(appId: AppId, beforeId?: AppId): void {
    const next = desktopIconIds.value.filter((id) => id !== appId)
    if (beforeId) {
      const idx = next.indexOf(beforeId)
      if (idx !== -1) {
        next.splice(idx, 0, appId)
      } else {
        next.push(appId)
      }
    } else {
      next.push(appId)
    }
    desktopIconIds.value = next
    saveDesktopIconIds(next)
  }

  function reorderDesktopIcon(fromId: AppId, toId: AppId): void {
    if (fromId === toId) return
    const next = desktopIconIds.value.slice()
    const fromIdx = next.indexOf(fromId)
    const toIdx = next.indexOf(toId)
    if (fromIdx === -1 || toIdx === -1) return
    const [moved] = next.splice(fromIdx, 1)
    if (!moved) return
    next.splice(toIdx, 0, moved)
    desktopIconIds.value = next
    saveDesktopIconIds(next)
  }

  function removeDesktopIcon(appId: AppId): void {
    const next = desktopIconIds.value.filter((id) => id !== appId)
    desktopIconIds.value = next
    saveDesktopIconIds(next)
  }

  function resetDesktopIcons(): void {
    const next = defaultDesktopIconIds()
    desktopIconIds.value = next
    saveDesktopIconIds(next)
  }

  function normalizeWindowZIndices(topWindowId?: string): void {
    const ordered = [...windows.value].sort((a, b) => a.zIndex - b.zIndex)
    if (topWindowId) {
      const idx = ordered.findIndex((w) => w.id === topWindowId)
      if (idx !== -1) {
        const [target] = ordered.splice(idx, 1)
        if (target) {
          ordered.push(target)
        }
      }
    }
    ordered.forEach((w, index) => {
      w.zIndex = WINDOW_BASE_Z_INDEX + index
    })
  }

  const activeWindowId = computed<string | null>(() => {
    let top: WindowInstance | null = null
    for (const w of windows.value) {
      if (w.minimized) continue
      if (!top || w.zIndex > top.zIndex) {
        top = w
      }
    }
    return top ? top.id : null
  })

  function findAppDef(appId: AppId): DesktopAppDefinition {
    const found = DESKTOP_APPS.find((a) => a.id === appId)
    return found ?? FILE_STATION_APP
  }

  function focusWindow(windowId: string): void {
    const win = windows.value.find((w) => w.id === windowId)
    if (!win) return
    if (!win.minimized && activeWindowId.value === windowId) return
    win.minimized = false
    normalizeWindowZIndices(windowId)
  }

  function openWindow(params: { readonly title?: string; readonly payload: WindowPayload }): string {
    const appId = params.payload.kind
    const def = findAppDef(appId)

    const existing = windows.value.find((w) => {
      if (w.payload.kind !== params.payload.kind) return false
      switch (params.payload.kind) {
        case 'mounts':
        case 'docker':
        case 'wargame':
        case 'terminal':
        case 'monitor':
        case 'storage-manager':
        case 'log-center':
        case 'shares':
        case 'quick-drop':
        case 'service-hub':
        case 'settings':
          return true
        case 'video-player':
          return (
            w.payload.kind === 'video-player' &&
            w.payload.rootId === params.payload.rootId &&
            w.payload.relPath === params.payload.relPath
          )
        case 'audio-player':
          return (
            w.payload.kind === 'audio-player' &&
            w.payload.rootId === params.payload.rootId &&
            w.payload.relPath === params.payload.relPath
          )
        case 'image-viewer':
          return (
            w.payload.kind === 'image-viewer' &&
            w.payload.rootId === params.payload.rootId &&
            w.payload.relPath === params.payload.relPath
          )
        case 'pdf-viewer':
          return (
            w.payload.kind === 'pdf-viewer' &&
            w.payload.rootId === params.payload.rootId &&
            w.payload.relPath === params.payload.relPath
          )
        case 'code-editor':
          return (
            w.payload.kind === 'code-editor' &&
            w.payload.rootId === params.payload.rootId &&
            w.payload.relPath === params.payload.relPath
          )
        case 'file-station':
          return false
        default: {
          const _exhaustive: never = params.payload
          return _exhaustive
        }
      }
    })

    if (existing) {
      if (params.payload.kind === 'wargame' && params.payload.launchSource) {
        existing.payload = params.payload
      } else if (params.payload.kind === 'terminal' && params.payload.initialTarget) {
        existing.payload = params.payload
      }
      focusWindow(existing.id)
      return existing.id
    }

    const offset = (windows.value.length % 6) * 28
    const maxW = Math.max(360, window.innerWidth - 40)
    const maxH = Math.max(320, window.innerHeight - 76)
    const width = Math.min(def.defaultWidth, maxW)
    const height = Math.min(def.defaultHeight, maxH)
    const x = Math.max(16, Math.min(96 + offset, window.innerWidth - width - 16))
    const y = Math.max(44, Math.min(56 + offset, window.innerHeight - height - 20))

    const id = `win-${counter.value++}`
    windows.value.push({
      id,
      appId,
      title: params.title ?? def.title,
      payload: params.payload,
      x,
      y,
      width,
      height,
      minimized: false,
      maximized: false,
      zIndex: WINDOW_BASE_Z_INDEX + windows.value.length,
    })
    normalizeWindowZIndices(id)
    return id
  }

  function closeWindow(windowId: string): void {
    closeGuards.delete(windowId)
    windows.value = windows.value.filter((w) => w.id !== windowId)
    normalizeWindowZIndices()
  }

  async function requestCloseWindow(windowId: string): Promise<void> {
    const guard = closeGuards.get(windowId)
    if (guard) {
      const ok = await guard()
      if (!ok) return
    }
    closeWindow(windowId)
  }

  function toggleMinimize(windowId: string): void {
    const win = windows.value.find((w) => w.id === windowId)
    if (!win) return
    if (win.minimized) {
      focusWindow(windowId)
    } else if (activeWindowId.value === windowId) {
      win.minimized = true
    } else {
      focusWindow(windowId)
    }
  }

  function minimizeWindow(windowId: string): void {
    const win = windows.value.find((w) => w.id === windowId)
    if (win) {
      win.minimized = true
    }
  }

  function toggleShowDesktop(): void {
    const hasVisible = windows.value.some((w) => !w.minimized)
    for (const w of windows.value) {
      w.minimized = hasVisible
    }
  }

  function toggleMaximize(windowId: string): void {
    const win = windows.value.find((w) => w.id === windowId)
    if (!win) return
    win.maximized = !win.maximized
    focusWindow(windowId)
  }

  function updateBounds(params: {
    readonly windowId: string
    readonly x: number
    readonly y: number
    readonly width: number
    readonly height: number
  }): void {
    const win = windows.value.find((w) => w.id === params.windowId)
    if (!win || win.maximized) return
    win.x = params.x
    win.y = params.y
    win.width = params.width
    win.height = params.height
  }

  function setWindowTitle(params: { readonly windowId: string; readonly title: string }): void {
    const win = windows.value.find((w) => w.id === params.windowId)
    if (win) {
      win.title = params.title
    }
  }

  function resetAll(): void {
    closeGuards.clear()
    windows.value = []
  }

  return {
    windows,
    activeWindowId,
    desktopIconIds,
    draggingApp,
    setDraggingApp,
    isOnDesktop,
    addDesktopIcon,
    reorderDesktopIcon,
    removeDesktopIcon,
    resetDesktopIcons,
    openWindow,
    focusWindow,
    closeWindow,
    requestCloseWindow,
    setWindowCloseGuard,
    toggleMinimize,
    minimizeWindow,
    toggleShowDesktop,
    toggleMaximize,
    updateBounds,
    setWindowTitle,
    resetAll,
  }
})
