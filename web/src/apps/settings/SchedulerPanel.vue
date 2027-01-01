<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { CalendarClock, Play, Plus, RefreshCw, Trash2 } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useTasksStore } from '../../stores/tasks'
import type { MountRoot } from '../../types/api'
import type { BackupJobItem, ScheduledTaskItem, ScheduledTaskKind } from '../../types/features'
import { formatDateTime } from '../../utils/format'

const authStore = useAuthStore()
const tasksStore = useTasksStore()

const tasks = ref<readonly ScheduledTaskItem[]>([])
const backups = ref<readonly BackupJobItem[]>([])
const roots = ref<readonly MountRoot[]>([])
const loading = ref(false)
const runningId = ref<number | null>(null)
const formOpen = ref(false)
const creating = ref(false)
const errorMessage = ref('')
const statusMessage = ref('')

const taskName = ref('')
const taskKind = ref<ScheduledTaskKind>('recycle_cleanup')
const taskSchedule = ref('daily_03')
const customCron = ref('0 3 * * *')
const recycleRootId = ref('')
const recycleMaxDays = ref(30)
const selectedBackupId = ref<number>(0)
const shellCommand = ref('')

const SCHEDULE_PRESETS = [
  { value: 'hourly', label: '매시간 정각 (0 * * * *)' },
  { value: 'every_6h', label: '6시간마다 (0 */6 * * *)' },
  { value: 'daily_03', label: '매일 새벽 3시 (0 3 * * *)' },
  { value: 'weekly_sun_03', label: '매주 일요일 새벽 3시 (0 3 * * 0)' },
  { value: 'custom', label: '직접 크론 표현식 입력' },
] as const

async function loadAll(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    const [tList, bList, rList] = await Promise.all([
      api.listScheduledTasks(),
      api.listBackupJobs(),
      api.fetchRoots(),
    ])
    tasks.value = tList
    backups.value = bList
    roots.value = rList
    if (selectedBackupId.value === 0 && bList[0]) {
      selectedBackupId.value = bList[0].id
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '작업 목록을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleCreate(): Promise<void> {
  if (!taskName.value.trim() || creating.value) return
  creating.value = true
  errorMessage.value = ''
  statusMessage.value = ''
  try {
    let config: Record<string, unknown> = {}
    if (taskKind.value === 'recycle_cleanup') {
      config = { rootId: recycleRootId.value, maxDays: recycleMaxDays.value }
    } else if (taskKind.value === 'backup') {
      config = { backupId: selectedBackupId.value }
    } else {
      config = { command: shellCommand.value }
    }
    const schedule = taskSchedule.value === 'custom' ? customCron.value.trim() : taskSchedule.value
    await api.createScheduledTask({
      name: taskName.value.trim(),
      kind: taskKind.value,
      schedule,
      config,
      enabled: true,
    })
    taskName.value = ''
    shellCommand.value = ''
    formOpen.value = false
    statusMessage.value = '예약 작업이 등록되었습니다.'
    await loadAll()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '작업 등록에 실패했습니다.'
  } finally {
    creating.value = false
  }
}

async function handleToggle(task: ScheduledTaskItem): Promise<void> {
  errorMessage.value = ''
  try {
    await api.updateScheduledTask(task.id, { enabled: !task.enabled })
    await loadAll()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '상태 변경에 실패했습니다.'
  }
}

async function handleRunNow(task: ScheduledTaskItem): Promise<void> {
  if (runningId.value !== null) return
  runningId.value = task.id
  errorMessage.value = ''
  statusMessage.value = ''
  const taskId = tasksStore.startTask({
    kind: task.kind === 'backup' ? 'backup' : 'other',
    title: `스케줄 실행 (${task.name})`,
    detail: '실행 중...',
    progress: null,
  })
  try {
    const res = await api.runScheduledTask(task.id)
    if (res.ok) {
      statusMessage.value = `'${task.name}' 실행 완료: ${res.output || '성공'}`
      tasksStore.finishTask(taskId, res.output || '성공')
    } else {
      const errMsg = res.error || res.output || '실행 실패'
      errorMessage.value = `'${task.name}' 실행 실패: ${errMsg}`
      tasksStore.failTask(taskId, errMsg)
    }
    await loadAll()
  } catch (err) {
    const msg = err instanceof Error ? err.message : '작업 실행에 실패했습니다.'
    errorMessage.value = msg
    tasksStore.failTask(taskId, msg)
  } finally {
    runningId.value = null
  }
}

async function handleDelete(id: number): Promise<void> {
  errorMessage.value = ''
  try {
    await api.deleteScheduledTask(id)
    tasks.value = tasks.value.filter((t) => t.id !== id)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '삭제에 실패했습니다.'
  }
}

function kindLabel(kind: ScheduledTaskKind): string {
  switch (kind) {
    case 'recycle_cleanup':
      return '휴지통 정리'
    case 'backup':
      return '정기 백업'
    case 'shell':
      return '셸 스크립트'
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
          <CalendarClock class="h-4 w-4 text-[#0086e5]" />
          <h3 class="text-[13.5px] font-semibold text-[#0086e5]">작업 스케줄러</h3>
        </div>
        <div class="flex items-center gap-1.5">
          <button type="button" class="dsm-btn" :disabled="loading" @click="loadAll">
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            <span>새로고침</span>
          </button>
          <button type="button" class="dsm-btn dsm-btn-primary" @click="formOpen = !formOpen">
            <Plus class="h-3.5 w-3.5" />
            <span>작업 추가</span>
          </button>
        </div>
      </div>

      <p v-if="errorMessage" class="mt-3 rounded bg-[#fff1f2] px-3 py-2 text-[12px] text-[#be123c]">{{ errorMessage }}</p>
      <p v-if="statusMessage" class="mt-3 rounded bg-[#f0fdf4] px-3 py-2 text-[12px] text-[#15803d]">{{ statusMessage }}</p>

      <form v-if="formOpen" class="mt-3 space-y-3 rounded-[5px] border border-[#b6dcfb] bg-[#f0f7ff] p-3.5" @submit.prevent="handleCreate">
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">작업 이름</label>
            <input v-model="taskName" type="text" placeholder="예: 30일 지난 휴지통 자동 비우기" class="dsm-input w-full bg-white" />
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">작업 유형</label>
            <select v-model="taskKind" class="dsm-input w-full bg-white">
              <option value="recycle_cleanup">휴지통(#recycle) 자동 정리</option>
              <option value="backup">등록된 백업 작업 실행</option>
              <option v-if="authStore.accessTier === 'private'" value="shell">사용자 셸 스크립트 (내부망 전용)</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">실행 주기</label>
            <select v-model="taskSchedule" class="dsm-input w-full bg-white">
              <option v-for="p in SCHEDULE_PRESETS" :key="p.value" :value="p.value">{{ p.label }}</option>
            </select>
          </div>
          <div v-if="taskSchedule === 'custom'">
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">크론 표현식 (분 시 일 월 요일)</label>
            <input v-model="customCron" type="text" placeholder="0 4 * * *" class="dsm-input w-full bg-white font-mono" />
          </div>
        </div>

        <div v-if="taskKind === 'recycle_cleanup'" class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">대상 공유 폴더</label>
            <select v-model="recycleRootId" class="dsm-input w-full bg-white">
              <option value="">전체 쓰기 가능 공유 폴더</option>
              <option v-for="r in roots" :key="r.id" :value="r.id">{{ r.name }} ({{ r.id }})</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-[11px] font-medium text-[#475569]">보관 일수 (경과 시 영구 삭제)</label>
            <input v-model.number="recycleMaxDays" type="number" min="1" max="365" class="dsm-input w-full bg-white" />
          </div>
        </div>

        <div v-else-if="taskKind === 'backup'">
          <label class="mb-1 block text-[11px] font-medium text-[#475569]">실행할 백업 작업</label>
          <select v-model.number="selectedBackupId" class="dsm-input w-full bg-white">
            <option v-if="backups.length === 0" :value="0">먼저 '백업 및 복원' 탭에서 백업 작업을 생성하세요</option>
            <option v-for="b in backups" :key="b.id" :value="b.id">{{ b.name }} ({{ b.srcRootId }} → {{ b.dstRootId }})</option>
          </select>
        </div>

        <div v-else>
          <label class="mb-1 block text-[11px] font-medium text-[#475569]">실행할 셸 명령어 (/bin/sh -c)</label>
          <textarea v-model="shellCommand" rows="2" placeholder="예: docker image prune -f" class="dsm-input w-full bg-white py-1.5 font-mono text-[11.5px]" />
        </div>

        <div class="flex justify-end gap-2">
          <button type="button" class="dsm-btn" @click="formOpen = false">취소</button>
          <button type="submit" class="dsm-btn dsm-btn-primary" :disabled="creating || !taskName.trim()">
            {{ creating ? '저장 중...' : '저장' }}
          </button>
        </div>
      </form>

      <div v-if="tasks.length === 0" class="py-10 text-center text-[12px] text-[#7f8c9a]">
        등록된 예약 작업이 없습니다. '작업 추가' 버튼으로 휴지통 자동 정리나 정기 백업을 예약해 보세요.
      </div>

      <div v-else class="mt-3 space-y-2">
        <div
          v-for="task in tasks"
          :key="task.id"
          class="rounded-[5px] border border-[#e5e9ef] bg-[#fafbfc] p-3"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="font-semibold text-[#1e293b]">{{ task.name }}</span>
                <span class="rounded bg-[#e7f3ff] px-1.5 py-0.5 text-[10.5px] font-medium text-[#005fa8]">
                  {{ kindLabel(task.kind) }}
                </span>
                <span class="rounded bg-slate-200/70 px-1.5 py-0.5 font-mono text-[10.5px] text-slate-700">
                  {{ task.schedule }}
                </span>
                <span
                  v-if="task.lastStatus"
                  class="rounded px-1.5 py-0.5 text-[10.5px] font-medium"
                  :class="task.lastStatus === 'ok' ? 'bg-emerald-100 text-emerald-700' : 'bg-rose-100 text-rose-700'"
                >
                  {{ task.lastStatus === 'ok' ? '성공' : '실패' }}
                </span>
              </div>
              <div class="mt-1 text-[11px] text-[#64748b]">
                마지막 실행: {{ task.lastRunAt ? formatDateTime(task.lastRunAt) : '기록 없음' }}
              </div>
            </div>

            <div class="flex shrink-0 items-center gap-1.5">
              <label class="inline-flex cursor-pointer items-center gap-1.5 pr-1 text-[11.5px] text-[#475569]">
                <input type="checkbox" class="accent-[#0086e5]" :checked="task.enabled" @change="handleToggle(task)" />
                <span>활성</span>
              </label>
              <button
                type="button"
                class="dsm-btn !h-7 !px-2.5"
                :disabled="runningId === task.id"
                @click="handleRunNow(task)"
              >
                <Play class="h-3 w-3 text-[#0086e5]" />
                <span>{{ runningId === task.id ? '실행 중...' : '지금 실행' }}</span>
              </button>
              <button type="button" class="dsm-btn dsm-btn-danger !h-7 !px-2" @click="handleDelete(task.id)">
                <Trash2 class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
          <pre
            v-if="task.lastOutput"
            class="mt-2 max-h-24 overflow-auto rounded border border-[#e2e8f0] bg-white p-2 font-mono text-[11px] whitespace-pre-wrap text-[#334155]"
          >{{ task.lastOutput }}</pre>
        </div>
      </div>
    </section>
  </div>
</template>
