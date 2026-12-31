<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Folder,
  Film,
  FileCode2,
  Upload,
  FolderPlus,
  RefreshCw,
  Download,
  Share2,
  Pencil,
  Trash2,
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  FilePlus2,
  Settings2,
  Lock,
  Search,
  ArrowUp,
  ArrowDown,
  ArrowUpDown,
  ClipboardPaste,
  Copy,
  CornerUpRight,
  Eye,
  EyeOff,
  FolderInput,
  FolderOpen,
  Info,
  LayoutGrid,
  Link2,
  List,
  MoreVertical,
  PackageOpen,
  PanelLeftClose,
  PanelLeftOpen,
  RotateCcw,
  Scissors,
  X,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useConfirmStore } from '../../stores/confirm'
import { useDesktopStore } from '../../stores/desktop'
import { useMountsStore } from '../../stores/mounts'
import { useSettingsStore } from '../../stores/settings'
import { useTasksStore } from '../../stores/tasks'
import { useUiStore } from '../../stores/ui'
import type { FileEntry, MountRoot } from '../../types/api'
import {
  emitDsmFilesChanged,
  hasDsmFileDragData,
  onDsmFilesChanged,
  readDsmFileDragData,
  setDsmFileDragData,
  type DsmFileDragPayload,
} from '../../utils/fileDrag'
import { formatBytes, formatDateTime } from '../../utils/format'
import FileStationAdvancedSearch from './FileStationAdvancedSearch.vue'
import FileStationContextMenu from './FileStationContextMenu.vue'
import FileStationConvertModal from './FileStationConvertModal.vue'
import FileStationDialogModal from './FileStationDialogModal.vue'
import FileStationMoveModal from './FileStationMoveModal.vue'
import FileStationPropertiesModal from './FileStationPropertiesModal.vue'
import {
  fileTypeLabel,
  iconBadgeClass,
  iconForKind,
  joinRelPath,
  parentRelOf,
  pickUntitledFolderName,
  type ContextMenuState,
  type ConvertTarget,
  type DialogState,
} from './fileStationHelpers'
import ShareModal from './ShareModal.vue'

const props = defineProps<{
  readonly windowId: string
  readonly initialRootId?: string
  readonly initialPath?: string
}>()

const authStore = useAuthStore()
const confirmStore = useConfirmStore()
const desktopStore = useDesktopStore()
const mountsStore = useMountsStore()
const settingsStore = useSettingsStore()
const tasksStore = useTasksStore()
const uiStore = useUiStore()

type SortField = 'name' | 'size' | 'type' | 'modTime'
type SortDir = 'asc' | 'desc'
type ViewMode = 'list' | 'grid'
type ToolbarMenu = 'none' | 'create' | 'upload' | 'action' | 'tools'

interface NavLocation {
  readonly rootId: string
  readonly relPath: string
}

const HIDDEN_FILES_STORAGE_KEY = 'ps_file_station_show_hidden'
const VIEW_MODE_STORAGE_KEY = 'ps_file_station_view_mode'

const containerRef = ref<HTMLElement | null>(null)
const roots = ref<readonly MountRoot[]>([])
const currentRootId = ref('')
const currentRelPath = ref('')
const currentReadOnly = ref(false)
const entries = ref<readonly FileEntry[]>([])
const selectedPaths = ref<readonly string[]>([])
const lastSelectedRelPath = ref<string | null>(null)
const searchQuery = ref('')
const sortField = ref<SortField>('name')
const sortDir = ref<SortDir>('asc')
const viewMode = ref<ViewMode>(
  typeof window !== 'undefined' && window.localStorage.getItem(VIEW_MODE_STORAGE_KEY) === 'grid'
    ? 'grid'
    : 'list',
)
const failedThumbs = ref<Record<string, boolean>>({})
const showHiddenFiles = ref<boolean>(
  typeof window !== 'undefined' && window.localStorage.getItem(HIDDEN_FILES_STORAGE_KEY) === 'true',
)
const downloadingZip = ref(false)
const loading = ref(false)
const errorMessage = ref('')
const dragKind = ref<'none' | 'os-files' | 'dsm-entry'>('none')
const dropTargetFolderRel = ref<string | null>(null)
const dropTargetRootId = ref<string | null>(null)
const movingItem = ref(false)

// Navigation history (< >)
const navHistory = ref<readonly NavLocation[]>([])
const navIndex = ref(-1)

// Expandable sidebar folder tree
const sidebarOpen = ref(typeof window === 'undefined' ? true : window.innerWidth >= 768)
const serverTreeExpanded = ref(true)
const expandedRoots = ref<Record<string, boolean>>({})
const rootSubfolders = ref<Record<string, readonly FileEntry[]>>({})

// Toolbar dropdown & right-click context menu
const openMenu = ref<ToolbarMenu>('none')
const contextMenuCompRef = ref<InstanceType<typeof FileStationContextMenu> | null>(null)
const contextMenu = ref<ContextMenuState>({ open: false, x: 0, y: 0, mode: 'blank' })

// Advanced / recursive search state
const advSearchOpen = ref(false)
const advSearchActive = ref(false)
const advSearchTruncated = ref(false)
const advSearchEntries = ref<readonly FileEntry[]>([])
const advKeyword = ref('')
const advKind = ref('all')
const advMinSizeMB = ref('')
const advMaxSizeMB = ref('')
const advFromDate = ref('')
const advToDate = ref('')
const advRecursive = ref(true)
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
let searchGeneration = 0

// Clipboard (Copy / Cut / Paste)
const clipboard = ref<{
  readonly mode: 'copy' | 'cut'
  readonly rootId: string
  readonly items: readonly FileEntry[]
} | null>(null)

// Properties modal
const propModalOpen = ref(false)
const propTargetRel = ref('')
const permanentDeleteChecked = ref(false)

// Video Convert modal
const convertTarget = ref<ConvertTarget | null>(null)

// Move Destination modal
const moveModalOpen = ref(false)
const moveItems = ref<readonly FileEntry[]>([])

const isInRecycleBin = computed(
  () => currentRelPath.value === '#recycle' || currentRelPath.value.startsWith('#recycle/'),
)

const canExtractSelected = computed(() => {
  const e = selectedEntry.value
  return !!e && !e.isDir && e.name.toLowerCase().endsWith('.zip') && !currentReadOnly.value
})

const uploadProgress = computed<{
  readonly active: boolean
  readonly fileName: string
  readonly percent: number
}>(() => {
  const cur = tasksStore.currentUpload
  if (!cur || cur.rootId !== currentRootId.value) {
    return { active: false, fileName: '', percent: 0 }
  }
  return {
    active: true,
    fileName: cur.fileName,
    percent: cur.percent,
  }
})

const fileInputRef = ref<HTMLInputElement | null>(null)
const folderInputRef = ref<HTMLInputElement | null>(null)

const dialog = ref<DialogState>({ kind: 'none' })
const shareTarget = ref<{ readonly rootId: string; readonly relPath: string; readonly name: string } | null>(null)

function updateDialogValue(nextValue: string): void {
  const d = dialog.value
  if (d.kind === 'mkdir' || d.kind === 'new-file' || d.kind === 'rename') {
    d.value = nextValue
  }
}

const canGoBack = computed(() => navIndex.value > 0)
const canGoForward = computed(() => navIndex.value >= 0 && navIndex.value < navHistory.value.length - 1)

function setViewMode(mode: ViewMode): void {
  viewMode.value = mode
  try {
    window.localStorage.setItem(VIEW_MODE_STORAGE_KEY, mode)
  } catch {
    // Ignore storage quota errors
  }
}

function hasThumbnail(entry: FileEntry): boolean {
  return !entry.isDir && (entry.kind === 'image' || entry.kind === 'video') && !failedThumbs.value[entry.relPath]
}

function markThumbFailed(relPath: string): void {
  failedThumbs.value = { ...failedThumbs.value, [relPath]: true }
}

function isHiddenEntry(entry: FileEntry): boolean {
  return entry.name.startsWith('.') || entry.relPath.split('/').some((seg) => seg.startsWith('.'))
}

function visibleSubfolders(rootId: string): readonly FileEntry[] {
  const subs = rootSubfolders.value[rootId] ?? []
  return showHiddenFiles.value ? subs : subs.filter((sub) => !sub.name.startsWith('.'))
}

function toggleHiddenFiles(): void {
  const next = !showHiddenFiles.value
  showHiddenFiles.value = next
  try {
    window.localStorage.setItem(HIDDEN_FILES_STORAGE_KEY, next ? 'true' : 'false')
  } catch {
    // Ignore storage quota errors
  }
  if (!next) {
    const baseList = advSearchActive.value ? advSearchEntries.value : entries.value
    const hiddenSet = new Set(baseList.filter(isHiddenEntry).map((e) => e.relPath))
    if (hiddenSet.size > 0) {
      selectedPaths.value = selectedPaths.value.filter((p) => !hiddenSet.has(p))
    }
  }
  openMenu.value = 'none'
}

const visibleEntries = computed<readonly FileEntry[]>(() => {
  const baseList = advSearchActive.value ? advSearchEntries.value : entries.value
  const q = advSearchActive.value ? '' : searchQuery.value.trim().toLowerCase()
  const filtered = baseList.filter((entry) => {
    if (!showHiddenFiles.value && isHiddenEntry(entry)) {
      return false
    }
    if (q && !entry.name.toLowerCase().includes(q)) {
      return false
    }
    return true
  })

  const dirMul = sortDir.value === 'asc' ? 1 : -1
  return filtered.slice().sort((a, b) => {
    if (a.isDir !== b.isDir) {
      return a.isDir ? -1 : 1
    }
    switch (sortField.value) {
      case 'size':
        return (a.size - b.size) * dirMul
      case 'type':
        return fileTypeLabel(a).localeCompare(fileTypeLabel(b), 'ko') * dirMul
      case 'modTime':
        return (a.modTime - b.modTime) * dirMul
      case 'name':
      default:
        return a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' }) * dirMul
    }
  })
})

const selectedPathSet = computed(() => new Set(selectedPaths.value))

const selectedEntries = computed<readonly FileEntry[]>(() => {
  const baseList = advSearchActive.value ? advSearchEntries.value : entries.value
  return baseList.filter((e) => selectedPathSet.value.has(e.relPath))
})

const selectedEntry = computed<FileEntry | null>(() => {
  if (selectedEntries.value.length !== 1) return null
  return selectedEntries.value[0] ?? null
})

const allVisibleSelected = computed(
  () => visibleEntries.value.length > 0 && visibleEntries.value.every((e) => selectedPathSet.value.has(e.relPath)),
)

function closePopups(): void {
  openMenu.value = 'none'
  advSearchOpen.value = false
  if (contextMenu.value.open) {
    contextMenu.value = { open: false, x: 0, y: 0, mode: 'blank' }
  }
}

function hasAdvancedFilters(): boolean {
  return (
    advKeyword.value.trim() !== '' ||
    advKind.value !== 'all' ||
    advMinSizeMB.value.trim() !== '' ||
    advMaxSizeMB.value.trim() !== '' ||
    advFromDate.value !== '' ||
    advToDate.value !== ''
  )
}

async function runAdvancedSearch(): Promise<void> {
  if (!currentRootId.value) return
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
  advSearchOpen.value = false
  const keyword = advKeyword.value.trim() || searchQuery.value.trim()
  if (!keyword && !hasAdvancedFilters()) {
    exitAdvancedSearch()
    return
  }
  const gen = ++searchGeneration
  loading.value = true
  errorMessage.value = ''
  try {
    const res = await api.searchFiles({
      rootId: currentRootId.value,
      basePath: currentRelPath.value,
      keyword,
      kind: advKind.value,
      minSizeMB: advMinSizeMB.value.trim(),
      maxSizeMB: advMaxSizeMB.value.trim(),
      fromDate: advFromDate.value,
      toDate: advToDate.value,
      recursive: advRecursive.value,
    })
    if (gen !== searchGeneration) return
    advSearchEntries.value = res.entries
    advSearchTruncated.value = res.truncated
    advSearchActive.value = true
    selectedPaths.value = []
  } catch (err) {
    if (gen !== searchGeneration) return
    errorMessage.value = err instanceof Error ? err.message : '검색에 실패했습니다.'
  } finally {
    if (gen === searchGeneration) {
      loading.value = false
    }
  }
}

function exitAdvancedSearch(): void {
  searchGeneration += 1
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
  advSearchActive.value = false
  advSearchEntries.value = []
  advSearchTruncated.value = false
  searchQuery.value = ''
  advKeyword.value = ''
  advKind.value = 'all'
  advMinSizeMB.value = ''
  advMaxSizeMB.value = ''
  advFromDate.value = ''
  advToDate.value = ''
  advRecursive.value = true
}

async function revealEntryLocation(entry: FileEntry): Promise<void> {
  if (!currentRootId.value) return
  closePopups()
  const targetRel = entry.relPath
  const parentRel = parentRelOf(targetRel)
  const needsHidden = entry.name.startsWith('.') && !showHiddenFiles.value
  exitAdvancedSearch()
  await loadDirectory(currentRootId.value, parentRel)
  if (needsHidden) {
    showHiddenFiles.value = true
  }
  if (entries.value.some((e) => e.relPath === targetRel)) {
    selectedPaths.value = [targetRel]
    lastSelectedRelPath.value = targetRel
  }
}

watch(searchQuery, (next) => {
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
  const trimmed = next.trim()
  if (!trimmed) {
    if (advSearchActive.value && !hasAdvancedFilters()) {
      advSearchActive.value = false
      advSearchEntries.value = []
      advSearchTruncated.value = false
      searchGeneration += 1
    }
    return
  }
  if (!currentRootId.value) return
  searchDebounceTimer = setTimeout(() => {
    searchDebounceTimer = null
    void runAdvancedSearch()
  }, 280)
})

function copySelectionToClipboard(mode: 'copy' | 'cut'): void {
  closePopups()
  if (!currentRootId.value || selectedEntries.value.length === 0) return
  clipboard.value = {
    mode,
    rootId: currentRootId.value,
    items: selectedEntries.value.slice(),
  }
}

async function pasteClipboardHere(): Promise<void> {
  closePopups()
  const cb = clipboard.value
  if (!cb || !currentRootId.value || currentReadOnly.value) return
  errorMessage.value = ''
  const total = cb.items.length
  const taskId = tasksStore.startTask({
    kind: 'move',
    title: cb.mode === 'copy' ? `파일 복사 (${total}개)` : `파일 이동 (${total}개)`,
    detail: `${currentRootId.value}${currentRelPath.value ? `/${currentRelPath.value}` : ''}`,
    progress: 0,
  })
  const affected = new Set<string>([currentRootId.value, cb.rootId])
  try {
    for (let i = 0; i < total; i++) {
      const item = cb.items[i]
      if (!item) continue
      if (cb.mode === 'copy') {
        await api.copyEntry({
          fromRootId: cb.rootId,
          fromRel: item.relPath,
          toRootId: currentRootId.value,
          toDirRel: currentRelPath.value,
        })
      } else {
        await api.moveEntry({
          fromRootId: cb.rootId,
          fromRel: item.relPath,
          toRootId: currentRootId.value,
          toDirRel: currentRelPath.value,
        })
      }
      tasksStore.updateTask(taskId, { progress: Math.round(((i + 1) / total) * 100) })
    }
    if (cb.mode === 'cut') {
      clipboard.value = null
    }
    tasksStore.finishTask(taskId, `${total}개 항목 완료`)
    emitDsmFilesChanged(Array.from(affected))
  } catch (err) {
    const msg = err instanceof Error ? err.message : '붙여넣기에 실패했습니다.'
    errorMessage.value = msg
    tasksStore.failTask(taskId, msg)
    emitDsmFilesChanged(Array.from(affected))
  }
}

async function extractSelectedZip(): Promise<void> {
  closePopups()
  const entry = selectedEntry.value
  if (!entry || !currentRootId.value || currentReadOnly.value) return
  errorMessage.value = ''
  const taskId = tasksStore.startTask({
    kind: 'zip',
    title: `ZIP 압축 해제 (${entry.name})`,
    detail: currentRootId.value,
    progress: null,
  })
  try {
    await api.extractZip({
      rootId: currentRootId.value,
      relPath: entry.relPath,
    })
    tasksStore.finishTask(taskId, '압축 해제 완료')
    emitDsmFilesChanged([currentRootId.value])
  } catch (err) {
    const msg = err instanceof Error ? err.message : 'ZIP 압축 해제에 실패했습니다.'
    errorMessage.value = msg
    tasksStore.failTask(taskId, msg)
  }
}

async function openConvertDialogFor(entry: {
  readonly relPath: string
  readonly name: string
}): Promise<void> {
  closePopups()
  if (!currentRootId.value || currentReadOnly.value) return
  let videoCodec = ''
  let audioCodec = ''
  try {
    const info = await api.fetchMediaInfo({ rootId: currentRootId.value, relPath: entry.relPath })
    videoCodec = info.videoCodec
    audioCodec = info.audioCodec
  } catch {
    // Proceed even if quick probe fails; server probes again before converting.
  }
  convertTarget.value = {
    rootId: currentRootId.value,
    relPath: entry.relPath,
    name: entry.name,
    videoCodec,
    audioCodec,
  }
}

function openMoveModal(): void {
  closePopups()
  if (!currentRootId.value || currentReadOnly.value || selectedEntries.value.length === 0) return
  moveItems.value = selectedEntries.value.slice()
  moveModalOpen.value = true
}

function openPropertiesModal(): void {
  closePopups()
  if (!currentRootId.value) return
  propTargetRel.value = selectedEntry.value ? selectedEntry.value.relPath : currentRelPath.value
  propModalOpen.value = true
}

async function restoreSelectedFromRecycle(): Promise<void> {
  closePopups()
  if (!currentRootId.value || selectedEntries.value.length === 0) return
  errorMessage.value = ''
  try {
    for (const item of selectedEntries.value) {
      await api.restoreFromRecycle({ rootId: currentRootId.value, relPath: item.relPath })
    }
    emitDsmFilesChanged([currentRootId.value])
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '복원에 실패했습니다.'
  }
}

async function handleEmptyRecycleBin(): Promise<void> {
  closePopups()
  if (!currentRootId.value || currentReadOnly.value) return
  const ok = await confirmStore.ask({
    title: '휴지통 비우기',
    message: '이 공유 폴더의 휴지통(#recycle)을 영구적으로 비우시겠습니까?',
    confirmText: '비우기',
    danger: true,
  })
  if (!ok) return
  errorMessage.value = ''
  try {
    await api.emptyRecycle(currentRootId.value)
    await loadDirectory(currentRootId.value, '')
    emitDsmFilesChanged([currentRootId.value])
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '휴지통 비우기에 실패했습니다.'
  }
}

function toggleToolbarMenu(menu: ToolbarMenu): void {
  contextMenu.value = { open: false, x: 0, y: 0, mode: 'blank' }
  openMenu.value = openMenu.value === menu ? 'none' : menu
}

function toggleSort(field: SortField): void {
  if (sortField.value === field) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortDir.value = field === 'name' || field === 'type' ? 'asc' : 'desc'
  }
}

function toggleSelectAll(): void {
  if (allVisibleSelected.value) {
    selectedPaths.value = []
    lastSelectedRelPath.value = null
    return
  }
  selectedPaths.value = visibleEntries.value.map((e) => e.relPath)
  lastSelectedRelPath.value = visibleEntries.value[visibleEntries.value.length - 1]?.relPath ?? null
}

function toggleCheckbox(entry: FileEntry): void {
  if (selectedPathSet.value.has(entry.relPath)) {
    selectedPaths.value = selectedPaths.value.filter((p) => p !== entry.relPath)
  } else {
    selectedPaths.value = [...selectedPaths.value, entry.relPath]
    lastSelectedRelPath.value = entry.relPath
  }
}

function handleRowClick(ev: MouseEvent, entry: FileEntry): void {
  closePopups()
  if (uiStore.isMobileLayout) {
    if (selectedPaths.value.length > 0) {
      toggleCheckbox(entry)
    } else {
      handleOpenEntry(entry)
    }
    return
  }
  if (ev.shiftKey && lastSelectedRelPath.value) {
    const list = visibleEntries.value
    const fromIdx = list.findIndex((e) => e.relPath === lastSelectedRelPath.value)
    const toIdx = list.findIndex((e) => e.relPath === entry.relPath)
    if (fromIdx >= 0 && toIdx >= 0) {
      const start = Math.min(fromIdx, toIdx)
      const end = Math.max(fromIdx, toIdx)
      const range = list.slice(start, end + 1).map((e) => e.relPath)
      const merged = new Set([...selectedPaths.value, ...range])
      selectedPaths.value = Array.from(merged)
      return
    }
  }
  if (ev.metaKey || ev.ctrlKey) {
    toggleCheckbox(entry)
    return
  }
  selectedPaths.value = [entry.relPath]
  lastSelectedRelPath.value = entry.relPath
}

function openContextMenuAt(ev: MouseEvent, mode: 'entry' | 'blank'): void {
  openMenu.value = 'none'
  const margin = 8
  const estW = 200
  const estH = mode === 'entry' ? 320 : 180
  const vw = window.innerWidth
  const vh = window.innerHeight
  const initX = Math.min(Math.max(margin, ev.clientX), Math.max(margin, vw - estW - margin))
  const initY = Math.min(Math.max(margin, ev.clientY), Math.max(margin, vh - estH - margin))
  contextMenu.value = {
    open: true,
    x: initX,
    y: initY,
    mode,
  }
  void nextTick(() => {
    const el = contextMenuCompRef.value?.menuEl
    if (!el || !contextMenu.value.open) return
    const rect = el.getBoundingClientRect()
    let x = ev.clientX
    let y = ev.clientY
    if (x + rect.width + margin > vw) {
      x = Math.max(margin, vw - rect.width - margin)
    }
    if (y + rect.height + margin > vh) {
      y = Math.max(margin, ev.clientY - rect.height)
      if (y + rect.height + margin > vh) {
        y = Math.max(margin, vh - rect.height - margin)
      }
    }
    contextMenu.value = {
      ...contextMenu.value,
      x: Math.max(margin, x),
      y: Math.max(margin, y),
    }
  })
}

function handleRowContextMenu(ev: MouseEvent, entry: FileEntry): void {
  ev.preventDefault()
  ev.stopPropagation()
  if (!selectedPathSet.value.has(entry.relPath)) {
    selectedPaths.value = [entry.relPath]
    lastSelectedRelPath.value = entry.relPath
  }
  openContextMenuAt(ev, 'entry')
}

function handleBlankContextMenu(ev: MouseEvent): void {
  ev.preventDefault()
  if (!currentRootId.value) return
  clearSelection()
  openContextMenuAt(ev, 'blank')
}

function clearSelection(): void {
  selectedPaths.value = []
  lastSelectedRelPath.value = null
}

const breadcrumbs = computed(() => {
  if (!currentRelPath.value) return []
  const parts = currentRelPath.value.split('/').filter(Boolean)
  return parts.map((segment, idx) => ({
    name: segment,
    relPath: parts.slice(0, idx + 1).join('/'),
  }))
})

async function fetchRootSubfolders(rootId: string): Promise<void> {
  try {
    const res = await api.listFiles({ rootId, relPath: '' })
    rootSubfolders.value = {
      ...rootSubfolders.value,
      [rootId]: res.entries
        .filter((e) => e.isDir)
        .sort((a, b) => a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' })),
    }
  } catch {
    return
  }
}

async function toggleExpandRoot(rootId: string): Promise<void> {
  const next = !expandedRoots.value[rootId]
  expandedRoots.value = { ...expandedRoots.value, [rootId]: next }
  if (next) {
    await fetchRootSubfolders(rootId)
  }
}

async function loadDirectory(rootId: string, relPath: string, pushHistory = true): Promise<void> {
  if (!rootId) return
  closePopups()
  loading.value = true
  errorMessage.value = ''
  try {
    const res = await api.listFiles({ rootId, relPath })
    currentRootId.value = res.rootId
    currentRelPath.value = res.relPath
    currentReadOnly.value = res.readOnly
    entries.value = res.entries
    failedThumbs.value = {}
    selectedPaths.value = []
    lastSelectedRelPath.value = null
    searchQuery.value = ''
    advSearchActive.value = false
    advSearchEntries.value = []

    if (res.relPath === '') {
      rootSubfolders.value = {
        ...rootSubfolders.value,
        [res.rootId]: res.entries
          .filter((e) => e.isDir)
          .sort((a, b) => a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' })),
      }
    } else if (!expandedRoots.value[res.rootId]) {
      expandedRoots.value = { ...expandedRoots.value, [res.rootId]: true }
      if (!rootSubfolders.value[res.rootId]) {
        void fetchRootSubfolders(res.rootId)
      }
    }

    if (pushHistory) {
      const cur = navHistory.value[navIndex.value]
      if (!cur || cur.rootId !== res.rootId || cur.relPath !== res.relPath) {
        const sliced = navHistory.value.slice(0, navIndex.value + 1)
        navHistory.value = [...sliced, { rootId: res.rootId, relPath: res.relPath }]
        navIndex.value = navHistory.value.length - 1
      }
    }

    const rootName = roots.value.find((r) => r.id === res.rootId)?.name ?? res.rootId
    const suffix = res.relPath ? ` / ${res.relPath}` : ''
    desktopStore.setWindowTitle({
      windowId: props.windowId,
      title: `File Station - ${rootName}${suffix}`,
    })
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '디렉토리 조회 실패'
  } finally {
    loading.value = false
  }
}

function goBack(): void {
  if (!canGoBack.value) return
  navIndex.value -= 1
  const target = navHistory.value[navIndex.value]
  if (target) {
    void loadDirectory(target.rootId, target.relPath, false)
  }
}

function goForward(): void {
  if (!canGoForward.value) return
  navIndex.value += 1
  const target = navHistory.value[navIndex.value]
  if (target) {
    void loadDirectory(target.rootId, target.relPath, false)
  }
}

async function refreshRoots(preferredRoot?: string, preferredPath?: string): Promise<void> {
  try {
    roots.value = await api.fetchRoots()
    const targetRoot = preferredRoot ?? currentRootId.value
    const stillExists = roots.value.some((r) => r.id === targetRoot)
    if (stillExists && targetRoot) {
      await loadDirectory(targetRoot, preferredPath ?? currentRelPath.value)
      return
    }
    const firstRoot = roots.value[0]
    if (firstRoot) {
      await loadDirectory(firstRoot.id, '')
    } else {
      currentRootId.value = ''
      currentRelPath.value = ''
      currentReadOnly.value = false
      entries.value = []
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '마운트 목록을 불러오지 못했습니다.'
  }
}

let unsubscribeFilesChanged: (() => void) | null = null

function handleKeydown(ev: KeyboardEvent): void {
  const isActiveFileStation = uiStore.isMobileLayout
    ? desktopStore.windows.every((w) => w.minimized)
    : desktopStore.activeWindowId === props.windowId

  if (ev.key === 'Escape') {
    if (contextMenu.value.open || openMenu.value !== 'none' || advSearchOpen.value) {
      closePopups()
      return
    }
    if (isActiveFileStation) {
      if (dialog.value.kind !== 'none') {
        dialog.value = { kind: 'none' }
        return
      }
      if (propModalOpen.value) {
        propModalOpen.value = false
        return
      }
      if (moveModalOpen.value) {
        moveModalOpen.value = false
        return
      }
      if (convertTarget.value !== null) {
        convertTarget.value = null
        return
      }
    }
    return
  }
  if (!isActiveFileStation) return
  if (
    dialog.value.kind !== 'none' ||
    propModalOpen.value ||
    moveModalOpen.value ||
    convertTarget.value !== null ||
    shareTarget.value !== null ||
    confirmStore.current !== null
  ) {
    return
  }
  if (ev.target instanceof HTMLElement) {
    const tag = ev.target.tagName
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || ev.target.isContentEditable) {
      return
    }
  }

  const mod = ev.metaKey || ev.ctrlKey
  if (mod && ev.shiftKey && (ev.key === '.' || ev.key === '>' || ev.code === 'Period')) {
    ev.preventDefault()
    toggleHiddenFiles()
    return
  }
  if (mod && ev.key.toLowerCase() === 'a') {
    ev.preventDefault()
    selectedPaths.value = visibleEntries.value.map((e) => e.relPath)
    return
  }
  if (mod && ev.key.toLowerCase() === 'c') {
    if (selectedEntries.value.length > 0) {
      ev.preventDefault()
      copySelectionToClipboard('copy')
    }
    return
  }
  if (mod && ev.key.toLowerCase() === 'x') {
    if (selectedEntries.value.length > 0 && !currentReadOnly.value) {
      ev.preventDefault()
      copySelectionToClipboard('cut')
    }
    return
  }
  if (mod && ev.key.toLowerCase() === 'v') {
    if (clipboard.value && !currentReadOnly.value) {
      ev.preventDefault()
      void pasteClipboardHere()
    }
    return
  }
  if (ev.key === 'F2' && selectedEntry.value && !currentReadOnly.value) {
    ev.preventDefault()
    openRenameDialog()
    return
  }
  if ((ev.key === 'Delete' || ev.key === 'Backspace') && selectedEntries.value.length > 0 && !currentReadOnly.value) {
    ev.preventDefault()
    openDeleteDialog()
    return
  }
  if (ev.key === 'Enter' && selectedEntry.value) {
    ev.preventDefault()
    handleOpenEntry(selectedEntry.value)
  }
}

function handleGlobalPointerDown(ev: PointerEvent): void {
  if (!contextMenu.value.open) return
  const target = ev.target
  if (target instanceof Node && contextMenuCompRef.value?.menuEl?.contains(target)) {
    return
  }
  contextMenu.value = { open: false, x: 0, y: 0, mode: 'blank' }
}

onMounted(() => {
  void refreshRoots(props.initialRootId, props.initialPath)
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('pointerdown', handleGlobalPointerDown)
  unsubscribeFilesChanged = onDsmFilesChanged(({ roots: changedRoots }) => {
    if (currentRootId.value && changedRoots.includes(currentRootId.value)) {
      void loadDirectory(currentRootId.value, currentRelPath.value, false)
    }
    for (const rId of changedRoots) {
      if (expandedRoots.value[rId]) {
        void fetchRootSubfolders(rId)
      }
    }
  })
})

onUnmounted(() => {
  if (searchDebounceTimer) {
    clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
  window.removeEventListener('keydown', handleKeydown)
  window.removeEventListener('pointerdown', handleGlobalPointerDown)
  if (unsubscribeFilesChanged) {
    unsubscribeFilesChanged()
    unsubscribeFilesChanged = null
  }
})

watch(
  () => mountsStore.version,
  () => {
    void refreshRoots()
  },
)

function openMountManager(): void {
  closePopups()
  desktopStore.openWindow({
    title: '마운트 관리',
    payload: { kind: 'mounts' },
  })
}

function openShareManager(): void {
  closePopups()
  desktopStore.openWindow({
    title: '공유 링크 관리',
    payload: { kind: 'shares' },
  })
}

function openSettingsApp(): void {
  closePopups()
  if (authStore.accessTier === 'private' && authStore.isAdmin) {
    openMountManager()
    return
  }
  desktopStore.openWindow({
    title: '설정',
    payload: { kind: 'settings' },
  })
}

function handleOpenEntry(entry: FileEntry): void {
  closePopups()
  if (entry.isDir) {
    void loadDirectory(currentRootId.value, entry.relPath)
    return
  }
  if (entry.kind === 'video') {
    desktopStore.openWindow({
      title: `Media Player - ${entry.name}`,
      payload: {
        kind: 'video-player',
        rootId: currentRootId.value,
        relPath: entry.relPath,
        fileName: entry.name,
      },
    })
    return
  }
  if (entry.kind === 'audio') {
    desktopStore.openWindow({
      title: `오디오 플레이어 - ${entry.name}`,
      payload: {
        kind: 'audio-player',
        rootId: currentRootId.value,
        relPath: entry.relPath,
        fileName: entry.name,
      },
    })
    return
  }
  if (entry.kind === 'image') {
    desktopStore.openWindow({
      title: `이미지 뷰어 - ${entry.name}`,
      payload: {
        kind: 'image-viewer',
        rootId: currentRootId.value,
        relPath: entry.relPath,
        fileName: entry.name,
      },
    })
    return
  }
  if (entry.name.toLowerCase().endsWith('.pdf')) {
    desktopStore.openWindow({
      title: `PDF 뷰어 - ${entry.name}`,
      payload: {
        kind: 'pdf-viewer',
        rootId: currentRootId.value,
        relPath: entry.relPath,
        fileName: entry.name,
      },
    })
    return
  }
  if (entry.kind === 'code') {
    desktopStore.openWindow({
      title: `텍스트 편집기 - ${entry.name}`,
      payload: {
        kind: 'code-editor',
        rootId: currentRootId.value,
        relPath: entry.relPath,
        fileName: entry.name,
      },
    })
    return
  }
  window.open(api.downloadUrl({ rootId: currentRootId.value, relPath: entry.relPath }), '_blank')
}

function openSelectedInEditor(): void {
  closePopups()
  const entry = selectedEntry.value
  if (!entry || entry.isDir) return
  desktopStore.openWindow({
    title: `텍스트 편집기 - ${entry.name}`,
    payload: {
      kind: 'code-editor',
      rootId: currentRootId.value,
      relPath: entry.relPath,
      fileName: entry.name,
    },
  })
}

function handleEntryDragStart(ev: DragEvent, entry: FileEntry): void {
  closePopups()
  if (!currentRootId.value) return
  const rootId = currentRootId.value
  const draggingSet =
    selectedPathSet.value.has(entry.relPath) && selectedEntries.value.length > 1
      ? selectedEntries.value
      : [entry]
  setDsmFileDragData(ev.dataTransfer, {
    rootId,
    relPath: entry.relPath,
    name: entry.name,
    isDir: entry.isDir,
    kind: entry.kind,
    items: draggingSet.map((item) => ({
      rootId,
      relPath: item.relPath,
      name: item.name,
      isDir: item.isDir,
      kind: item.kind,
    })),
  })
}

function openRenameDialog(): void {
  closePopups()
  const entry = selectedEntry.value
  if (!entry || currentReadOnly.value) return
  dialog.value = { kind: 'rename', entry, value: entry.name }
}

function openDeleteDialog(): void {
  closePopups()
  if (selectedEntries.value.length === 0 || currentReadOnly.value) return
  permanentDeleteChecked.value = isInRecycleBin.value
  dialog.value = { kind: 'delete', entries: selectedEntries.value }
}

function uploadFiles(fileList: FileList | readonly File[]): void {
  closePopups()
  const arr = Array.from(fileList)
  if (arr.length === 0 || !currentRootId.value) return
  errorMessage.value = ''
  tasksStore.enqueueUploads({
    rootId: currentRootId.value,
    dirPath: currentRelPath.value,
    files: arr,
  })
}

function handleFileInputChange(ev: Event): void {
  const input = ev.target
  if (input instanceof HTMLInputElement && input.files) {
    uploadFiles(input.files)
    input.value = ''
  }
}

function handleFolderInputChange(ev: Event): void {
  const input = ev.target
  if (!(input instanceof HTMLInputElement) || !input.files || !currentRootId.value) return
  const arr = Array.from(input.files)
  input.value = ''
  if (arr.length === 0) return

  const items: { readonly file: File; readonly relativeDir: string }[] = []
  for (const file of arr) {
    const relFull = file.webkitRelativePath || file.name
    const parts = relFull.split('/').filter(Boolean)
    parts.pop()
    items.push({
      file,
      relativeDir: parts.join('/'),
    })
  }
  errorMessage.value = ''
  tasksStore.enqueueFolderUploads({
    rootId: currentRootId.value,
    baseDirPath: currentRelPath.value,
    items,
  })
}

interface DropEntryLike {
  readonly isFile: boolean
  readonly isDirectory: boolean
  readonly name: string
  readonly file?: (cb: (f: File) => void, errCb?: (e: unknown) => void) => void
  readonly createReader?: () => {
    readonly readEntries: (cb: (entries: readonly DropEntryLike[]) => void, errCb?: (e: unknown) => void) => void
  }
}

function isDropEntryLike(val: unknown): val is DropEntryLike {
  return (
    typeof val === 'object' &&
    val !== null &&
    'isFile' in val &&
    'isDirectory' in val &&
    'name' in val
  )
}

async function collectDroppedEntry(
  entry: DropEntryLike,
  parentDir: string,
  out: { readonly file: File; readonly relativeDir: string }[],
): Promise<void> {
  if (entry.isFile && typeof entry.file === 'function') {
    const file = await new Promise<File | null>((resolve) => {
      entry.file?.(
        (f) => resolve(f),
        () => resolve(null),
      )
    })
    if (file) {
      out.push({ file, relativeDir: parentDir })
    }
    return
  }
  if (entry.isDirectory && typeof entry.createReader === 'function') {
    const reader = entry.createReader()
    const nextDir = parentDir ? `${parentDir}/${entry.name}` : entry.name
    while (true) {
      const batch = await new Promise<readonly DropEntryLike[]>((resolve) => {
        reader.readEntries(
          (entries) => resolve(entries),
          () => resolve([]),
        )
      })
      if (batch.length === 0) break
      for (const child of batch) {
        await collectDroppedEntry(child, nextDir, out)
      }
    }
  }
}

function clearDragIndicators(): void {
  dragKind.value = 'none'
  dropTargetFolderRel.value = null
  dropTargetRootId.value = null
}

async function moveDraggedEntry(
  payload: DsmFileDragPayload,
  toRootId: string,
  toDirRel: string,
): Promise<void> {
  if (movingItem.value || !toRootId) return
  const targets = payload.items && payload.items.length > 0 ? payload.items : [payload]

  const targetRoot = roots.value.find((r) => r.id === toRootId)
  if (targetRoot?.readOnly) {
    errorMessage.value = '읽기 전용으로 마운트된 폴더로는 이동할 수 없습니다.'
    return
  }

  const actionable = targets.filter((item) => {
    if (item.rootId === toRootId && parentRelOf(item.relPath) === toDirRel) {
      return false
    }
    return true
  })
  if (actionable.length === 0) return

  for (const item of actionable) {
    if (
      item.isDir &&
      item.rootId === toRootId &&
      (toDirRel === item.relPath || toDirRel.startsWith(`${item.relPath}/`))
    ) {
      errorMessage.value = '폴더를 자기 자신의 하위 폴더로 이동할 수 없습니다.'
      return
    }
  }

  movingItem.value = true
  errorMessage.value = ''
  const affectedRoots = new Set<string>([toRootId])
  const taskId = tasksStore.startTask({
    kind: 'move',
    title: actionable.length === 1 ? `파일 이동 (${actionable[0]?.name ?? ''})` : `파일 ${actionable.length}개 이동`,
    detail: `${toRootId}${toDirRel ? `/${toDirRel}` : ''}`,
    progress: 0,
  })
  try {
    for (let i = 0; i < actionable.length; i++) {
      const item = actionable[i]
      if (!item) continue
      await api.moveEntry({
        fromRootId: item.rootId,
        fromRel: item.relPath,
        toRootId,
        toDirRel,
      })
      affectedRoots.add(item.rootId)
      tasksStore.updateTask(taskId, {
        progress: Math.round(((i + 1) / actionable.length) * 100),
      })
    }
    tasksStore.finishTask(taskId, `${actionable.length}개 항목 이동 완료`)
    emitDsmFilesChanged(Array.from(affectedRoots))
  } catch (err) {
    const msg = err instanceof Error ? err.message : '파일 이동에 실패했습니다.'
    errorMessage.value = msg
    tasksStore.failTask(taskId, msg)
    emitDsmFilesChanged(Array.from(affectedRoots))
  } finally {
    movingItem.value = false
  }
}

function handleRootDragOver(ev: DragEvent): void {
  if (hasDsmFileDragData(ev.dataTransfer)) {
    ev.preventDefault()
    if (ev.dataTransfer) {
      ev.dataTransfer.dropEffect = 'move'
    }
    dragKind.value = 'dsm-entry'
    return
  }
  if (ev.dataTransfer?.types.includes('Files')) {
    ev.preventDefault()
    dragKind.value = 'os-files'
  }
}

function handleRootDragLeave(ev: DragEvent): void {
  const current = ev.currentTarget
  const related = ev.relatedTarget
  if (current instanceof Node && related instanceof Node && current.contains(related)) {
    return
  }
  clearDragIndicators()
}

function handleDrop(ev: DragEvent): void {
  ev.preventDefault()
  const payload = readDsmFileDragData(ev.dataTransfer)
  clearDragIndicators()

  if (payload) {
    if (!currentRootId.value || currentReadOnly.value) {
      errorMessage.value = '읽기 전용 폴더로는 이동할 수 없습니다.'
      return
    }
    void moveDraggedEntry(payload, currentRootId.value, currentRelPath.value)
    return
  }

  if (currentReadOnly.value) {
    errorMessage.value = '읽기 전용 폴더에는 업로드할 수 없습니다.'
    return
  }

  const dtItems = ev.dataTransfer?.items
  if (dtItems && dtItems.length > 0 && currentRootId.value) {
    const rootEntries: DropEntryLike[] = []
    let hasDirectory = false
    for (let i = 0; i < dtItems.length; i += 1) {
      const item = dtItems[i]
      if (!item || typeof item.webkitGetAsEntry !== 'function') continue
      const rawEntry: unknown = item.webkitGetAsEntry()
      if (isDropEntryLike(rawEntry)) {
        if (rawEntry.isDirectory) hasDirectory = true
        rootEntries.push(rawEntry)
      }
    }
    if (hasDirectory && rootEntries.length > 0) {
      const targetRootId = currentRootId.value
      const baseDirPath = currentRelPath.value
      void (async () => {
        const collected: { readonly file: File; readonly relativeDir: string }[] = []
        for (const ent of rootEntries) {
          await collectDroppedEntry(ent, '', collected)
        }
        if (collected.length > 0) {
          errorMessage.value = ''
          tasksStore.enqueueFolderUploads({
            rootId: targetRootId,
            baseDirPath,
            items: collected,
          })
        }
      })()
      return
    }
  }

  if (ev.dataTransfer?.files && ev.dataTransfer.files.length > 0) {
    uploadFiles(ev.dataTransfer.files)
  }
}

function handleFolderRowDragOver(ev: DragEvent, entry: FileEntry): void {
  if (!entry.isDir || currentReadOnly.value) return
  if (!hasDsmFileDragData(ev.dataTransfer)) return
  ev.preventDefault()
  ev.stopPropagation()
  if (ev.dataTransfer) {
    ev.dataTransfer.dropEffect = 'move'
  }
  dragKind.value = 'dsm-entry'
  dropTargetFolderRel.value = entry.relPath
}

function handleFolderRowDragLeave(entry: FileEntry): void {
  if (dropTargetFolderRel.value === entry.relPath) {
    dropTargetFolderRel.value = null
  }
}

function handleFolderRowDrop(ev: DragEvent, entry: FileEntry): void {
  if (!entry.isDir) return
  const payload = readDsmFileDragData(ev.dataTransfer)
  if (!payload) return
  ev.preventDefault()
  ev.stopPropagation()
  clearDragIndicators()
  void moveDraggedEntry(payload, currentRootId.value, entry.relPath)
}

function handleSidebarRootDragOver(ev: DragEvent, root: MountRoot): void {
  if (!hasDsmFileDragData(ev.dataTransfer)) return
  ev.preventDefault()
  if (ev.dataTransfer) {
    ev.dataTransfer.dropEffect = root.readOnly ? 'none' : 'move'
  }
  if (!root.readOnly) {
    dragKind.value = 'dsm-entry'
    dropTargetRootId.value = root.id
  }
}

function handleSidebarRootDragLeave(root: MountRoot): void {
  if (dropTargetRootId.value === root.id) {
    dropTargetRootId.value = null
  }
}

function handleSidebarRootDrop(ev: DragEvent, root: MountRoot): void {
  const payload = readDsmFileDragData(ev.dataTransfer)
  if (!payload) return
  ev.preventDefault()
  clearDragIndicators()
  if (root.readOnly) {
    errorMessage.value = '읽기 전용 폴더로는 이동할 수 없습니다.'
    return
  }
  void moveDraggedEntry(payload, root.id, '')
}

async function submitDialog(): Promise<void> {
  const d = dialog.value
  if (d.kind === 'none' || !currentRootId.value) return
  errorMessage.value = ''

  try {
    if (d.kind === 'mkdir') {
      const folderName = d.value.trim() || pickUntitledFolderName(entries.value)
      await api.mkdir({
        rootId: currentRootId.value,
        relPath: joinRelPath(currentRelPath.value, folderName),
      })
    } else if (d.kind === 'new-file') {
      if (!d.value.trim()) return
      const relPath = joinRelPath(currentRelPath.value, d.value)
      await api.writeTextFile({
        rootId: currentRootId.value,
        relPath,
        content: '',
      })
      dialog.value = { kind: 'none' }
      await loadDirectory(currentRootId.value, currentRelPath.value, false)
      desktopStore.openWindow({
        title: `텍스트 편집기 - ${d.value.trim()}`,
        payload: {
          kind: 'code-editor',
          rootId: currentRootId.value,
          relPath,
          fileName: d.value.trim(),
        },
      })
      return
    } else if (d.kind === 'rename') {
      if (!d.value.trim() || d.value.trim() === d.entry.name) {
        dialog.value = { kind: 'none' }
        return
      }
      const parentParts = d.entry.relPath.split('/')
      parentParts.pop()
      const parentRel = parentParts.join('/')
      await api.renameEntry({
        rootId: currentRootId.value,
        fromRel: d.entry.relPath,
        toRel: joinRelPath(parentRel, d.value),
      })
    } else if (d.kind === 'delete') {
      const total = d.entries.length
      const taskId = tasksStore.startTask({
        kind: 'delete',
        title: total === 1 ? `삭제 (${d.entries[0]?.name ?? ''})` : `항목 ${total}개 삭제`,
        detail: currentRootId.value,
        progress: 0,
      })
      try {
        for (let i = 0; i < total; i++) {
          const target = d.entries[i]
          if (!target) continue
          await api.deleteEntry({
            rootId: currentRootId.value,
            relPath: target.relPath,
            permanent: permanentDeleteChecked.value || isInRecycleBin.value,
          })
          tasksStore.updateTask(taskId, {
            progress: Math.round(((i + 1) / total) * 100),
          })
        }
        tasksStore.finishTask(taskId, `${total}개 항목 삭제 완료`)
      } catch (delErr) {
        tasksStore.failTask(taskId, delErr instanceof Error ? delErr.message : '삭제 실패')
        throw delErr
      }
    }

    dialog.value = { kind: 'none' }
    emitDsmFilesChanged([currentRootId.value])
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '작업 처리 실패'
  }
}

function openShareForSelection(): void {
  closePopups()
  if (!currentRootId.value) return
  const entry = selectedEntry.value
  if (entry) {
    shareTarget.value = {
      rootId: currentRootId.value,
      relPath: entry.relPath,
      name: entry.name,
    }
    return
  }
  const rootName = roots.value.find((r) => r.id === currentRootId.value)?.name ?? currentRootId.value
  shareTarget.value = {
    rootId: currentRootId.value,
    relPath: currentRelPath.value,
    name: currentRelPath.value || rootName,
  }
}

async function downloadSelectionOrFolder(): Promise<void> {
  closePopups()
  if (!currentRootId.value || downloadingZip.value) return
  if (selectedEntries.value.length > 1) {
    downloadingZip.value = true
    errorMessage.value = ''
    const count = selectedEntries.value.length
    const taskId = tasksStore.startTask({
      kind: 'zip',
      title: `ZIP 압축 다운로드 (${count}개)`,
      detail: '서버에서 ZIP 압축 생성 중...',
      progress: null,
    })
    try {
      await api.downloadBatchZip({
        rootId: currentRootId.value,
        relPaths: selectedEntries.value.map((e) => e.relPath),
      })
      tasksStore.finishTask(taskId, 'ZIP 다운로드가 시작되었습니다.')
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'ZIP 다운로드에 실패했습니다.'
      errorMessage.value = msg
      tasksStore.failTask(taskId, msg)
    } finally {
      downloadingZip.value = false
    }
    return
  }
  const targetRel = selectedEntry.value ? selectedEntry.value.relPath : currentRelPath.value
  window.open(api.downloadUrl({ rootId: currentRootId.value, relPath: targetRel }), '_blank')
}
</script>

<template>
  <div
    ref="containerRef"
    class="relative flex h-full w-full overflow-hidden bg-white text-[12px] text-[#333f4d]"
    @click="closePopups"
    @dragover="handleRootDragOver"
    @dragleave="handleRootDragLeave"
    @drop="handleDrop"
  >
    <input
      ref="fileInputRef"
      type="file"
      multiple
      class="hidden"
      @change="handleFileInputChange"
    />
    <input
      ref="folderInputRef"
      type="file"
      webkitdirectory
      multiple
      class="hidden"
      @change="handleFolderInputChange"
    />

    <!-- Synology DSM 7 Left Folder Tree Sidebar (Desktop) -->
    <aside v-if="sidebarOpen && !uiStore.isMobileLayout" class="flex w-52 shrink-0 flex-col border-r border-[#e5e9ef] bg-white">
      <div class="min-h-0 flex-1 overflow-y-auto px-2 py-2.5">
        <!-- Server Root Tree Header -->
        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-1 rounded-[4px] px-1.5 py-1.5 text-left text-[12.5px] font-bold text-[#2b3643] hover:bg-[#f4f7fa]"
          @click="serverTreeExpanded = !serverTreeExpanded"
        >
          <ChevronDown v-if="serverTreeExpanded" class="h-3.5 w-3.5 shrink-0 text-[#5a6776]" />
          <ChevronRight v-else class="h-3.5 w-3.5 shrink-0 text-[#5a6776]" />
          <span class="truncate">{{ settingsStore.siteTitle }}</span>
        </button>

        <!-- Mounted Shared Folders Tree -->
        <nav v-if="serverTreeExpanded" class="mt-0.5 space-y-0.5 pl-2">
          <div v-for="root in roots" :key="root.id">
            <div
              class="flex w-full items-center rounded-[4px] transition-colors"
              :class="
                dropTargetRootId === root.id
                  ? 'bg-[#dbeafe] text-[#0058cc] ring-1 ring-inset ring-[#0086e5]'
                  : currentRootId === root.id && currentRelPath === ''
                    ? 'bg-[#e7f3ff] font-medium text-[#1f2937]'
                    : 'text-[#333f4d] hover:bg-[#f4f7fa]'
              "
              @dragover.stop="handleSidebarRootDragOver($event, root)"
              @dragleave="handleSidebarRootDragLeave(root)"
              @drop.stop="handleSidebarRootDrop($event, root)"
            >
              <button
                type="button"
                class="flex h-7 w-6 shrink-0 cursor-pointer items-center justify-center text-[#7f8c9a] hover:text-[#333f4d]"
                @click.stop="toggleExpandRoot(root.id)"
              >
                <ChevronDown v-if="expandedRoots[root.id]" class="h-3.5 w-3.5" />
                <ChevronRight v-else class="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                class="flex min-w-0 flex-1 cursor-pointer items-center justify-between gap-1.5 py-1.5 pr-2 text-left text-[12.5px]"
                @click="loadDirectory(root.id, '')"
              >
                <span class="truncate">{{ root.name }}</span>
                <Lock v-if="root.readOnly" class="h-3 w-3 shrink-0 text-[#94a3b8]" title="읽기 전용" />
              </button>
            </div>

            <!-- Expanded Child Subfolders -->
            <div v-if="expandedRoots[root.id] && visibleSubfolders(root.id).length > 0" class="mt-0.5 space-y-0.5 pl-5">
              <button
                v-for="sub in visibleSubfolders(root.id)"
                :key="sub.relPath"
                type="button"
                class="flex w-full cursor-pointer items-center gap-1.5 rounded-[4px] px-2 py-1.5 text-left text-[12px] transition-colors"
                :class="[
                  currentRootId === root.id && (currentRelPath === sub.relPath || currentRelPath.startsWith(`${sub.relPath}/`))
                    ? 'bg-[#e7f3ff] font-medium text-[#1f2937]'
                    : 'text-[#4b5563] hover:bg-[#f4f7fa]',
                  sub.name.startsWith('.') ? 'opacity-65' : '',
                ]"
                @click="loadDirectory(root.id, sub.relPath)"
              >
                <ChevronRight class="h-3 w-3 shrink-0 text-[#94a3b8]" />
                <span class="truncate">{{ sub.name }}</span>
              </button>
            </div>
          </div>
        </nav>
      </div>
    </aside>

    <!-- Right Main Panel -->
    <div class="relative flex min-w-0 flex-1 flex-col bg-white">
      <!-- Mobile Shared Folder Horizontal Pill Strip -->
      <div
        v-if="uiStore.isMobileLayout && roots.length > 0"
        class="flex shrink-0 items-center gap-1.5 overflow-x-auto border-b border-[#e5e9ef] bg-[#f8fafc] px-3 py-2"
      >
        <button
          v-for="root in roots"
          :key="root.id"
          type="button"
          class="inline-flex shrink-0 cursor-pointer items-center gap-1.5 rounded-full px-3 py-1.5 text-[12.5px] font-medium transition-colors"
          :class="
            currentRootId === root.id
              ? 'bg-[#0086e5] text-white shadow-xs'
              : 'border border-[#dce2ea] bg-white text-[#334155] active:bg-[#eef2f6]'
          "
          @click="loadDirectory(root.id, '')"
        >
          <Folder class="h-3.5 w-3.5" :class="currentRootId === root.id ? 'text-white' : 'text-[#f5a623]'" />
          <span>{{ root.name }}</span>
          <Lock v-if="root.readOnly" class="h-3 w-3 opacity-75" />
        </button>
      </div>

      <!-- Top Row 1: Back / Forward / Refresh + Breadcrumb Bar (No Favorites Star) + Search -->
      <div class="flex shrink-0 items-center gap-2 px-3 pt-2.5 pb-1.5 sm:px-3.5">
        <div class="flex shrink-0 items-center gap-1">
          <button
            v-if="!uiStore.isMobileLayout"
            type="button"
            class="flex h-[29px] w-7 cursor-pointer items-center justify-center rounded-[4px] bg-[#eef2f6] text-[#5a6776] transition-colors hover:bg-[#e2e8f0] hover:text-[#1f2937]"
            :title="sidebarOpen ? '폴더 트리 숨기기' : '폴더 트리 표시'"
            @click="sidebarOpen = !sidebarOpen"
          >
            <PanelLeftClose v-if="sidebarOpen" class="h-4 w-4" />
            <PanelLeftOpen v-else class="h-4 w-4" />
          </button>
          <div class="inline-flex overflow-hidden rounded-[4px] bg-[#eef2f6]">
            <button
              type="button"
              class="flex h-[29px] w-7 cursor-pointer items-center justify-center text-[#5a6776] transition-colors hover:bg-[#e2e8f0] hover:text-[#1f2937] disabled:cursor-not-allowed disabled:opacity-35"
              :disabled="!canGoBack"
              title="뒤로"
              @click="goBack"
            >
              <ChevronLeft class="h-4 w-4" />
            </button>
            <button
              type="button"
              class="flex h-[29px] w-7 cursor-pointer items-center justify-center border-l border-white/70 text-[#5a6776] transition-colors hover:bg-[#e2e8f0] hover:text-[#1f2937] disabled:cursor-not-allowed disabled:opacity-35"
              :disabled="!canGoForward"
              title="앞으로"
              @click="goForward"
            >
              <ChevronRight class="h-4 w-4" />
            </button>
          </div>

          <button
            type="button"
            class="flex h-[29px] w-8 cursor-pointer items-center justify-center rounded-[4px] bg-[#eef2f6] text-[#5a6776] transition-colors hover:bg-[#e2e8f0] hover:text-[#1f2937] disabled:opacity-40"
            :disabled="!currentRootId"
            title="새로고침"
            @click="loadDirectory(currentRootId, currentRelPath, false)"
          >
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          </button>
        </div>

        <!-- Clean White Bordered Breadcrumb Path Bar -->
        <div class="flex h-[29px] min-w-0 flex-1 items-center gap-0.5 overflow-x-auto rounded-[4px] border border-[#d5dbe3] bg-white px-2.5 text-[12px] text-[#333f4d]">
          <button
            v-if="currentRootId"
            type="button"
            class="shrink-0 cursor-pointer whitespace-nowrap rounded-[3px] px-1 py-0.5 font-medium text-[#2b3643] hover:bg-[#eef2f6]"
            @click="loadDirectory(currentRootId, '')"
          >
            {{ roots.find((r) => r.id === currentRootId)?.name ?? currentRootId }}
          </button>
          <span v-else class="shrink-0 text-[#94a3b8]">공유 폴더 없음</span>

          <template v-for="crumb in breadcrumbs" :key="crumb.relPath">
            <ChevronRight class="h-3.5 w-3.5 shrink-0 text-[#94a3b8]" />
            <button
              type="button"
              class="shrink-0 cursor-pointer whitespace-nowrap rounded-[3px] px-1 py-0.5 text-[#333f4d] hover:bg-[#eef2f6]"
              @click="loadDirectory(currentRootId, crumb.relPath)"
            >
              {{ crumb.name }}
            </button>
          </template>
        </div>

        <!-- Right Search Input with Advanced Search Popover (Matching Synology Guide) -->
        <div class="relative w-44 shrink-0 sm:w-52" @click.stop>
          <button
            type="button"
            class="absolute top-1/2 left-1.5 z-10 flex h-6 -translate-y-1/2 cursor-pointer items-center gap-0.5 rounded px-1 text-[#0086e5] hover:bg-[#e7f3ff]"
            title="고급 검색"
            @click="advSearchOpen = !advSearchOpen; openMenu = 'none'"
          >
            <Search class="h-3.5 w-3.5" />
            <ChevronDown class="h-2.5 w-2.5" />
          </button>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="검색"
            class="dsm-input w-full pr-6 pl-10"
            @keydown.enter="runAdvancedSearch"
          />
          <button
            v-if="searchQuery || advSearchActive"
            type="button"
            class="absolute top-1/2 right-2 -translate-y-1/2 cursor-pointer text-[#94a3b8] hover:text-[#4b5563]"
            @click="exitAdvancedSearch"
          >
            <X class="h-3 w-3" />
          </button>

          <!-- Synology Advanced Search Popover -->
          <FileStationAdvancedSearch
            :open="advSearchOpen"
            v-model:keyword="advKeyword"
            v-model:recursive="advRecursive"
            v-model:kind="advKind"
            v-model:from-date="advFromDate"
            v-model:to-date="advToDate"
            v-model:min-size-m-b="advMinSizeMB"
            v-model:max-size-m-b="advMaxSizeMB"
            @close="advSearchOpen = false"
            @submit="runAdvancedSearch"
            @reset="exitAdvancedSearch(); advSearchOpen = false"
          />
        </div>
      </div>

      <!-- Top Row 2: Synology Flat Action Dropdowns (Create, Upload, Action, Tools, Settings) -->
      <div class="flex shrink-0 items-center justify-between gap-2 border-b border-[#e5e9ef] px-3.5 pb-2.5">
        <div class="flex flex-wrap items-center gap-1.5" @click.stop>
          <!-- Create Dropdown -->
          <div class="relative">
            <button
              type="button"
              class="dsm-btn"
              :disabled="!currentRootId || currentReadOnly"
              @click="toggleToolbarMenu('create')"
            >
              <span>생성</span>
              <ChevronDown class="h-3 w-3 text-[#7f8c9a]" />
            </button>
            <div
              v-if="openMenu === 'create'"
              class="absolute top-[33px] left-0 z-40 w-44 rounded-[4px] border border-[#c6ced9] bg-white py-1 shadow-[0_8px_24px_rgba(0,0,0,0.16)]"
            >
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="closePopups(); dialog = { kind: 'mkdir', value: '' }"
              >
                <FolderPlus class="h-3.5 w-3.5 text-[#f5a623]" />
                <span>새 폴더 생성</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="closePopups(); dialog = { kind: 'new-file', value: '' }"
              >
                <FilePlus2 class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>새 텍스트 파일</span>
              </button>
            </div>
          </div>

          <!-- Upload Dropdown -->
          <div class="relative">
            <button
              type="button"
              class="dsm-btn"
              :disabled="!currentRootId || currentReadOnly"
              @click="toggleToolbarMenu('upload')"
            >
              <span>업로드</span>
              <ChevronDown class="h-3 w-3 text-[#7f8c9a]" />
            </button>
            <div
              v-if="openMenu === 'upload'"
              class="absolute top-[33px] left-0 z-40 w-44 rounded-[4px] border border-[#c6ced9] bg-white py-1 shadow-[0_8px_24px_rgba(0,0,0,0.16)]"
            >
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="closePopups(); fileInputRef?.click()"
              >
                <Upload class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>파일 업로드...</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="closePopups(); folderInputRef?.click()"
              >
                <FolderPlus class="h-3.5 w-3.5 text-[#f5a623]" />
                <span>폴더 업로드...</span>
              </button>
            </div>
          </div>

          <!-- Action Dropdown -->
          <div class="relative">
            <button
              type="button"
              class="dsm-btn"
              :disabled="!currentRootId"
              @click="toggleToolbarMenu('action')"
            >
              <span>작업</span>
              <ChevronDown class="h-3 w-3 text-[#7f8c9a]" />
            </button>
            <div
              v-if="openMenu === 'action'"
              class="absolute top-[33px] left-0 z-40 w-48 rounded-[4px] border border-[#c6ced9] bg-white py-1 shadow-[0_8px_24px_rgba(0,0,0,0.16)]"
            >
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="!selectedEntry"
                @click="selectedEntry && handleOpenEntry(selectedEntry)"
              >
                <FolderOpen class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>열기</span>
              </button>
              <button
                v-if="advSearchActive && selectedEntry"
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="revealEntryLocation(selectedEntry)"
              >
                <CornerUpRight class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>파일 위치 열기</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="downloadSelectionOrFolder"
              >
                <Download class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>{{ selectedEntries.length > 1 ? `ZIP 다운로드 (${selectedEntries.length})` : '다운로드' }}</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="!selectedEntry || selectedEntry.isDir"
                @click="openSelectedInEditor"
              >
                <FileCode2 class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>텍스트 편집기로 열기</span>
              </button>
              <button
                v-if="canExtractSelected"
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="extractSelectedZip"
              >
                <PackageOpen class="h-3.5 w-3.5 text-[#7c3aed]" />
                <span>여기에 압축 풀기</span>
              </button>
              <div class="my-1 border-t border-[#eef2f6]" />
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="selectedEntries.length === 0"
                @click="copySelectionToClipboard('copy')"
              >
                <Copy class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>복사</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="selectedEntries.length === 0 || currentReadOnly"
                @click="copySelectionToClipboard('cut')"
              >
                <Scissors class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>잘라내기</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="!clipboard || currentReadOnly"
                @click="pasteClipboardHere"
              >
                <ClipboardPaste class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>여기에 붙여넣기</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="selectedEntries.length === 0 || currentReadOnly"
                @click="openMoveModal"
              >
                <FolderInput class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>{{ selectedEntries.length > 1 ? `이동 (${selectedEntries.length})...` : '이동...' }}</span>
              </button>
              <div class="my-1 border-t border-[#eef2f6]" />
              <button
                v-if="isInRecycleBin && selectedEntries.length > 0 && !currentReadOnly"
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#15803d] hover:bg-[#f0fdf4]"
                @click="restoreSelectedFromRecycle"
              >
                <RotateCcw class="h-3.5 w-3.5" />
                <span>휴지통에서 복원</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="openShareForSelection"
              >
                <Share2 class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>공유 링크 생성</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="!selectedEntry || currentReadOnly"
                @click="openRenameDialog"
              >
                <Pencil class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>이름 변경</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="openPropertiesModal"
              >
                <Info class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>속성</span>
              </button>
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#d9304f] hover:bg-[#fff0f2] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="selectedEntries.length === 0 || currentReadOnly"
                @click="openDeleteDialog"
              >
                <Trash2 class="h-3.5 w-3.5" />
                <span>{{ selectedEntries.length > 1 ? `삭제 (${selectedEntries.length})` : '삭제' }}</span>
              </button>
            </div>
          </div>

          <!-- Tools Dropdown -->
          <div class="relative">
            <button
              type="button"
              class="dsm-btn"
              @click="toggleToolbarMenu('tools')"
            >
              <span>도구</span>
              <ChevronDown class="h-3 w-3 text-[#7f8c9a]" />
            </button>
            <div
              v-if="openMenu === 'tools'"
              class="absolute top-[33px] left-0 z-40 w-48 rounded-[4px] border border-[#c6ced9] bg-white py-1 shadow-[0_8px_24px_rgba(0,0,0,0.16)]"
            >
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6] disabled:cursor-not-allowed disabled:opacity-40"
                :disabled="!selectedEntry || selectedEntry.isDir || selectedEntry.kind !== 'video' || currentReadOnly"
                :title="
                  !selectedEntry || selectedEntry.isDir || selectedEntry.kind !== 'video'
                    ? '변환할 영상 파일을 먼저 선택하세요'
                    : 'MP4 (H.264/AAC)로 변환'
                "
                @click="selectedEntry && openConvertDialogFor(selectedEntry)"
              >
                <Film class="h-3.5 w-3.5 text-[#0086e5]" />
                <span>MP4 (H.264/AAC)로 변환</span>
              </button>
              <div class="my-1 border-t border-[#eef2f6]" />
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="toggleHiddenFiles"
              >
                <Eye v-if="showHiddenFiles" class="h-3.5 w-3.5 text-[#0086e5]" />
                <EyeOff v-else class="h-3.5 w-3.5 text-[#7f8c9a]" />
                <span>{{ showHiddenFiles ? '숨김 파일 숨기기' : '숨김 파일 표시' }}</span>
              </button>
              <div class="my-1 border-t border-[#eef2f6]" />
              <button
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="openShareManager"
              >
                <Link2 class="h-3.5 w-3.5 text-[#0ea5a0]" />
                <span>공유 링크 관리</span>
              </button>
              <button
                v-if="authStore.accessTier === 'private'"
                type="button"
                class="flex w-full cursor-pointer items-center gap-2 px-3 py-1.5 text-left text-[12px] text-[#333f4d] hover:bg-[#eef2f6]"
                @click="openMountManager"
              >
                <Settings2 class="h-3.5 w-3.5 text-[#5a6776]" />
                <span>마운트 폴더 관리</span>
              </button>
            </div>
          </div>

          <!-- Settings Button -->
          <button type="button" class="dsm-btn" @click="openSettingsApp">
            <span>설정</span>
          </button>

          <span
            v-if="currentReadOnly"
            class="inline-flex h-[29px] items-center gap-1 rounded-[4px] border border-amber-300 bg-amber-50 px-2 text-[11px] font-medium text-amber-800"
          >
            <Lock class="h-3 w-3" />
            <span>읽기 전용</span>
          </span>
        </div>

        <!-- Right View & Sort Controls -->
        <div class="flex shrink-0 items-center gap-1">
          <div class="inline-flex overflow-hidden rounded-[4px] bg-[#eef2f6] p-0.5">
            <button
              type="button"
              class="flex h-[25px] w-7 cursor-pointer items-center justify-center rounded-[3px] transition-colors"
              :class="
                viewMode === 'list'
                  ? 'bg-white text-[#0086e5] shadow-xs'
                  : 'text-[#5a6776] hover:text-[#1f2937]'
              "
              title="목록 보기"
              @click="setViewMode('list')"
            >
              <List class="h-3.5 w-3.5" />
            </button>
            <button
              type="button"
              class="flex h-[25px] w-7 cursor-pointer items-center justify-center rounded-[3px] transition-colors"
              :class="
                viewMode === 'grid'
                  ? 'bg-white text-[#0086e5] shadow-xs'
                  : 'text-[#5a6776] hover:text-[#1f2937]'
              "
              title="썸네일 그리드 보기"
              @click="setViewMode('grid')"
            >
              <LayoutGrid class="h-3.5 w-3.5" />
            </button>
          </div>
          <button
            type="button"
            class="flex h-[29px] w-8 shrink-0 cursor-pointer items-center justify-center rounded-[4px] transition-colors"
            :class="
              showHiddenFiles
                ? 'bg-[#e7f3ff] text-[#0086e5] ring-1 ring-inset ring-[#b6dcfb] hover:bg-[#dbeafe]'
                : 'bg-[#eef2f6] text-[#5a6776] hover:bg-[#e2e8f0] hover:text-[#1f2937]'
            "
            :title="showHiddenFiles ? '숨김 파일 숨기기 (Cmd/Ctrl+Shift+.)' : '숨김 파일 표시 (Cmd/Ctrl+Shift+.)'"
            @click="toggleHiddenFiles"
          >
            <Eye v-if="showHiddenFiles" class="h-3.5 w-3.5" />
            <EyeOff v-else class="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            class="flex h-[29px] w-8 shrink-0 cursor-pointer items-center justify-center rounded-[4px] bg-[#eef2f6] text-[#5a6776] transition-colors hover:bg-[#e2e8f0] hover:text-[#1f2937]"
            title="정렬 방향 전환"
            @click="sortDir = sortDir === 'asc' ? 'desc' : 'asc'"
          >
            <ArrowUpDown class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      <!-- Recursive / Advanced Search Active Banner -->
      <div
        v-if="advSearchActive"
        class="flex items-center justify-between gap-2 border-b border-[#b6dcfb] bg-[#e7f3ff] px-3.5 py-1.5 text-[12px] text-[#005fa8]"
      >
        <span class="truncate font-medium">
          하위 폴더 포함 검색 결과 {{ visibleEntries.length }}건
          <template v-if="advSearchTruncated"> (상위 300건만 표시)</template>
        </span>
        <button type="button" class="dsm-btn !h-6 !px-2 !text-[11px]" @click="exitAdvancedSearch">
          검색 종료
        </button>
      </div>

      <!-- Recycle Bin Banner -->
      <div
        v-if="isInRecycleBin"
        class="flex items-center justify-between gap-2 border-b border-[#bbf7d0] bg-[#f0fdf4] px-3.5 py-1.5 text-[12px] text-[#15803d]"
      >
        <span class="truncate font-medium">
          휴지통 (#recycle) — 항목을 우클릭해 복원하거나 영구 삭제할 수 있습니다.
        </span>
        <button
          v-if="!currentReadOnly"
          type="button"
          class="dsm-btn dsm-btn-danger !h-6 !px-2.5 !text-[11px]"
          @click="handleEmptyRecycleBin"
        >
          휴지통 비우기
        </button>
      </div>

      <!-- Inline Upload Progress Bar -->
      <div
        v-if="uploadProgress.active"
        class="flex items-center gap-3 border-b border-[#b6dcfb] bg-[#e7f3ff] px-3.5 py-1.5 text-[12px]"
      >
        <span class="truncate font-medium text-[#005fa8]">업로드 중: {{ uploadProgress.fileName }}</span>
        <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-[#cbd5e1]">
          <div class="h-full bg-[#0086e5] transition-all" :style="{ width: `${uploadProgress.percent}%` }" />
        </div>
        <span class="tabular-nums font-medium text-[#005fa8]">{{ uploadProgress.percent }}%</span>
      </div>

      <!-- Error Bar -->
      <div
        v-if="errorMessage"
        class="border-b border-[#f5c2c7] bg-[#fff5f5] px-3.5 py-1.5 text-[12px] font-medium text-[#d9304f]"
      >
        {{ errorMessage }}
      </div>

      <!-- Main File Area (List Table or Thumbnail Grid) -->
      <div
        class="min-h-0 flex-1 overflow-auto bg-white"
        @click.self="clearSelection"
        @contextmenu="handleBlankContextMenu"
      >
        <table v-if="viewMode === 'list'" class="w-full table-fixed border-collapse bg-white text-left text-[12.5px]">
          <thead class="sticky top-0 z-10 h-9 border-b border-[#e5e9ef] bg-white text-[12px] text-[#7f8c9a]">
            <tr>
              <th class="w-9 px-2 text-center">
                <input
                  type="checkbox"
                  class="h-3.5 w-3.5 cursor-pointer accent-[#0086e5]"
                  :checked="allVisibleSelected"
                  :disabled="visibleEntries.length === 0"
                  title="전체 선택"
                  @change="toggleSelectAll"
                />
              </th>
              <th
                class="cursor-pointer select-none border-r border-[#eef2f6] px-3 font-medium hover:bg-[#f6f8fa]"
                @click="toggleSort('name')"
              >
                <span class="inline-flex items-center gap-1">
                  <span>이름</span>
                  <ArrowUp v-if="sortField === 'name' && sortDir === 'asc'" class="h-3 w-3 text-[#0086e5]" />
                  <ArrowDown v-else-if="sortField === 'name' && sortDir === 'desc'" class="h-3 w-3 text-[#0086e5]" />
                </span>
              </th>
              <th
                class="hidden w-24 cursor-pointer select-none border-r border-[#eef2f6] px-3 font-medium hover:bg-[#f6f8fa] sm:table-cell"
                @click="toggleSort('size')"
              >
                <span class="inline-flex items-center gap-1">
                  <span>크기</span>
                  <ArrowUp v-if="sortField === 'size' && sortDir === 'asc'" class="h-3 w-3 text-[#0086e5]" />
                  <ArrowDown v-else-if="sortField === 'size' && sortDir === 'desc'" class="h-3 w-3 text-[#0086e5]" />
                </span>
              </th>
              <th
                class="hidden w-28 cursor-pointer select-none border-r border-[#eef2f6] px-3 font-medium hover:bg-[#f6f8fa] md:table-cell"
                @click="toggleSort('type')"
              >
                <span class="inline-flex items-center gap-1">
                  <span>파일 유형</span>
                  <ArrowUp v-if="sortField === 'type' && sortDir === 'asc'" class="h-3 w-3 text-[#0086e5]" />
                  <ArrowDown v-else-if="sortField === 'type' && sortDir === 'desc'" class="h-3 w-3 text-[#0086e5]" />
                </span>
              </th>
              <th
                class="hidden w-44 cursor-pointer select-none px-3 font-medium hover:bg-[#f6f8fa] sm:table-cell"
                @click="toggleSort('modTime')"
              >
                <span class="inline-flex items-center gap-1">
                  <span>수정한 날짜</span>
                  <ArrowUp v-if="sortField === 'modTime' && sortDir === 'asc'" class="h-3 w-3 text-[#0086e5]" />
                  <ArrowDown v-else-if="sortField === 'modTime' && sortDir === 'desc'" class="h-3 w-3 text-[#0086e5]" />
                </span>
              </th>
              <th class="w-9 px-1" />
            </tr>
          </thead>
          <tbody>
            <tr v-if="!loading && visibleEntries.length === 0">
              <td colspan="6" class="px-4 py-16 text-center text-[12px] text-[#7f8c9a]">
                {{
                  searchQuery.trim()
                    ? `'${searchQuery.trim()}'에 일치하는 항목이 없습니다.`
                    : '이 폴더는 비어 있습니다. 파일을 끌어다 놓거나 상단의 업로드 메뉴를 사용하세요.'
                }}
              </td>
            </tr>
            <tr
              v-for="entry in visibleEntries"
              :key="entry.relPath"
              :draggable="!uiStore.isMobileLayout"
              class="cursor-pointer select-none border-b border-[#f3f6f9] transition-colors"
              :class="[
                uiStore.isMobileLayout ? 'h-[56px]' : 'h-[36px]',
                dropTargetFolderRel === entry.relPath
                  ? 'bg-[#dbeafe] text-[#0058cc] ring-1 ring-inset ring-[#0086e5]'
                  : selectedPathSet.has(entry.relPath)
                    ? 'bg-[#e7f3ff] text-[#1f2937]'
                    : 'text-[#333f4d] hover:bg-[#f6f9fc] active:bg-[#eef4fb]',
              ]"
              @dragstart="handleEntryDragStart($event, entry)"
              @dragover="handleFolderRowDragOver($event, entry)"
              @dragleave="handleFolderRowDragLeave(entry)"
              @drop="handleFolderRowDrop($event, entry)"
              @click="handleRowClick($event, entry)"
              @dblclick="!uiStore.isMobileLayout && handleOpenEntry(entry)"
              @contextmenu="handleRowContextMenu($event, entry)"
            >
              <td class="px-2 text-center" @click.stop>
                <input
                  type="checkbox"
                  class="cursor-pointer accent-[#0086e5]"
                  :class="uiStore.isMobileLayout ? 'h-4 w-4' : 'h-3.5 w-3.5'"
                  :checked="selectedPathSet.has(entry.relPath)"
                  @change="toggleCheckbox(entry)"
                />
              </td>
              <td class="px-2.5 sm:px-3">
                <div class="flex min-w-0 items-center gap-2.5" :class="entry.name.startsWith('.') ? 'opacity-65' : ''">
                  <component
                    :is="iconForKind(entry.kind)"
                    class="shrink-0"
                    :class="[
                      uiStore.isMobileLayout ? 'h-5.5 w-5.5' : 'h-4.5 w-4.5',
                      iconBadgeClass(entry.kind, entry.name),
                    ]"
                  />
                  <div class="min-w-0 flex-1">
                    <div
                      class="truncate"
                      :class="uiStore.isMobileLayout ? 'text-[13.5px] font-medium text-[#1e293b]' : ''"
                      :title="entry.relPath"
                    >
                      {{ entry.name }}
                    </div>
                    <button
                      v-if="advSearchActive && parentRelOf(entry.relPath)"
                      type="button"
                      class="block max-w-full cursor-pointer truncate text-left font-mono text-[10.5px] text-[#64748b] hover:text-[#0086e5] hover:underline"
                      :title="`${parentRelOf(entry.relPath)} 폴더로 이동`"
                      @click.stop="revealEntryLocation(entry)"
                    >
                      {{ parentRelOf(entry.relPath) }}
                    </button>
                    <div
                      v-if="uiStore.isMobileLayout"
                      class="mt-0.5 truncate text-[11px] text-[#64748b]"
                    >
                      {{ entry.isDir ? '폴더' : `${formatBytes(entry.size)} · ${fileTypeLabel(entry)}` }}
                    </div>
                  </div>
                </div>
              </td>
              <td class="hidden whitespace-nowrap px-3 tabular-nums text-[#5a6776] sm:table-cell">
                {{ entry.isDir ? '-' : formatBytes(entry.size) }}
              </td>
              <td class="hidden whitespace-nowrap px-3 text-[#5a6776] md:table-cell">
                {{ fileTypeLabel(entry) }}
              </td>
              <td class="hidden whitespace-nowrap px-3 tabular-nums text-[#5a6776] sm:table-cell">
                {{ formatDateTime(entry.modTime) }}
              </td>
              <td class="px-1 text-center" @click.stop>
                <button
                  type="button"
                  class="inline-flex cursor-pointer items-center justify-center rounded text-[#7f8c9a] transition-colors hover:bg-[#e2e8f0] hover:text-[#1f2937] active:bg-[#e2e8f0]"
                  :class="uiStore.isMobileLayout ? 'h-8 w-8' : 'h-6 w-6'"
                  title="작업 메뉴"
                  @click="handleRowContextMenu($event, entry)"
                >
                  <MoreVertical :class="uiStore.isMobileLayout ? 'h-4 w-4' : 'h-3.5 w-3.5'" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Thumbnail Grid View -->
        <div v-else class="min-h-full p-3 sm:p-3.5" @click.self="clearSelection">
          <div v-if="loading" class="py-12 text-center text-[12.5px] text-[#7f8c9a]">
            불러오는 중...
          </div>
          <div v-else-if="visibleEntries.length === 0" class="py-12 text-center text-[12.5px] text-[#7f8c9a]">
            {{
              searchQuery.trim()
                ? `'${searchQuery.trim()}'에 일치하는 항목이 없습니다.`
                : '이 폴더는 비어 있습니다. 파일을 끌어다 놓거나 상단의 업로드 메뉴를 사용하세요.'
            }}
          </div>
          <div
            v-else
            class="grid grid-cols-2 gap-2.5 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6"
            @click.self="clearSelection"
          >
            <div
              v-for="entry in visibleEntries"
              :key="entry.relPath"
              :draggable="!uiStore.isMobileLayout"
              class="group relative flex cursor-pointer select-none flex-col overflow-hidden rounded-[6px] border transition-all"
              :class="[
                dropTargetFolderRel === entry.relPath
                  ? 'border-[#0086e5] bg-[#dbeafe] ring-2 ring-[#0086e5]/40'
                  : selectedPathSet.has(entry.relPath)
                    ? 'border-[#0086e5] bg-[#e7f3ff] ring-1 ring-[#0086e5]/30'
                    : 'border-[#e5e9ef] bg-white hover:border-[#cbd5e1] hover:shadow-xs',
                entry.name.startsWith('.') ? 'opacity-65' : '',
              ]"
              @dragstart="handleEntryDragStart($event, entry)"
              @dragover="handleFolderRowDragOver($event, entry)"
              @dragleave="handleFolderRowDragLeave(entry)"
              @drop="handleFolderRowDrop($event, entry)"
              @click="handleRowClick($event, entry)"
              @dblclick="!uiStore.isMobileLayout && handleOpenEntry(entry)"
              @contextmenu="handleRowContextMenu($event, entry)"
            >
              <!-- Checkbox overlay -->
              <div
                class="absolute top-1.5 left-1.5 z-10 flex h-6 w-6 items-center justify-center rounded-[4px] bg-white/85 shadow-xs backdrop-blur-xs transition-opacity"
                :class="
                  selectedPathSet.has(entry.relPath) || (uiStore.isMobileLayout && selectedPaths.length > 0)
                    ? 'opacity-100'
                    : 'opacity-0 group-hover:opacity-100'
                "
                @click.stop
              >
                <input
                  type="checkbox"
                  class="h-3.5 w-3.5 cursor-pointer accent-[#0086e5]"
                  :checked="selectedPathSet.has(entry.relPath)"
                  @change="toggleCheckbox(entry)"
                />
              </div>

              <!-- Context Menu button overlay -->
              <button
                type="button"
                class="absolute top-1.5 right-1.5 z-10 flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] bg-white/85 text-[#475569] shadow-xs backdrop-blur-xs transition-opacity hover:bg-white hover:text-[#0f172a]"
                :class="
                  uiStore.isMobileLayout || selectedPathSet.has(entry.relPath)
                    ? 'opacity-100'
                    : 'opacity-0 group-hover:opacity-100'
                "
                title="작업 메뉴"
                @click.stop="handleRowContextMenu($event, entry)"
              >
                <MoreVertical class="h-3.5 w-3.5" />
              </button>

              <!-- Thumbnail / Icon Preview -->
              <div class="relative flex aspect-[4/3] w-full items-center justify-center overflow-hidden bg-[#f4f7fa]">
                <img
                  v-if="hasThumbnail(entry)"
                  :src="api.mediaThumbnailUrl({ rootId: currentRootId, relPath: entry.relPath })"
                  :alt="entry.name"
                  loading="lazy"
                  decoding="async"
                  class="h-full w-full object-cover transition-transform duration-200 group-hover:scale-[1.03]"
                  @error="markThumbFailed(entry.relPath)"
                />
                <component
                  :is="iconForKind(entry.kind)"
                  v-else
                  class="h-11 w-11 shrink-0"
                  :class="iconBadgeClass(entry.kind, entry.name)"
                />
                <span
                  v-if="entry.kind === 'video' && hasThumbnail(entry)"
                  class="pointer-events-none absolute right-1.5 bottom-1.5 inline-flex items-center gap-1 rounded-[4px] bg-black/65 px-1.5 py-0.5 text-[10px] font-medium text-white backdrop-blur-xs"
                >
                  <Film class="h-3 w-3" />
                  <span>영상</span>
                </span>
              </div>

              <!-- Caption -->
              <div class="flex flex-col gap-0.5 px-2 py-1.5">
                <div
                  class="truncate text-[12px] font-medium text-[#1e293b]"
                  :title="entry.name"
                >
                  {{ entry.name }}
                </div>
                <button
                  v-if="advSearchActive && parentRelOf(entry.relPath)"
                  type="button"
                  class="block max-w-full cursor-pointer truncate text-left text-[10px] text-[#0074cc] hover:underline"
                  :title="`${parentRelOf(entry.relPath)} 폴더로 이동`"
                  @click.stop="revealEntryLocation(entry)"
                >
                  /{{ parentRelOf(entry.relPath) }}
                </button>
                <div class="truncate text-[10.5px] tabular-nums text-[#64748b]">
                  {{ entry.isDir ? '폴더' : `${formatBytes(entry.size)} · ${fileTypeLabel(entry)}` }}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Mobile Multi-Select Floating Action Bar -->
      <div
        v-if="uiStore.isMobileLayout && selectedEntries.length > 0"
        class="flex shrink-0 items-center justify-between gap-2 border-t border-[#b6dcfb] bg-[#e7f3ff] px-3 py-2 text-[12.5px]"
      >
        <span class="font-semibold text-[#005fa8]">{{ selectedEntries.length }}개 선택됨</span>
        <div class="flex items-center gap-1.5">
          <button
            v-if="!currentReadOnly"
            type="button"
            class="dsm-btn !h-8 !bg-white !px-2.5"
            @click="openMoveModal"
          >
            <FolderInput class="h-3.5 w-3.5 text-[#0086e5]" />
            <span>이동</span>
          </button>
          <button
            type="button"
            class="dsm-btn !h-8 !bg-white !px-2.5"
            @click="downloadSelectionOrFolder"
          >
            <Download class="h-3.5 w-3.5 text-[#0086e5]" />
            <span>저장</span>
          </button>
          <button
            v-if="!currentReadOnly"
            type="button"
            class="dsm-btn dsm-btn-danger !h-8 !px-2.5"
            @click="openDeleteDialog"
          >
            <Trash2 class="h-3.5 w-3.5" />
            <span>삭제</span>
          </button>
          <button
            type="button"
            class="dsm-btn !h-8 !bg-white !px-2"
            @click="clearSelection"
          >
            해제
          </button>
        </div>
      </div>

      <!-- Bottom Status Bar (Matching Official DSM 7 Right-Aligned Count + Blue Refresh) -->
      <div class="flex h-8 shrink-0 items-center justify-between gap-3 border-t border-[#e5e9ef] bg-white px-3.5 text-[11.5px] text-[#5a6776]">
        <span class="truncate">
          <template v-if="selectedEntries.length > 1">
            {{ selectedEntries.length }}개 항목 선택됨 (우클릭으로 다운로드 · 삭제)
          </template>
          <template v-else-if="selectedEntry">
            {{ selectedEntry.name }}
          </template>
        </span>

        <div class="flex shrink-0 items-center gap-2.5">
          <span class="whitespace-nowrap tabular-nums">
            {{ visibleEntries.length }}개 항목
          </span>
          <div class="h-3.5 w-px bg-[#e5e9ef]" />
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded text-[#0086e5] transition-colors hover:bg-[#e7f3ff]"
            title="새로고침"
            @click="loadDirectory(currentRootId, currentRelPath, false)"
          >
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          </button>
        </div>
      </div>

      <!-- Drag & Drop Overlay -->
      <div
        v-if="dragKind === 'os-files' || (dragKind === 'dsm-entry' && dropTargetFolderRel === null && dropTargetRootId === null)"
        class="pointer-events-none absolute inset-0 z-20 flex items-center justify-center border-2 border-dashed border-[#0086e5] bg-[#e7f3ff]/75"
      >
        <div class="rounded-[6px] border border-[#b6dcfb] bg-white px-4 py-2.5 text-[12.5px] font-semibold text-[#005fa8] shadow-md">
          {{
            dragKind === 'dsm-entry'
              ? '여기에 놓아 현재 폴더로 이동'
              : '여기에 놓아 현재 폴더에 업로드'
          }}
        </div>
      </div>
    </div>

    <!-- Synology DSM 7 Right-Click Context Menu / Mobile Bottom Action Sheet -->
    <FileStationContextMenu
      ref="contextMenuCompRef"
      :menu="contextMenu"
      :is-mobile="uiStore.isMobileLayout"
      :selected-entry="selectedEntry"
      :selected-count="selectedEntries.length"
      :adv-search-active="advSearchActive"
      :can-extract-selected="canExtractSelected"
      :is-in-recycle-bin="isInRecycleBin"
      :current-read-only="currentReadOnly"
      :clipboard-count="clipboard?.items.length ?? 0"
      @close="closePopups"
      @open-entry="handleOpenEntry"
      @reveal-location="revealEntryLocation"
      @download="downloadSelectionOrFolder"
      @open-in-editor="openSelectedInEditor"
      @extract-zip="extractSelectedZip"
      @restore="restoreSelectedFromRecycle"
      @copy="copySelectionToClipboard('copy')"
      @cut="copySelectionToClipboard('cut')"
      @paste="pasteClipboardHere"
      @move="openMoveModal"
      @share="openShareForSelection"
      @rename="openRenameDialog"
      @properties="openPropertiesModal"
      @delete="openDeleteDialog"
      @mkdir="closePopups(); dialog = { kind: 'mkdir', value: '' }"
      @new-file="closePopups(); dialog = { kind: 'new-file', value: '' }"
      @upload="closePopups(); fileInputRef?.click()"
      @refresh="loadDirectory(currentRootId, currentRelPath, false)"
    />

    <!-- Modal Dialog (Create Folder / New File / Rename / Delete) -->
    <FileStationDialogModal
      :dialog="dialog"
      :untitled-folder-placeholder="pickUntitledFolderName(entries)"
      :is-in-recycle-bin="isInRecycleBin"
      v-model:permanent-delete="permanentDeleteChecked"
      @close="dialog = { kind: 'none' }"
      @submit="submitDialog"
      @update:value="updateDialogValue"
    />

    <!-- Properties Modal -->
    <FileStationPropertiesModal
      :open="propModalOpen"
      :root-id="currentRootId"
      :rel-path="propTargetRel"
      :read-only="currentReadOnly"
      @close="propModalOpen = false"
      @error="errorMessage = $event"
      @convert="openConvertDialogFor"
    />

    <!-- Move Destination Modal -->
    <FileStationMoveModal
      :open="moveModalOpen"
      :items="moveItems"
      :source-root-id="currentRootId"
      :source-rel-path="currentRelPath"
      :roots="roots"
      :show-hidden-files="showHiddenFiles"
      @close="moveModalOpen = false"
      @moved="selectedPaths = []"
    />

    <!-- Video Convert Modal -->
    <FileStationConvertModal
      :target="convertTarget"
      @close="convertTarget = null"
      @error="errorMessage = $event"
    />

    <ShareModal
      v-if="shareTarget"
      :target-root-id="shareTarget.rootId"
      :target-rel-path="shareTarget.relPath"
      :target-name="shareTarget.name"
      @close="shareTarget = null"
    />
  </div>
</template>
