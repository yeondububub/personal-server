import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '../api/client'
import { emitDsmFilesChanged } from '../utils/fileDrag'

export type UploadTaskStatus = 'queued' | 'uploading' | 'done' | 'error' | 'canceled'

export interface UploadTaskItem {
  id: string
  fileName: string
  rootId: string
  dirPath: string
  totalBytes: number
  uploadedBytes: number
  percent: number
  speedBytesPerSec: number
  etaSeconds: number | null
  status: UploadTaskStatus
  error: string
  createdAt: number
  completedAt: number | null
}

export type BackgroundTaskKind = 'move' | 'delete' | 'zip' | 'docker' | 'wargame' | 'other'
export type BackgroundTaskStatus = 'running' | 'done' | 'error'

export interface BackgroundTaskItem {
  id: string
  kind: BackgroundTaskKind
  title: string
  detail: string
  progress: number | null
  status: BackgroundTaskStatus
  error: string
  createdAt: number
  completedAt: number | null
}

interface PendingUploadEntry {
  readonly id: string
  readonly file: File
  readonly rootId: string
  readonly dirPath: string
}

export const useTasksStore = defineStore('tasks', () => {
  const uploads = ref<UploadTaskItem[]>([])
  const tasks = ref<BackgroundTaskItem[]>([])

  const pendingQueue: PendingUploadEntry[] = []
  const controllers = new Map<string, AbortController>()
  let workerRunning = false
  let seq = 1

  const activeUploadCount = computed(
    () => uploads.value.filter((u) => u.status === 'queued' || u.status === 'uploading').length,
  )

  const currentUpload = computed<UploadTaskItem | null>(
    () => uploads.value.find((u) => u.status === 'uploading') ?? null,
  )

  const activeTaskCount = computed(
    () => tasks.value.filter((t) => t.status === 'running').length,
  )

  function enqueueUploads(params: {
    readonly rootId: string
    readonly dirPath: string
    readonly files: readonly File[]
  }): void {
    const now = Date.now()
    for (const file of params.files) {
      const id = `up-${seq++}`
      uploads.value.unshift({
        id,
        fileName: file.name,
        rootId: params.rootId,
        dirPath: params.dirPath,
        totalBytes: file.size,
        uploadedBytes: 0,
        percent: 0,
        speedBytesPerSec: 0,
        etaSeconds: null,
        status: 'queued',
        error: '',
        createdAt: now,
        completedAt: null,
      })
      pendingQueue.push({
        id,
        file,
        rootId: params.rootId,
        dirPath: params.dirPath,
      })
    }
    if (uploads.value.length > 50) {
      uploads.value = uploads.value.slice(0, 50)
    }
    void runUploadWorker()
  }

  async function runUploadWorker(): Promise<void> {
    if (workerRunning) return
    workerRunning = true
    try {
      while (pendingQueue.length > 0) {
        const next = pendingQueue.shift()
        if (!next) continue

        const item = uploads.value.find((u) => u.id === next.id)
        if (!item || item.status === 'canceled') continue

        const ctrl = new AbortController()
        controllers.set(next.id, ctrl)
        item.status = 'uploading'
        const startedAt = Date.now()

        try {
          await api.uploadFileChunked({
            rootId: next.rootId,
            dirPath: next.dirPath,
            file: next.file,
            signal: ctrl.signal,
            onProgress: (uploaded, total) => {
              item.uploadedBytes = uploaded
              item.totalBytes = total
              item.percent = total > 0 ? Math.min(100, Math.round((uploaded / total) * 100)) : 100
              const elapsedSec = Math.max(0.1, (Date.now() - startedAt) / 1000)
              const bps = uploaded / elapsedSec
              item.speedBytesPerSec = bps
              if (bps > 0 && total > uploaded) {
                item.etaSeconds = Math.ceil((total - uploaded) / bps)
              } else {
                item.etaSeconds = 0
              }
            },
          })
          item.status = 'done'
          item.percent = 100
          item.uploadedBytes = item.totalBytes
          item.etaSeconds = 0
          item.completedAt = Date.now()
          emitDsmFilesChanged([next.rootId])
        } catch (err) {
          if (ctrl.signal.aborted || (err instanceof DOMException && err.name === 'AbortError')) {
            item.status = 'canceled'
            item.error = '사용자 취소'
          } else {
            item.status = 'error'
            item.error = err instanceof Error ? err.message : '업로드 실패'
          }
          item.speedBytesPerSec = 0
          item.etaSeconds = null
          item.completedAt = Date.now()
        } finally {
          controllers.delete(next.id)
        }
      }
    } finally {
      workerRunning = false
    }
  }

  function cancelUpload(id: string): void {
    const item = uploads.value.find((u) => u.id === id)
    if (!item) return
    if (item.status === 'queued') {
      item.status = 'canceled'
      item.error = '사용자 취소'
      item.completedAt = Date.now()
      return
    }
    const ctrl = controllers.get(id)
    if (ctrl) {
      ctrl.abort()
    }
  }

  function clearFinishedUploads(): void {
    uploads.value = uploads.value.filter((u) => u.status === 'queued' || u.status === 'uploading')
  }

  function startTask(params: {
    readonly kind: BackgroundTaskKind
    readonly title: string
    readonly detail?: string
    readonly progress?: number | null
  }): string {
    const id = `task-${seq++}`
    tasks.value.unshift({
      id,
      kind: params.kind,
      title: params.title,
      detail: params.detail ?? '',
      progress: params.progress ?? null,
      status: 'running',
      error: '',
      createdAt: Date.now(),
      completedAt: null,
    })
    if (tasks.value.length > 40) {
      tasks.value = tasks.value.slice(0, 40)
    }
    return id
  }

  function updateTask(id: string, patch: { readonly detail?: string; readonly progress?: number | null }): void {
    const t = tasks.value.find((item) => item.id === id)
    if (!t || t.status !== 'running') return
    if (patch.detail !== undefined) t.detail = patch.detail
    if (patch.progress !== undefined) t.progress = patch.progress
  }

  function finishTask(id: string, detail?: string): void {
    const t = tasks.value.find((item) => item.id === id)
    if (!t) return
    t.status = 'done'
    t.progress = 100
    if (detail !== undefined) t.detail = detail
    t.completedAt = Date.now()
  }

  function failTask(id: string, error: string): void {
    const t = tasks.value.find((item) => item.id === id)
    if (!t) return
    t.status = 'error'
    t.error = error
    t.completedAt = Date.now()
  }

  function clearFinishedTasks(): void {
    tasks.value = tasks.value.filter((t) => t.status === 'running')
  }

  function resetAll(): void {
    for (const ctrl of controllers.values()) {
      ctrl.abort()
    }
    controllers.clear()
    pendingQueue.length = 0
    uploads.value = []
    tasks.value = []
  }

  return {
    uploads,
    tasks,
    activeUploadCount,
    currentUpload,
    activeTaskCount,
    enqueueUploads,
    cancelUpload,
    clearFinishedUploads,
    startTask,
    updateTask,
    finishTask,
    failTask,
    clearFinishedTasks,
    resetAll,
  }
})
