<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Archive, Play, Plus, RefreshCw, RotateCcw, Trash2 } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useConfirmStore } from '../../stores/confirm'
import { useTasksStore } from '../../stores/tasks'
import type { MountRoot } from '../../types/api'
import type { BackupJobItem, BackupMode, BackupSnapshotItem } from '../../types/features'
import { formatBytes, formatDateTime } from '../../utils/format'

const confirmStore = useConfirmStore()
const tasksStore = useTasksStore()

const jobs = ref<readonly BackupJobItem[]>([])
const roots = ref<readonly MountRoot[]>([])
const snapshotsByJob = ref<Record<number, readonly BackupSnapshotItem[]>>({})
const expandedJobId = ref<number | null>(null)
const loading = ref(false)
const runningId = ref<number | null>(null)
const restoringKey = ref<string | null>(null)
const formOpen = ref(false)
const creating = ref(false)
const errorMessage = ref('')
const statusMessage = ref('')

const jobName = ref('')
const srcRootId = ref('')
const srcRelPath = ref('')
const dstRootId = ref('')
const dstRelPath = ref('')
const mode = ref<BackupMode>('archive')
const keepCount = ref(5)

async function loadAll(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    const [bList, rList] = await Promise.all([api.listBackupJobs(), api.fetchRoots()])
    jobs.value = bList
    roots.value = rList
    if (!srcRootId.value && rList[0]) srcRootId.value = rList[0].id
    const writable = rList.filter((r) => !r.readOnly)
    if (!dstRootId.value && writable[0]) dstRootId.value = writable[0].id
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '백업 목록을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleCreate(): Promise<void> {
  if (!jobName.value.trim() || !srcRootId.value || !dstRootId.value || creating.value) return
  creating.value = true
  errorMessage.value = ''
  statusMessage.value = ''
  try {
    await api.createBackupJob({
      name: jobName.value.trim(),
      srcRootId: srcRootId.value,
      srcRelPath: srcRelPath.value.trim(),
      dstRootId: dstRootId.value,
      dstRelPath: dstRelPath.value.trim(),
      mode: mode.value,
      keepCount: keepCount.value,
    })
    jobName.value = ''
    srcRelPath.value = ''
    dstRelPath.value = ''
    formOpen.value = false
    statusMessage.value = '백업 작업이 생성되었습니다.'
    await loadAll()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '백업 작업 생성에 실패했습니다.'
  } finally {
    creating.value = false
  }
}

async function handleRun(job: BackupJobItem): Promise<void> {
  if (runningId.value !== null) return
  runningId.value = job.id
  errorMessage.value = ''
  statusMessage.value = ''
  const taskId = tasksStore.startTask({
    kind: 'backup',
    title: `백업 실행 (${job.name})`,
    detail: `${job.srcRootId}/${job.srcRelPath || ''} → ${job.dstRootId}/${job.dstRelPath || ''}`,
    progress: null,
  })
  try {
    const summary = await api.runBackupJob(job.id)
    statusMessage.value = summary
    tasksStore.finishTask(taskId, summary || '백업 완료')
    await loadAll()
    if (expandedJobId.value === job.id) {
      await loadSnapshots(job.id)
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : '백업 실행에 실패했습니다.'
    errorMessage.value = msg
    tasksStore.failTask(taskId, msg)
  } finally {
    runningId.value = null
  }
}

async function loadSnapshots(jobId: number): Promise<void> {
  try {
    const snaps = await api.listBackupSnapshots(jobId)
    snapshotsByJob.value = { ...snapshotsByJob.value, [jobId]: snaps }
  } catch {
    snapshotsByJob.value = { ...snapshotsByJob.value, [jobId]: [] }
  }
}

async function toggleSnapshots(jobId: number): Promise<void> {
  if (expandedJobId.value === jobId) {
    expandedJobId.value = null
    return
  }
  expandedJobId.value = jobId
  await loadSnapshots(jobId)
}

async function handleRestore(job: BackupJobItem, snap: BackupSnapshotItem): Promise<void> {
  const ok = await confirmStore.ask({
    title: '백업 스냅샷 복원',
    message: `'${snap.name}' 스냅샷의 파일을 '${job.srcRootId}/${job.srcRelPath || ''}' 경로로 복원하시겠습니까? 같은 이름의 기존 파일은 덮어씁니다.`,
    confirmText: '복원 실행',
    danger: true,
  })
  if (!ok) return
  restoringKey.value = `${job.id}:${snap.name}`
  errorMessage.value = ''
  statusMessage.value = ''
  const taskId = tasksStore.startTask({
    kind: 'backup',
    title: `스냅샷 복원 (${job.name})`,
    detail: snap.name,
    progress: null,
  })
  try {
    const count = await api.restoreBackupSnapshot(job.id, snap.name)
    const doneMsg = `'${snap.name}'에서 ${count}개 파일을 복원했습니다.`
    statusMessage.value = doneMsg
    tasksStore.finishTask(taskId, doneMsg)
  } catch (err) {
    const msg = err instanceof Error ? err.message : '복원에 실패했습니다.'
    errorMessage.value = msg
    tasksStore.failTask(taskId, msg)
  } finally {
    restoringKey.value = null
  }
}

async function handleDelete(id: number): Promise<void> {
  errorMessage.value = ''
  try {
    await api.deleteBackupJob(id)
    jobs.value = jobs.value.filter((j) => j.id !== id)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '백업 작업 삭제에 실패했습니다.'
  }
}

onMounted(() => {
  void loadAll()
})
</script>

<template>
  <div class="space-y-4">
    <section class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-dashed border-[#dce2ea] pb-2.5">
        <div class="flex items-center gap-2">
          <Archive class="h-4 w-4 text-[#0086e5]" />
          <h3 class="text-[13.5px] font-semibold text-[#0086e5]">폴더 백업 및 복원 (Hyper Backup)</h3>
        </div>
        <div class="flex items-center gap-1.5">
          <button type="button" class="dsm-btn" :disabled="loading" @click="loadAll">
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            <span>새로고침</span>
          </button>
          <button type="button" class="dsm-btn dsm-btn-primary" @click="formOpen = !formOpen">
            <Plus class="h-3.5 w-3.5" />
            <span>백업 작업 추가</span>
          </button>
        </div>
      </div>

      <p v-if="errorMessage" class="mt-3 rounded bg-[#fff1f2] px-3 py-2 text-[12px] text-[#be123c]">{{ errorMessage }}</p>
      <p v-if="statusMessage" class="mt-3 rounded bg-[#f0fdf4] px-3 py-2 text-[12px] text-[#15803d]">{{ statusMessage }}</p>

      <form v-if="formOpen" class="mt-3 space-y-3 rounded-[5px] border border-[#b6dcfb] bg-[#f0f7ff] p-3.5" @submit.prevent="handleCreate">
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">백업 작업 이름</label>
            <input v-model="jobName" type="text" placeholder="예: 중요 문서 일일 백업" class="dsm-input w-full bg-white" />
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">백업 방식</label>
            <select v-model="mode" class="dsm-input w-full bg-white">
              <option value="archive">날짜별 스냅샷 압축 (.tar.gz · 복원 지원)</option>
              <option value="mirror">폴더 증분 미러링 (변경된 파일만 복사)</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">원본 공유 폴더</label>
            <select v-model="srcRootId" class="dsm-input w-full bg-white">
              <option v-for="r in roots" :key="r.id" :value="r.id">{{ r.name }} ({{ r.id }})</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">원본 하위 경로 (선택)</label>
            <input v-model="srcRelPath" type="text" placeholder="비워두면 루트 전체" class="dsm-input w-full bg-white" />
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">대상 공유 폴더 (쓰기 가능)</label>
            <select v-model="dstRootId" class="dsm-input w-full bg-white">
              <option v-for="r in roots.filter((x) => !x.readOnly)" :key="r.id" :value="r.id">{{ r.name }} ({{ r.id }})</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">대상 하위 경로 (자동 생성)</label>
            <input v-model="dstRelPath" type="text" placeholder="예: backups/docs" class="dsm-input w-full bg-white" />
          </div>
        </div>
        <div v-if="mode === 'archive'" class="max-w-xs">
          <label class="mb-1 block text-[11px] font-medium text-[#475569]">최대 보관 스냅샷 개수</label>
          <input v-model.number="keepCount" type="number" min="1" max="50" class="dsm-input w-full bg-white" />
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" class="dsm-btn" @click="formOpen = false">취소</button>
          <button type="submit" class="dsm-btn dsm-btn-primary" :disabled="creating || !jobName.trim()">
            {{ creating ? '저장 중...' : '저장' }}
          </button>
        </div>
      </form>

      <div v-if="jobs.length === 0" class="py-10 text-center text-[12px] text-[#7f8c9a]">
        등록된 백업 작업이 없습니다. 백업 작업을 만든 뒤 작업 스케줄러와 연결하면 정기 자동 백업이 됩니다.
      </div>

      <div v-else class="mt-3 space-y-2.5">
        <div v-for="job in jobs" :key="job.id" class="rounded-[5px] border border-[#e5e9ef] bg-[#fafbfc] p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="font-semibold text-[#1e293b]">{{ job.name }}</span>
                <span class="rounded bg-[#e7f3ff] px-1.5 py-0.5 text-[10.5px] font-medium text-[#005fa8]">
                  {{ job.mode === 'archive' ? `스냅샷 (최대 ${job.keepCount}개)` : '증분 미러' }}
                </span>
                <span
                  v-if="job.lastStatus"
                  class="rounded px-1.5 py-0.5 text-[10.5px] font-medium"
                  :class="job.lastStatus === 'ok' ? 'bg-emerald-100 text-emerald-700' : 'bg-rose-100 text-rose-700'"
                >
                  {{ job.lastStatus === 'ok' ? '정상' : '오류' }}
                </span>
              </div>
              <div class="mt-1 font-mono text-[11px] text-[#64748b]">
                {{ job.srcRootId }}/{{ job.srcRelPath || '' }} → {{ job.dstRootId }}/{{ job.dstRelPath || '' }}
                · 최근: {{ job.lastRunAt ? formatDateTime(job.lastRunAt) : '미실행' }}
              </div>
              <div v-if="job.lastError" class="mt-1 text-[11px] text-[#be123c]">{{ job.lastError }}</div>
            </div>

            <div class="flex shrink-0 items-center gap-1.5">
              <button
                type="button"
                class="dsm-btn !h-7 !px-2.5"
                :disabled="runningId === job.id"
                @click="handleRun(job)"
              >
                <Play class="h-3 w-3 text-[#0086e5]" />
                <span>{{ runningId === job.id ? '백업 중...' : '지금 백업' }}</span>
              </button>
              <button
                v-if="job.mode === 'archive'"
                type="button"
                class="dsm-btn !h-7 !px-2.5"
                @click="toggleSnapshots(job.id)"
              >
                <RotateCcw class="h-3 w-3 text-[#475569]" />
                <span>스냅샷 · 복원</span>
              </button>
              <button type="button" class="dsm-btn dsm-btn-danger !h-7 !px-2" @click="handleDelete(job.id)">
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>

          <div v-if="expandedJobId === job.id" class="mt-2.5 rounded border border-[#dce2ea] bg-white p-2.5">
            <div v-if="(snapshotsByJob[job.id]?.length ?? 0) === 0" class="py-3 text-center text-[11.5px] text-[#7f8c9a]">
              저장된 스냅샷이 없습니다. '지금 백업'을 눌러 첫 스냅샷을 생성하세요.
            </div>
            <ul v-else class="divide-y divide-[#f1f5f9]">
              <li
                v-for="snap in snapshotsByJob[job.id]"
                :key="snap.name"
                class="flex flex-wrap items-center justify-between gap-2 py-1.5 text-[11.5px]"
              >
                <div class="min-w-0">
                  <div class="truncate font-mono font-medium text-[#1e293b]">{{ snap.name }}</div>
                  <div class="text-[10.5px] text-[#64748b]">
                    {{ formatBytes(snap.size) }} · {{ formatDateTime(snap.createdAt) }}
                  </div>
                </div>
                <button
                  type="button"
                  class="dsm-btn !h-7 !px-2.5"
                  :disabled="restoringKey === `${job.id}:${snap.name}`"
                  @click="handleRestore(job, snap)"
                >
                  <RotateCcw class="h-3 w-3 text-[#0086e5]" />
                  <span>{{ restoringKey === `${job.id}:${snap.name}` ? '복원 중...' : '이 시점으로 복원' }}</span>
                </button>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
