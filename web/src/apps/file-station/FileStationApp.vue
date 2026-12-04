<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Folder,
  Film,
  FileCode2,
  FileText,
  Image,
  Music,
  FolderArchive,
  Upload,
  FolderPlus,
  RefreshCw,
  Download,
  Share2,
  Pencil,
  Trash2,
  ChevronRight,
  FilePlus2,
  Settings2,
  Lock,
  Search,
  ArrowUp,
  ArrowDown,
  X,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useDesktopStore } from '../../stores/desktop'
import { useMountsStore } from '../../stores/mounts'
import { useTasksStore } from '../../stores/tasks'
import type { FileEntry, FileKind, MountRoot } from '../../types/api'
import {
  emitDsmFilesChanged,
  hasDsmFileDragData,
  onDsmFilesChanged,
  readDsmFileDragData,
  setDsmFileDragData,
  type DsmFileDragPayload,
} from '../../utils/fileDrag'
import { formatBytes, formatDateTime } from '../../utils/format'
import ShareModal from './ShareModal.vue'

const props = defineProps<{
  readonly windowId: string
  readonly initialRootId?: string
  readonly initialPath?: string
}>()

const authStore = useAuthStore()
const desktopStore = useDesktopStore()
const mountsStore = useMountsStore()
const tasksStore = useTasksStore()

type SortField = 'name' | 'size' | 'modTime'
type SortDir = 'asc' | 'desc'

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
const downloadingZip = ref(false)
const loading = ref(false)
const errorMessage = ref('')
const dragKind = ref<'none' | 'os-files' | 'dsm-entry'>('none')
const dropTargetFolderRel = ref<string | null>(null)
const dropTargetRootId = ref<string | null>(null)
const movingItem = ref(false)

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

type DialogState =
  | { readonly kind: 'none' }
  | { readonly kind: 'mkdir'; value: string }
  | { readonly kind: 'new-file'; value: string }
  | { readonly kind: 'rename'; readonly entry: FileEntry; value: string }
  | { readonly kind: 'delete'; readonly entries: readonly FileEntry[] }

const dialog = ref<DialogState>({ kind: 'none' })
const shareTarget = ref<{ readonly rootId: string; readonly relPath: string; readonly name: string } | null>(null)

const visibleEntries = computed<readonly FileEntry[]>(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const filtered = q
    ? entries.value.filter((entry) => entry.name.toLowerCase().includes(q))
    : entries.value.slice()

  const dirMul = sortDir.value === 'asc' ? 1 : -1
  return filtered.slice().sort((a, b) => {
    if (a.isDir !== b.isDir) {
      return a.isDir ? -1 : 1
    }
    switch (sortField.value) {
      case 'size':
        return (a.size - b.size) * dirMul
      case 'modTime':
        return (a.modTime - b.modTime) * dirMul
      case 'name':
      default:
        return a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' }) * dirMul
    }
  })
})

const selectedPathSet = computed(() => new Set(selectedPaths.value))

const selectedEntries = computed<readonly FileEntry[]>(() =>
  entries.value.filter((e) => selectedPathSet.value.has(e.relPath)),
)

const selectedEntry = computed<FileEntry | null>(() => {
  if (selectedEntries.value.length !== 1) return null
  return selectedEntries.value[0] ?? null
})

const allVisibleSelected = computed(
  () => visibleEntries.value.length > 0 && visibleEntries.value.every((e) => selectedPathSet.value.has(e.relPath)),
)

function toggleSort(field: SortField): void {
  if (sortField.value === field) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortDir.value = field === 'name' ? 'asc' : 'desc'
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

async function loadDirectory(rootId: string, relPath: string): Promise<void> {
  if (!rootId) return
  loading.value = true
  errorMessage.value = ''
  try {
    const res = await api.listFiles({ rootId, relPath })
    currentRootId.value = res.rootId
    currentRelPath.value = res.relPath
    currentReadOnly.value = res.readOnly
    entries.value = res.entries
    selectedPaths.value = []
    lastSelectedRelPath.value = null
    searchQuery.value = ''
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

onMounted(() => {
  void refreshRoots(props.initialRootId, props.initialPath)
  unsubscribeFilesChanged = onDsmFilesChanged(({ roots: changedRoots }) => {
    if (currentRootId.value && changedRoots.includes(currentRootId.value)) {
      void loadDirectory(currentRootId.value, currentRelPath.value)
    }
  })
})

onUnmounted(() => {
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
  desktopStore.openWindow({
    title: '마운트 관리',
    payload: { kind: 'mounts' },
  })
}

function handleOpenEntry(entry: FileEntry): void {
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
  const entry = selectedEntry.value
  if (!entry || currentReadOnly.value) return
  dialog.value = { kind: 'rename', entry, value: entry.name }
}

function openDeleteDialog(): void {
  if (selectedEntries.value.length === 0 || currentReadOnly.value) return
  dialog.value = { kind: 'delete', entries: selectedEntries.value }
}

function uploadFiles(fileList: FileList | readonly File[]): void {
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
    void uploadFiles(input.files)
    input.value = ''
  }
}

function parentRelOf(relPath: string): string {
  const idx = relPath.lastIndexOf('/')
  return idx === -1 ? '' : relPath.slice(0, idx)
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
    if (ev.dataTransfer) {
      ev.dataTransfer.dropEffect = 'copy'
    }
    dragKind.value = 'os-files'
  }
}

function handleRootDragLeave(ev: DragEvent): void {
  if (
    ev.currentTarget instanceof HTMLElement &&
    ev.relatedTarget instanceof Node &&
    ev.currentTarget.contains(ev.relatedTarget)
  ) {
    return
  }
  clearDragIndicators()
}

function handleDrop(ev: DragEvent): void {
  const isDsmDrag = hasDsmFileDragData(ev.dataTransfer)
  clearDragIndicators()

  if (isDsmDrag) {
    ev.preventDefault()
    const payload = readDsmFileDragData(ev.dataTransfer)
    if (!payload || !currentRootId.value) return
    if (currentReadOnly.value) {
      errorMessage.value = '읽기 전용으로 마운트된 폴더로는 이동할 수 없습니다.'
      return
    }
    void moveDraggedEntry(payload, currentRootId.value, currentRelPath.value)
    return
  }

  if (ev.dataTransfer?.files && ev.dataTransfer.files.length > 0) {
    ev.preventDefault()
    if (currentReadOnly.value) {
      errorMessage.value = '읽기 전용으로 마운트된 폴더에는 업로드할 수 없습니다.'
      return
    }
    void uploadFiles(ev.dataTransfer.files)
  }
}

function handleFolderRowDragOver(ev: DragEvent, entry: FileEntry): void {
  if (!entry.isDir || !hasDsmFileDragData(ev.dataTransfer)) {
    if (dropTargetFolderRel.value !== null) {
      dropTargetFolderRel.value = null
    }
    return
  }
  ev.preventDefault()
  ev.stopPropagation()
  if (ev.dataTransfer) {
    ev.dataTransfer.dropEffect = 'move'
  }
  dragKind.value = 'dsm-entry'
  dropTargetFolderRel.value = entry.relPath
  dropTargetRootId.value = null
}

function handleFolderRowDragLeave(entry: FileEntry): void {
  if (dropTargetFolderRel.value === entry.relPath) {
    dropTargetFolderRel.value = null
  }
}

function handleFolderRowDrop(ev: DragEvent, entry: FileEntry): void {
  if (!entry.isDir || !hasDsmFileDragData(ev.dataTransfer)) return
  ev.preventDefault()
  ev.stopPropagation()
  const payload = readDsmFileDragData(ev.dataTransfer)
  clearDragIndicators()
  if (!payload || !currentRootId.value) return
  if (currentReadOnly.value) {
    errorMessage.value = '읽기 전용으로 마운트된 폴더로는 이동할 수 없습니다.'
    return
  }
  void moveDraggedEntry(payload, currentRootId.value, entry.relPath)
}

function handleSidebarRootDragOver(ev: DragEvent, root: MountRoot): void {
  if (!hasDsmFileDragData(ev.dataTransfer)) return
  ev.preventDefault()
  if (ev.dataTransfer) {
    ev.dataTransfer.dropEffect = root.readOnly ? 'none' : 'move'
  }
  dragKind.value = 'dsm-entry'
  dropTargetRootId.value = root.id
  dropTargetFolderRel.value = null
}

function handleSidebarRootDragLeave(root: MountRoot): void {
  if (dropTargetRootId.value === root.id) {
    dropTargetRootId.value = null
  }
}

function handleSidebarRootDrop(ev: DragEvent, root: MountRoot): void {
  if (!hasDsmFileDragData(ev.dataTransfer)) return
  ev.preventDefault()
  const payload = readDsmFileDragData(ev.dataTransfer)
  clearDragIndicators()
  if (!payload) return
  if (root.readOnly) {
    errorMessage.value = '읽기 전용으로 마운트된 폴더로는 이동할 수 없습니다.'
    return
  }
  void moveDraggedEntry(payload, root.id, '')
}

function joinRelPath(base: string, leaf: string): string {
  const cleanLeaf = leaf.trim().replace(/^\/+|\/+$/g, '')
  return base ? `${base}/${cleanLeaf}` : cleanLeaf
}

async function submitDialog(): Promise<void> {
  const d = dialog.value
  if (d.kind === 'none') return
  errorMessage.value = ''

  try {
    if (d.kind === 'mkdir') {
      if (!d.value.trim()) return
      await api.mkdir({
        rootId: currentRootId.value,
        relPath: joinRelPath(currentRelPath.value, d.value),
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
      await loadDirectory(currentRootId.value, currentRelPath.value)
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

function iconForKind(kind: FileKind) {
  switch (kind) {
    case 'dir':
      return Folder
    case 'video':
      return Film
    case 'code':
      return FileCode2
    case 'image':
      return Image
    case 'audio':
      return Music
    case 'archive':
      return FolderArchive
    case 'file':
      return FileText
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}

function iconColorForKind(kind: FileKind): string {
  switch (kind) {
    case 'dir':
      return 'text-[#f59e0b] fill-[#fde68a]'
    case 'video':
      return 'text-[#e11d48]'
    case 'code':
      return 'text-[#0572ec]'
    case 'image':
      return 'text-[#0284c7]'
    case 'audio':
      return 'text-[#2563eb]'
    case 'archive':
      return 'text-[#64748b]'
    case 'file':
      return 'text-[#64748b]'
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}
</script>

<template>
  <div
    class="relative flex h-full w-full flex-col bg-white text-[12px] text-[#1e293b]"
    @dragover="handleRootDragOver"
    @dragleave="handleRootDragLeave"
    @drop="handleDrop"
  >
    <div class="flex shrink-0 flex-nowrap items-center justify-between gap-2 overflow-x-auto border-b border-[#dce2ea] bg-[#f8fafc] px-2.5 py-1.5">
      <div class="flex shrink-0 flex-nowrap items-center gap-1.5">
        <input
          ref="fileInputRef"
          type="file"
          multiple
          class="hidden"
          @change="handleFileInputChange"
        />

        <button
          v-if="!currentReadOnly"
          type="button"
          class="dsm-btn dsm-btn-primary"
          :disabled="!currentRootId"
          @click="fileInputRef?.click()"
        >
          <Upload class="h-3.5 w-3.5" />
          <span>업로드</span>
        </button>

        <button
          v-if="!currentReadOnly"
          type="button"
          class="dsm-btn"
          :disabled="!currentRootId"
          @click="dialog = { kind: 'mkdir', value: '' }"
        >
          <FolderPlus class="h-3.5 w-3.5 text-[#f59e0b]" />
          <span>새 폴더 생성</span>
        </button>

        <button
          v-if="!currentReadOnly"
          type="button"
          class="dsm-btn"
          :disabled="!currentRootId"
          @click="dialog = { kind: 'new-file', value: '' }"
        >
          <FilePlus2 class="h-3.5 w-3.5 text-[#0572ec]" />
          <span>새 파일</span>
        </button>

        <span
          v-if="currentReadOnly"
          class="inline-flex h-7 items-center gap-1 rounded-[4px] border border-amber-300 bg-amber-50 px-2 text-[11px] font-medium text-amber-800"
        >
          <Lock class="h-3 w-3" />
          <span>읽기 전용</span>
        </span>

        <button
          type="button"
          class="dsm-btn"
          :disabled="!currentRootId"
          @click="downloadSelectionOrFolder"
        >
          <Download class="h-3.5 w-3.5 text-[#475569]" />
          <span>다운로드</span>
        </button>

        <button
          type="button"
          class="dsm-btn"
          :disabled="!selectedEntry || selectedEntry.isDir"
          @click="openSelectedInEditor"
        >
          <FileCode2 class="h-3.5 w-3.5 text-[#0572ec]" />
          <span>편집</span>
        </button>

        <button
          type="button"
          class="dsm-btn"
          :disabled="!currentRootId"
          @click="openShareForSelection"
        >
          <Share2 class="h-3.5 w-3.5 text-[#475569]" />
          <span>공유 링크</span>
        </button>
      </div>

      <div class="flex shrink-0 flex-nowrap items-center gap-1.5">
        <div class="relative shrink-0">
          <Search class="pointer-events-none absolute top-1/2 left-2 h-3.5 w-3.5 -translate-y-1/2 text-[#94a3b8]" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="현재 폴더 검색..."
            class="dsm-input w-40 pr-6 pl-7"
          />
          <button
            v-if="searchQuery"
            type="button"
            class="absolute top-1/2 right-1.5 -translate-y-1/2 cursor-pointer text-[#94a3b8] hover:text-[#475569]"
            title="검색어 지우기"
            @click="searchQuery = ''"
          >
            <X class="h-3 w-3" />
          </button>
        </div>

        <button
          v-if="!currentReadOnly"
          type="button"
          class="dsm-btn"
          :disabled="!selectedEntry"
          title="이름 변경"
          @click="openRenameDialog"
        >
          <Pencil class="h-3.5 w-3.5 text-[#475569]" />
          <span>이름 변경</span>
        </button>

        <button
          v-if="!currentReadOnly"
          type="button"
          class="dsm-btn dsm-btn-danger"
          :disabled="selectedEntries.length === 0"
          title="삭제"
          @click="openDeleteDialog"
        >
          <Trash2 class="h-3.5 w-3.5" />
          <span>{{ selectedEntries.length > 1 ? `삭제 (${selectedEntries.length})` : '삭제' }}</span>
        </button>

        <button
          type="button"
          class="dsm-btn"
          :disabled="!currentRootId"
          title="새로고침"
          @click="loadDirectory(currentRootId, currentRelPath)"
        >
          <RefreshCw class="h-3.5 w-3.5 text-[#475569]" :class="{ 'animate-spin': loading }" />
        </button>
      </div>
    </div>

    <div class="border-b border-[#e2e8f0] bg-white px-2.5 py-1.5">
      <div class="flex h-7 items-center gap-0.5 overflow-x-auto rounded-[4px] border border-[#cbd5e1] bg-[#f8fafc] px-2 text-[12px] text-[#334155]">
        <Folder class="mr-1 h-3.5 w-3.5 shrink-0 fill-[#fde68a] text-[#f59e0b]" />
        <button
          v-if="currentRootId"
          type="button"
          class="shrink-0 cursor-pointer whitespace-nowrap rounded-[3px] px-1.5 py-0.5 font-medium text-[#1e293b] hover:bg-[#e2e8f0]/70"
          @click="loadDirectory(currentRootId, '')"
        >
          {{ roots.find((r) => r.id === currentRootId)?.name ?? currentRootId }}
        </button>
        <span v-else class="shrink-0 whitespace-nowrap text-[#94a3b8]">공유 폴더 없음</span>

        <template v-for="crumb in breadcrumbs" :key="crumb.relPath">
          <ChevronRight class="h-3.5 w-3.5 shrink-0 text-[#94a3b8]" />
          <button
            type="button"
            class="shrink-0 cursor-pointer whitespace-nowrap rounded-[3px] px-1.5 py-0.5 text-[#334155] hover:bg-[#e2e8f0]/70"
            @click="loadDirectory(currentRootId, crumb.relPath)"
          >
            {{ crumb.name }}
          </button>
        </template>
      </div>
    </div>

    <div class="flex min-h-0 flex-1 overflow-hidden">
      <aside class="flex w-52 shrink-0 flex-col border-r border-[#dce2ea] bg-[#f5f7fa] py-2">
        <div class="mb-1 px-3 text-[11px] font-semibold text-[#64748b]">공유 폴더</div>

        <nav class="min-h-0 flex-1 overflow-y-auto">
          <button
            v-for="root in roots"
            :key="root.id"
            type="button"
            class="flex w-full cursor-pointer items-center justify-between gap-2 px-3 py-1.5 text-left text-[12px] transition-colors"
            :class="
              dropTargetRootId === root.id
                ? 'border-l-[3px] border-[#0572ec] bg-[#dbeafe] font-semibold text-[#004eb3] ring-1 ring-inset ring-[#3b9bff]'
                : currentRootId === root.id
                  ? 'border-l-[3px] border-[#0572ec] bg-[#e6f0ff] font-semibold text-[#0058cc]'
                  : 'border-l-[3px] border-transparent text-[#334155] hover:bg-[#eaeff5]'
            "
            @dragover.stop="handleSidebarRootDragOver($event, root)"
            @dragleave="handleSidebarRootDragLeave(root)"
            @drop.stop="handleSidebarRootDrop($event, root)"
            @click="loadDirectory(root.id, '')"
          >
            <span class="flex min-w-0 items-center gap-2">
              <Folder class="h-4 w-4 shrink-0 fill-[#fde68a] text-[#f59e0b]" />
              <span class="truncate">{{ root.name }}</span>
            </span>
            <span
              v-if="root.readOnly"
              class="shrink-0 rounded-[3px] border border-amber-300 bg-amber-50 px-1 text-[10px] font-medium text-amber-700"
            >
              RO
            </span>
          </button>
        </nav>

        <div v-if="authStore.accessTier === 'private'" class="mt-2 border-t border-[#dce2ea] px-2.5 pt-2">
          <button
            type="button"
            class="dsm-btn w-full"
            @click="openMountManager"
          >
            <Settings2 class="h-3.5 w-3.5 text-[#475569]" />
            <span>+ 공유 폴더 마운트 설정</span>
          </button>
        </div>
      </aside>

      <div class="relative flex min-w-0 flex-1 flex-col bg-white">
        <div
          v-if="uploadProgress.active"
          class="flex items-center gap-3 border-b border-[#b8d4fe] bg-[#e6f0ff] px-3 py-1.5 text-[12px]"
        >
          <span class="truncate font-medium text-[#004eb3]">업로드 중: {{ uploadProgress.fileName }}</span>
          <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-[#cbd5e1]">
            <div class="h-full bg-[#0572ec] transition-all" :style="{ width: `${uploadProgress.percent}%` }" />
          </div>
          <span class="tabular-nums font-medium text-[#004eb3]">{{ uploadProgress.percent }}%</span>
        </div>

        <div
          v-if="errorMessage"
          class="border-b border-[#f5c2c7] bg-[#fff5f5] px-3 py-1.5 text-[12px] font-medium text-[#c81e3a]"
        >
          {{ errorMessage }}
        </div>

        <div class="min-h-0 flex-1 overflow-auto bg-white" @click.self="clearSelection">
          <table class="w-full table-fixed border-collapse bg-white text-left text-[12px]">
            <thead class="sticky top-0 z-10 h-8 border-b border-[#dce2ea] bg-[#f8fafc] text-[#475569]">
              <tr>
                <th class="w-9 border-r border-[#e2e8f0] px-2 text-center">
                  <input
                    type="checkbox"
                    class="h-3.5 w-3.5 cursor-pointer accent-[#0572ec]"
                    :checked="allVisibleSelected"
                    :disabled="visibleEntries.length === 0"
                    title="전체 선택"
                    @change="toggleSelectAll"
                  />
                </th>
                <th
                  class="cursor-pointer select-none border-r border-[#e2e8f0] px-3 font-medium hover:bg-[#eef2f6]"
                  @click="toggleSort('name')"
                >
                  <span class="inline-flex items-center gap-1">
                    <span>이름</span>
                    <ArrowUp v-if="sortField === 'name' && sortDir === 'asc'" class="h-3 w-3 text-[#0572ec]" />
                    <ArrowDown v-else-if="sortField === 'name' && sortDir === 'desc'" class="h-3 w-3 text-[#0572ec]" />
                  </span>
                </th>
                <th
                  class="w-24 cursor-pointer select-none border-r border-[#e2e8f0] px-3 font-medium hover:bg-[#eef2f6]"
                  @click="toggleSort('size')"
                >
                  <span class="inline-flex items-center gap-1">
                    <span>크기</span>
                    <ArrowUp v-if="sortField === 'size' && sortDir === 'asc'" class="h-3 w-3 text-[#0572ec]" />
                    <ArrowDown v-else-if="sortField === 'size' && sortDir === 'desc'" class="h-3 w-3 text-[#0572ec]" />
                  </span>
                </th>
                <th
                  class="hidden w-44 cursor-pointer select-none px-3 font-medium hover:bg-[#eef2f6] sm:table-cell"
                  @click="toggleSort('modTime')"
                >
                  <span class="inline-flex items-center gap-1">
                    <span>수정한 날짜</span>
                    <ArrowUp v-if="sortField === 'modTime' && sortDir === 'asc'" class="h-3 w-3 text-[#0572ec]" />
                    <ArrowDown v-else-if="sortField === 'modTime' && sortDir === 'desc'" class="h-3 w-3 text-[#0572ec]" />
                  </span>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!loading && visibleEntries.length === 0">
                <td colspan="4" class="px-4 py-14 text-center text-[#64748b]">
                  {{
                    searchQuery.trim()
                      ? `'${searchQuery.trim()}'에 일치하는 항목이 없습니다.`
                      : '이 폴더는 비어 있습니다. 파일을 끌어다 놓거나 상단의 업로드 버튼을 클릭하세요.'
                  }}
                </td>
              </tr>
              <tr
                v-for="entry in visibleEntries"
                :key="entry.relPath"
                draggable="true"
                class="h-[34px] cursor-pointer select-none border-b border-[#f1f5f9] transition-colors"
                :class="
                  dropTargetFolderRel === entry.relPath
                    ? 'bg-[#dbeafe] text-[#004eb3] ring-1 ring-inset ring-[#3b9bff]'
                    : selectedPathSet.has(entry.relPath)
                      ? 'bg-[#e6f0ff] text-[#004eb3]'
                      : 'text-[#1e293b] hover:bg-[#f5f8fc]'
                "
                @dragstart="handleEntryDragStart($event, entry)"
                @dragover="handleFolderRowDragOver($event, entry)"
                @dragleave="handleFolderRowDragLeave(entry)"
                @drop="handleFolderRowDrop($event, entry)"
                @click="handleRowClick($event, entry)"
                @dblclick="handleOpenEntry(entry)"
              >
                <td class="px-2 text-center" @click.stop>
                  <input
                    type="checkbox"
                    class="h-3.5 w-3.5 cursor-pointer accent-[#0572ec]"
                    :checked="selectedPathSet.has(entry.relPath)"
                    @change="toggleCheckbox(entry)"
                  />
                </td>
                <td class="px-3">
                  <div class="flex min-w-0 items-center gap-2">
                    <component
                      :is="iconForKind(entry.kind)"
                      class="h-4 w-4 shrink-0"
                      :class="iconColorForKind(entry.kind)"
                    />
                    <span class="truncate font-medium" :title="entry.name">{{ entry.name }}</span>
                  </div>
                </td>
                <td
                  class="whitespace-nowrap px-3 tabular-nums"
                  :class="selectedPathSet.has(entry.relPath) ? 'text-[#004eb3]' : 'text-[#64748b]'"
                >
                  {{ entry.isDir ? '-' : formatBytes(entry.size) }}
                </td>
                <td
                  class="hidden whitespace-nowrap px-3 tabular-nums sm:table-cell"
                  :class="selectedPathSet.has(entry.relPath) ? 'text-[#004eb3]' : 'text-[#64748b]'"
                >
                  {{ formatDateTime(entry.modTime) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="flex h-7 shrink-0 items-center justify-between gap-3 border-t border-[#dce2ea] bg-[#f8fafc] px-3 text-[11px] text-[#64748b]">
          <span class="shrink-0 whitespace-nowrap">
            총 {{ visibleEntries.length }}개 항목
            <template v-if="searchQuery.trim() && visibleEntries.length !== entries.length">
              (전체 {{ entries.length }}개 중)
            </template>
          </span>
          <span v-if="selectedEntries.length > 1" class="truncate font-medium text-[#0058cc]">
            {{ selectedEntries.length }}개 선택됨 (드래그 이동 · ZIP 다운로드 · 일괄 삭제 가능)
          </span>
          <span v-else-if="selectedEntry" class="truncate">선택됨: {{ selectedEntry.name }} (더블클릭하여 열기)</span>
          <span v-else>파일을 창으로 드래그하여 업로드</span>
        </div>

        <div
          v-if="dragKind === 'os-files' || (dragKind === 'dsm-entry' && dropTargetFolderRel === null && dropTargetRootId === null)"
          class="pointer-events-none absolute inset-0 flex items-center justify-center border-2 border-dashed border-[#0572ec] bg-[#e6f0ff]/75"
        >
          <div class="rounded-[6px] border border-[#b8d4fe] bg-white px-4 py-2.5 text-[12.5px] font-semibold text-[#0058cc] shadow-md">
            {{
              dragKind === 'dsm-entry'
                ? '여기에 놓아 현재 폴더로 이동'
                : '여기에 놓아 현재 폴더에 업로드'
            }}
          </div>
        </div>
      </div>
    </div>

    <div
      v-if="dialog.kind !== 'none'"
      class="absolute inset-0 z-30 flex items-center justify-center bg-black/35 p-4"
      @click.self="dialog = { kind: 'none' }"
    >
      <form
        class="w-full max-w-sm overflow-hidden rounded-[6px] border border-[#cbd5e1] bg-white text-[#1e293b] shadow-xl"
        @submit.prevent="submitDialog"
      >
        <div class="flex items-center justify-between border-b border-[#dce2ea] bg-[#f4f6f9] px-4 py-2.5 text-[13px] font-semibold">
          <span>
            <template v-if="dialog.kind === 'mkdir'">새 폴더 생성</template>
            <template v-else-if="dialog.kind === 'new-file'">새 텍스트 파일 생성</template>
            <template v-else-if="dialog.kind === 'rename'">이름 변경</template>
            <template v-else>삭제 확인</template>
          </span>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] text-[#64748b] hover:bg-black/6 hover:text-[#1e293b]"
            @click="dialog = { kind: 'none' }"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="p-4">
          <template v-if="dialog.kind === 'mkdir' || dialog.kind === 'new-file' || dialog.kind === 'rename'">
            <label class="mb-1.5 block text-[12px] font-medium text-[#475569]">이름</label>
            <input
              v-model="dialog.value"
              type="text"
              autofocus
              class="dsm-input w-full"
              :placeholder="dialog.kind === 'new-file' ? 'example.yaml' : '이름 입력'"
            />
          </template>
          <p v-else class="text-[12.5px] leading-relaxed text-[#334155]">
            <template v-if="dialog.entries.length === 1">
              선택한 <strong class="font-semibold text-[#1e293b]">{{ dialog.entries[0]?.name }}</strong> 항목을 영구 삭제하시겠습니까?
            </template>
            <template v-else>
              선택한 <strong class="font-semibold text-[#1e293b]">{{ dialog.entries.length }}개 항목</strong>을 영구 삭제하시겠습니까?
            </template>
          </p>
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-[#dce2ea] bg-[#f8fafc] px-4 py-2.5">
          <button
            type="button"
            class="dsm-btn"
            @click="dialog = { kind: 'none' }"
          >
            취소
          </button>
          <button
            type="submit"
            :class="dialog.kind === 'delete' ? 'dsm-btn dsm-btn-danger-solid' : 'dsm-btn dsm-btn-primary'"
          >
            {{ dialog.kind === 'delete' ? '삭제' : '확인' }}
          </button>
        </div>
      </form>
    </div>

    <ShareModal
      v-if="shareTarget"
      :target-root-id="shareTarget.rootId"
      :target-rel-path="shareTarget.relPath"
      :target-name="shareTarget.name"
      @close="shareTarget = null"
    />
  </div>
</template>
