import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../api/client'
import type {
  DiskUsageResponse,
  DuplicateGroup,
  DuplicatesResponse,
  MountRoot,
} from '../types/api'
import { emitDsmFilesChanged } from '../utils/fileDrag'
import { formatBytes } from '../utils/format'
import { useDesktopStore } from './desktop'
import { useTasksStore } from './tasks'

export type StorageManagerTab = 'overview' | 'volumes' | 'drives' | 'usage' | 'duplicates'

export const useStorageJobsStore = defineStore('storageJobs', () => {
  const tasksStore = useTasksStore()
  const desktopStore = useDesktopStore()

  // Requested tab handoff when clicking "결과 보기" from Background Tasks panel
  const requestedTab = ref<StorageManagerTab | null>(null)

  // Shared mount roots cache
  const roots = ref<readonly MountRoot[]>([])
  const rootsLoaded = ref(false)

  // Disk Usage Analyzer persistent state
  const usageRootId = ref('')
  const usageRelPath = ref('')
  const usageTopCount = ref<number>(20)
  const usageResult = ref<DiskUsageResponse | null>(null)
  const usageLoading = ref(false)
  const usageError = ref('')
  let usageAbort: AbortController | null = null
  let usageTaskId: string | null = null

  // Duplicate Finder persistent state
  const dupRootId = ref('')
  const dupSubPath = ref('')
  const dupMinSizeKB = ref<number>(1024)
  const dupResult = ref<DuplicatesResponse | null>(null)
  const dupScanning = ref(false)
  const dupDeleting = ref(false)
  const dupError = ref('')
  const dupStatus = ref('')
  const dupSelectedPaths = ref<readonly string[]>([])
  let dupAbort: AbortController | null = null
  let dupTaskId: string | null = null

  function openStorageTab(tab: StorageManagerTab): void {
    requestedTab.value = tab
    desktopStore.openWindow({
      title: '저장소 관리자',
      payload: { kind: 'storage-manager' },
    })
  }

  function consumeRequestedTab(): StorageManagerTab | null {
    const next = requestedTab.value
    requestedTab.value = null
    return next
  }

  async function ensureRoots(force = false): Promise<readonly MountRoot[]> {
    if (rootsLoaded.value && !force && roots.value.length > 0) {
      return roots.value
    }
    const list = await api.fetchRoots()
    roots.value = list
    rootsLoaded.value = true
    if (list[0]) {
      if (!usageRootId.value) usageRootId.value = list[0].id
      if (!dupRootId.value) dupRootId.value = list[0].id
    }
    return list
  }

  function rootDisplayName(rootId: string): string {
    return roots.value.find((r) => r.id === rootId)?.name ?? rootId
  }

  function cancelUsageScan(): void {
    if (usageAbort) {
      usageAbort.abort()
      usageAbort = null
    }
    if (usageTaskId) {
      tasksStore.failTask(usageTaskId, '사용자 취소')
      usageTaskId = null
    }
    usageLoading.value = false
  }

  async function runUsageScan(params: {
    readonly rootId: string
    readonly relPath: string
    readonly top?: number
  }): Promise<void> {
    if (!params.rootId) return
    if (usageAbort) {
      usageAbort.abort()
      usageAbort = null
    }
    if (usageTaskId) {
      tasksStore.failTask(usageTaskId, '새 분석으로 대체됨')
      usageTaskId = null
    }

    const controller = new AbortController()
    usageAbort = controller
    usageRootId.value = params.rootId
    usageRelPath.value = params.relPath
    if (params.top !== undefined) {
      usageTopCount.value = params.top
    }
    usageLoading.value = true
    usageError.value = ''

    const targetLabel = `/${rootDisplayName(params.rootId)}${params.relPath ? `/${params.relPath}` : ''}`
    const taskId = tasksStore.startTask({
      kind: 'scan',
      title: `용량 분석 (${targetLabel})`,
      detail: '하위 폴더 및 대용량 파일 집계 중...',
      progress: null,
      openLabel: '결과 보기',
      onOpen: () => openStorageTab('usage'),
      onCancel: () => {
        if (usageAbort === controller) {
          cancelUsageScan()
        }
      },
    })
    usageTaskId = taskId

    try {
      const res = await api.fetchDiskUsage({
        rootId: params.rootId,
        relPath: params.relPath,
        top: usageTopCount.value,
        signal: controller.signal,
      })
      if (controller.signal.aborted) return
      usageResult.value = res
      tasksStore.finishTask(
        taskId,
        `총 ${formatBytes(res.totalBytes)} · 파일 ${res.fileCount.toLocaleString()}개`,
      )
    } catch (err) {
      if (controller.signal.aborted) return
      const msg = err instanceof Error ? err.message : '폴더 용량 분석에 실패했습니다.'
      usageError.value = msg
      tasksStore.failTask(taskId, msg)
    } finally {
      if (usageAbort === controller) {
        usageAbort = null
        usageTaskId = null
        usageLoading.value = false
      }
    }
  }

  function cancelDuplicateScan(): void {
    if (dupAbort) {
      dupAbort.abort()
      dupAbort = null
    }
    if (dupTaskId) {
      tasksStore.failTask(dupTaskId, '사용자 취소')
      dupTaskId = null
    }
    dupScanning.value = false
  }

  async function runDuplicateScan(): Promise<void> {
    if (!dupRootId.value) return
    if (dupAbort) {
      dupAbort.abort()
      dupAbort = null
    }
    if (dupTaskId) {
      tasksStore.failTask(dupTaskId, '새 검사로 대체됨')
      dupTaskId = null
    }

    const controller = new AbortController()
    dupAbort = controller
    dupScanning.value = true
    dupError.value = ''
    dupStatus.value = ''
    dupSelectedPaths.value = []

    const cleanSub = dupSubPath.value.trim().replace(/^\/+|\/+$/g, '')
    const targetLabel = `/${rootDisplayName(dupRootId.value)}${cleanSub ? `/${cleanSub}` : ''}`
    const taskId = tasksStore.startTask({
      kind: 'scan',
      title: `중복 파일 검사 (${targetLabel})`,
      detail: `${formatBytes(dupMinSizeKB.value * 1024)} 이상 파일 SHA-256 검증 중...`,
      progress: null,
      openLabel: '결과 보기',
      onOpen: () => openStorageTab('duplicates'),
      onCancel: () => {
        if (dupAbort === controller) {
          cancelDuplicateScan()
        }
      },
    })
    dupTaskId = taskId

    try {
      const res = await api.fetchDuplicates({
        rootId: dupRootId.value,
        relPath: cleanSub,
        minSizeKB: dupMinSizeKB.value,
        maxGroups: 100,
        signal: controller.signal,
      })
      if (controller.signal.aborted) return
      dupResult.value = res
      const summary =
        res.totalGroups > 0
          ? `${res.totalGroups}그룹 · ${formatBytes(res.reclaimableBytes)} 확보 가능`
          : `중복 없음 (${res.scannedFiles.toLocaleString()}개 검사)`
      tasksStore.finishTask(taskId, summary)
    } catch (err) {
      if (controller.signal.aborted) return
      const msg = err instanceof Error ? err.message : '중복 파일 검사에 실패했습니다.'
      dupError.value = msg
      tasksStore.failTask(taskId, msg)
    } finally {
      if (dupAbort === controller) {
        dupAbort = null
        dupTaskId = null
        dupScanning.value = false
      }
    }
  }

  async function cleanupSelectedDuplicates(): Promise<void> {
    const data = dupResult.value
    if (!data || data.readOnly || dupSelectedPaths.value.length === 0 || dupDeleting.value) return

    dupDeleting.value = true
    dupError.value = ''
    dupStatus.value = ''
    const targets = dupSelectedPaths.value.slice()
    const total = targets.length
    const taskId = tasksStore.startTask({
      kind: 'delete',
      title: `중복 파일 정리 (${total}개)`,
      detail: `/${data.rootName} → 휴지통(#recycle)`,
      progress: 0,
      openLabel: '열기',
      onOpen: () => openStorageTab('duplicates'),
    })

    let succeeded = 0
    let failed = 0
    const removedSet = new Set<string>()

    try {
      for (let i = 0; i < targets.length; i += 1) {
        const relPath = targets[i]
        if (!relPath) continue
        try {
          await api.deleteEntry({
            rootId: data.rootId,
            relPath,
            permanent: false,
          })
          removedSet.add(relPath)
          succeeded += 1
        } catch {
          failed += 1
        }
        tasksStore.updateTask(taskId, {
          progress: Math.round(((i + 1) / total) * 100),
          detail: `${i + 1} / ${total}개 처리 중...`,
        })
      }

      if (succeeded > 0) {
        emitDsmFilesChanged([data.rootId])
        const nextGroups: DuplicateGroup[] = []
        let totalDupFiles = 0
        let totalReclaimable = 0
        for (const group of data.groups) {
          const remaining = group.files.filter((f) => !removedSet.has(f.relPath))
          if (remaining.length >= 2) {
            const wasted = group.size * (remaining.length - 1)
            totalDupFiles += remaining.length - 1
            totalReclaimable += wasted
            nextGroups.push({
              ...group,
              count: remaining.length,
              wastedBytes: wasted,
              files: remaining,
            })
          }
        }
        dupResult.value = {
          ...data,
          totalGroups: nextGroups.length,
          duplicateFiles: totalDupFiles,
          reclaimableBytes: totalReclaimable,
          groups: nextGroups,
        }
        dupSelectedPaths.value = dupSelectedPaths.value.filter((p) => !removedSet.has(p))
        dupStatus.value =
          failed > 0
            ? `${succeeded}개 파일을 휴지통으로 이동했습니다. (${failed}개 실패)`
            : `${succeeded}개 중복 파일을 휴지통(#recycle)으로 이동했습니다.`
        tasksStore.finishTask(
          taskId,
          failed > 0 ? `${succeeded}개 완료 (${failed}개 실패)` : `${succeeded}개 휴지통 이동 완료`,
        )
      } else {
        const msg = '선택한 파일을 휴지통으로 이동하지 못했습니다.'
        dupError.value = msg
        tasksStore.failTask(taskId, msg)
      }
    } finally {
      dupDeleting.value = false
    }
  }

  return {
    requestedTab,
    roots,
    usageRootId,
    usageRelPath,
    usageTopCount,
    usageResult,
    usageLoading,
    usageError,
    dupRootId,
    dupSubPath,
    dupMinSizeKB,
    dupResult,
    dupScanning,
    dupDeleting,
    dupError,
    dupStatus,
    dupSelectedPaths,
    openStorageTab,
    consumeRequestedTab,
    ensureRoots,
    runUsageScan,
    cancelUsageScan,
    runDuplicateScan,
    cancelDuplicateScan,
    cleanupSelectedDuplicates,
  }
})
