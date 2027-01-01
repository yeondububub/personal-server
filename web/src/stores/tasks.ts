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

export type BackgroundTaskKind =
  | 'move'
  | 'delete'
  | 'zip'
  | 'docker'
  | 'wargame'
  | 'convert'
  | 'scan'
  | 'backup'
  | 'other'
export type BackgroundTaskStatus = 'running' | 'done' | 'error'

export interface BackgroundTaskItem {
  id: string
  kind: BackgroundTaskKind
  title: string
  detail: string
  progress: number | null
  status: BackgroundTaskStatus
  error: string
  cancelable: boolean
  openLabel: string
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
  const taskCancelHandlers = new Map<string, () => void | Promise<void>>()
  const taskOpenHandlers = new Map<string, () => void>()
  let workerRunning = false
  let convertPollTimer: ReturnType<typeof setInterval> | null = null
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

  function pruneFinishedUploads(maxCompleted = 80): void {
    let completedSeen = 0
    uploads.value = uploads.value.filter((u) => {
      if (u.status === 'queued' || u.status === 'uploading') {
        return true
      }
      completedSeen += 1
      return completedSeen <= maxCompleted
    })
  }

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
    pruneFinishedUploads()
    void runUploadWorker()
  }

  function enqueueFolderUploads(params: {
    readonly rootId: string
    readonly baseDirPath: string
    readonly items: readonly { readonly file: File; readonly relativeDir: string }[]
  }): void {
    const now = Date.now()
    const cleanBase = params.baseDirPath.replace(/^\/+|\/+$/g, '')
    for (const entry of params.items) {
      const cleanRelDir = entry.relativeDir.replace(/^\/+|\/+$/g, '')
      const targetDir = cleanBase && cleanRelDir ? `${cleanBase}/${cleanRelDir}` : cleanBase || cleanRelDir
      const displayName = cleanRelDir ? `${cleanRelDir}/${entry.file.name}` : entry.file.name
      const id = `up-${seq++}`
      uploads.value.unshift({
        id,
        fileName: displayName,
        rootId: params.rootId,
        dirPath: targetDir,
        totalBytes: entry.file.size,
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
        file: entry.file,
        rootId: params.rootId,
        dirPath: targetDir,
      })
    }
    pruneFinishedUploads()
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
          pruneFinishedUploads()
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
    readonly onCancel?: () => void | Promise<void>
    readonly onOpen?: () => void
    readonly openLabel?: string
  }): string {
    const id = `task-${seq++}`
    if (params.onCancel) {
      taskCancelHandlers.set(id, params.onCancel)
    }
    if (params.onOpen) {
      taskOpenHandlers.set(id, params.onOpen)
    }
    tasks.value.unshift({
      id,
      kind: params.kind,
      title: params.title,
      detail: params.detail ?? '',
      progress: params.progress ?? null,
      status: 'running',
      error: '',
      cancelable: !!params.onCancel,
      openLabel: params.onOpen ? (params.openLabel ?? '열기') : '',
      createdAt: Date.now(),
      completedAt: null,
    })
    if (tasks.value.length > 40) {
      const removed = tasks.value.slice(40)
      for (const r of removed) {
        taskCancelHandlers.delete(r.id)
        taskOpenHandlers.delete(r.id)
      }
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
    taskCancelHandlers.delete(id)
    if (!t) return
    t.status = 'done'
    t.cancelable = false
    t.progress = 100
    if (detail !== undefined) t.detail = detail
    t.completedAt = Date.now()
  }

  function failTask(id: string, error: string): void {
    const t = tasks.value.find((item) => item.id === id)
    taskCancelHandlers.delete(id)
    if (!t) return
    t.status = 'error'
    t.cancelable = false
    t.error = error
    t.completedAt = Date.now()
  }

  async function cancelTask(id: string): Promise<void> {
    if (id.startsWith('convert:')) {
      await cancelConvertTask(id)
      return
    }
    const handler = taskCancelHandlers.get(id)
    if (!handler) return
    taskCancelHandlers.delete(id)
    await handler()
  }

  function openTaskResult(id: string): void {
    const handler = taskOpenHandlers.get(id)
    if (handler) {
      handler()
    }
  }

  function clearFinishedTasks(): void {
    for (const t of tasks.value) {
      if (t.status !== 'running') {
        taskCancelHandlers.delete(t.id)
        taskOpenHandlers.delete(t.id)
      }
    }
    tasks.value = tasks.value.filter((t) => t.status === 'running')
  }

  async function syncConvertJobs(): Promise<void> {
    try {
      const jobs = await api.listVideoConverts()
      let hasRunning = false
      const changedRoots = new Set<string>()

      for (const job of jobs) {
        const taskId = `convert:${job.id}`
        let existing = tasks.value.find((t) => t.id === taskId)
        const accelLabel =
          job.hwAccel === 'vaapi' ? 'VAAPI' : job.hwAccel === 'copy' ? '비디오 복사' : 'SW H.264'
        const detail =
          job.status === 'queued'
            ? '대기 중...'
            : job.status === 'running'
              ? `${accelLabel} · ${job.dstFileName}`
              : job.status === 'done'
                ? `완료 → ${job.dstFileName}`
                : job.error || '변환 실패'

        if (!existing) {
          if (job.status !== 'queued' && job.status !== 'running') continue
          existing = {
            id: taskId,
            kind: 'convert',
            title: `MP4 변환 (${job.fileName})`,
            detail,
            progress: job.progress,
            status: 'running',
            error: '',
            cancelable: true,
            openLabel: '',
            createdAt: job.createdAt * 1000,
            completedAt: null,
          }
          tasks.value.unshift(existing)
        } else {
          existing.detail = detail
          existing.progress = job.status === 'done' ? 100 : job.progress
          if (job.status === 'done' && existing.status === 'running') {
            existing.status = 'done'
            existing.cancelable = false
            existing.completedAt = Date.now()
            changedRoots.add(job.rootId)
          } else if ((job.status === 'error' || job.status === 'cancelled') && existing.status === 'running') {
            existing.status = 'error'
            existing.cancelable = false
            existing.error = job.error || '변환 취소됨'
            existing.completedAt = Date.now()
          }
        }

        if (job.status === 'queued' || job.status === 'running') {
          hasRunning = true
        }
      }

      if (changedRoots.size > 0) {
        emitDsmFilesChanged(Array.from(changedRoots))
      }
      if (!hasRunning && convertPollTimer) {
        clearInterval(convertPollTimer)
        convertPollTimer = null
      }
    } catch {
      return
    }
  }

  function ensureConvertPolling(): void {
    if (convertPollTimer) return
    convertPollTimer = setInterval(() => {
      void syncConvertJobs()
    }, 1500)
  }

  async function startVideoConvert(params: {
    readonly rootId: string
    readonly relPath: string
    readonly replaceOriginal?: boolean
  }): Promise<void> {
    const job = await api.startVideoConvert(params)
    const taskId = `convert:${job.id}`
    tasks.value.unshift({
      id: taskId,
      kind: 'convert',
      title: `MP4 변환 (${job.fileName})`,
      detail: `준비 중 → ${job.dstFileName}`,
      progress: 0,
      status: 'running',
      error: '',
      cancelable: true,
      openLabel: '',
      createdAt: Date.now(),
      completedAt: null,
    })
    ensureConvertPolling()
  }

  async function cancelConvertTask(taskId: string): Promise<void> {
    if (!taskId.startsWith('convert:')) return
    const jobId = taskId.slice('convert:'.length)
    await api.cancelVideoConvert(jobId)
    await syncConvertJobs()
  }

  function resetAll(): void {
    for (const ctrl of controllers.values()) {
      ctrl.abort()
    }
    controllers.clear()
    taskCancelHandlers.clear()
    taskOpenHandlers.clear()
    pendingQueue.length = 0
    if (convertPollTimer) {
      clearInterval(convertPollTimer)
      convertPollTimer = null
    }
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
    enqueueFolderUploads,
    cancelUpload,
    clearFinishedUploads,
    startTask,
    updateTask,
    finishTask,
    failTask,
    cancelTask,
    openTaskResult,
    clearFinishedTasks,
    startVideoConvert,
    cancelConvertTask,
    syncConvertJobs,
    resetAll,
  }
})
