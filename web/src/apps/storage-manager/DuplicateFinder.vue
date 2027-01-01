<script setup lang="ts">
import { computed, onMounted } from 'vue'
import {
  AlertTriangle,
  CheckCheck,
  CheckCircle2,
  CopyCheck,
  FolderOpen,
  Search,
  Trash2,
  X,
} from 'lucide-vue-next'
import { useConfirmStore } from '../../stores/confirm'
import { useDesktopStore } from '../../stores/desktop'
import { useStorageJobsStore } from '../../stores/storageJobs'
import type { DuplicateGroup } from '../../types/api'
import { formatBytes, formatDateTime } from '../../utils/format'

const confirmStore = useConfirmStore()
const desktopStore = useDesktopStore()
const storageJobs = useStorageJobsStore()

const roots = computed(() => storageJobs.roots)
const selectedRootId = computed({
  get: () => storageJobs.dupRootId,
  set: (v: string) => {
    storageJobs.dupRootId = v
  },
})
const subPathInput = computed({
  get: () => storageJobs.dupSubPath,
  set: (v: string) => {
    storageJobs.dupSubPath = v
  },
})
const minSizeKB = computed({
  get: () => storageJobs.dupMinSizeKB,
  set: (v: number) => {
    storageJobs.dupMinSizeKB = v
  },
})
const result = computed(() => storageJobs.dupResult)
const scanning = computed(() => storageJobs.dupScanning)
const deleting = computed(() => storageJobs.dupDeleting)
const errorMessage = computed(() => storageJobs.dupError)
const statusMessage = computed(() => storageJobs.dupStatus)
const selectedPaths = computed({
  get: () => storageJobs.dupSelectedPaths,
  set: (v: readonly string[]) => {
    storageJobs.dupSelectedPaths = v
  },
})

const selectedSet = computed(() => new Set(selectedPaths.value))

const selectedRootName = computed(
  () => roots.value.find((r) => r.id === selectedRootId.value)?.name ?? selectedRootId.value,
)

const selectedStats = computed(() => {
  const data = result.value
  if (!data || selectedPaths.value.length === 0) {
    return { count: 0, bytes: 0, fullGroups: 0 }
  }
  const set = selectedSet.value
  let count = 0
  let bytes = 0
  let fullGroups = 0
  for (const group of data.groups) {
    let groupSelected = 0
    for (const file of group.files) {
      if (set.has(file.relPath)) {
        count += 1
        bytes += group.size
        groupSelected += 1
      }
    }
    if (groupSelected === group.files.length) {
      fullGroups += 1
    }
  }
  return { count, bytes, fullGroups }
})

function isFullGroupSelected(group: DuplicateGroup): boolean {
  if (group.files.length === 0) return false
  const set = selectedSet.value
  return group.files.every((f) => set.has(f.relPath))
}

function toggleFile(relPath: string): void {
  if (selectedSet.value.has(relPath)) {
    selectedPaths.value = selectedPaths.value.filter((p) => p !== relPath)
  } else {
    selectedPaths.value = [...selectedPaths.value, relPath]
  }
}

function selectDuplicatesKeepOldest(): void {
  const data = result.value
  if (!data) return
  const next: string[] = []
  for (const group of data.groups) {
    // Keep index 0 (oldest modified / shortest path), select copies 1..n-1
    for (let i = 1; i < group.files.length; i += 1) {
      const item = group.files[i]
      if (item) next.push(item.relPath)
    }
  }
  selectedPaths.value = next
}

function clearSelection(): void {
  selectedPaths.value = []
}

async function runScan(): Promise<void> {
  await storageJobs.runDuplicateScan()
}

function cancelScan(): void {
  storageJobs.cancelDuplicateScan()
}

async function moveSelectedToRecycle(): Promise<void> {
  const data = result.value
  if (!data || data.readOnly || selectedPaths.value.length === 0 || deleting.value) return

  const stats = selectedStats.value
  const warnText =
    stats.fullGroups > 0
      ? `\n\n주의: ${stats.fullGroups}개 그룹의 모든 사본(원본 포함)이 선택되었습니다.`
      : ''

  const ok = await confirmStore.ask({
    title: '중복 파일 정리',
    message: `선택한 ${stats.count}개 파일(${formatBytes(stats.bytes)})을 휴지통(#recycle)으로 이동하시겠습니까?${warnText}`,
    confirmText: '휴지통으로 이동',
    danger: stats.fullGroups > 0,
  })
  if (!ok) return

  await storageJobs.cleanupSelectedDuplicates()
}

function openInFileStation(parentRel: string): void {
  if (!selectedRootId.value) return
  desktopStore.openWindow({
    title: 'File Station',
    payload: {
      kind: 'file-station',
      initialRootId: selectedRootId.value,
      initialPath: parentRel,
    },
  })
}

async function initRoots(): Promise<void> {
  try {
    await storageJobs.ensureRoots()
  } catch (err) {
    storageJobs.dupError = err instanceof Error ? err.message : '마운트 폴더 목록을 불러오지 못했습니다.'
  }
}

onMounted(() => {
  void initRoots()
})
</script>

<template>
  <div class="space-y-4">
    <!-- Control Card -->
    <div class="rounded-[6px] border border-[#dce2ea] bg-white p-3.5 shadow-xs">
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="mr-1 text-[11px] font-semibold text-[#64748b]">대상 공유 폴더</span>
        <button
          v-for="r in roots"
          :key="r.id"
          type="button"
          class="cursor-pointer rounded-[4px] border px-2.5 py-1 text-[11.5px] transition-colors"
          :class="
            selectedRootId === r.id
              ? 'border-[#0572ec] bg-[#e7f3ff] font-semibold text-[#0058cc]'
              : 'border-[#dce2ea] bg-[#f8fafc] text-[#334155] hover:bg-[#eef2f6]'
          "
          @click="selectedRootId = r.id; subPathInput = ''"
        >
          {{ r.name }}
        </button>
      </div>

      <form
        class="mt-3 flex flex-wrap items-center gap-2"
        @submit.prevent="runScan"
      >
        <div class="flex min-w-[200px] flex-1 items-center gap-1.5 rounded-[4px] border border-[#cbd5e1] bg-[#f8fafc] px-2.5 py-1">
          <span class="shrink-0 font-mono text-[11px] font-semibold text-[#0572ec]">
            /{{ selectedRootName || '...' }}/
          </span>
          <input
            v-model="subPathInput"
            type="text"
            class="min-w-0 flex-1 bg-transparent text-[11.5px] text-[#1e293b] outline-none"
            placeholder="하위 폴더 경로 (비우면 전체)"
          />
        </div>

        <label class="flex items-center gap-1.5 text-[11.5px] text-[#475569]">
          <span>최소 크기</span>
          <select v-model.number="minSizeKB" class="dsm-select !h-7 !py-0 !text-[11.5px]">
            <option :value="1">1 KB 이상</option>
            <option :value="1024">1 MB 이상</option>
            <option :value="10240">10 MB 이상</option>
            <option :value="102400">100 MB 이상</option>
          </select>
        </label>

        <button
          v-if="!scanning"
          type="submit"
          class="dsm-btn dsm-btn-primary !h-7 !px-3 !text-[11.5px]"
          :disabled="!selectedRootId"
        >
          <Search class="h-3.5 w-3.5" />
          <span>중복 검사</span>
        </button>
        <button
          v-else
          type="button"
          class="dsm-btn dsm-btn-danger !h-7 !px-3 !text-[11.5px]"
          @click="cancelScan"
        >
          <X class="h-3.5 w-3.5" />
          <span>중지</span>
        </button>
      </form>

      <p class="mt-2 text-[11px] text-[#64748b]">
        파일 크기 일치 → 앞·뒤 64KB 부분 해시 → 전체 SHA-256 검증 순서로 정확하게 중복을 찾습니다. 휴지통(#recycle)은 제외됩니다.
      </p>
    </div>

    <!-- Error / Status Banners -->
    <div
      v-if="errorMessage"
      class="rounded-[4px] border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[12px] font-medium text-[#be123c]"
    >
      {{ errorMessage }}
    </div>
    <div
      v-if="statusMessage"
      class="flex items-center gap-2 rounded-[4px] border border-[#bbf7d0] bg-[#f0fdf4] px-3 py-2 text-[12px] font-medium text-[#15803d]"
    >
      <CheckCircle2 class="h-4 w-4 shrink-0" />
      <span>{{ statusMessage }}</span>
    </div>

    <!-- Scanning State -->
    <div
      v-if="scanning"
      class="rounded-[6px] border border-[#dce2ea] bg-white py-16 text-center text-[#64748b]"
    >
      <div class="mx-auto mb-2.5 h-6 w-6 animate-spin rounded-full border-2 border-[#cbd5e1] border-t-[#0572ec]" />
      <div class="text-[12.5px] font-medium text-[#1e293b]">중복 파일을 검사하는 중입니다...</div>
      <div class="mt-1 text-[11px] text-[#94a3b8]">창을 닫거나 다른 탭으로 이동해도 백그라운드에서 계속 실행되며, 상단 작업 관리자에서 상태를 확인할 수 있습니다.</div>
    </div>

    <!-- Initial Prompt -->
    <div
      v-else-if="!result"
      class="rounded-[6px] border border-dashed border-[#cbd5e1] bg-white py-14 text-center text-[#64748b]"
    >
      <CopyCheck class="mx-auto mb-2 h-8 w-8 text-[#94a3b8]" />
      <div class="text-[12.5px] font-medium text-[#334155]">공유 폴더를 선택하고 중복 검사를 시작하세요</div>
      <div class="mt-1 text-[11px] text-[#94a3b8]">동일한 내용의 사본 파일을 찾아 휴지통으로 안전하게 정리할 수 있습니다.</div>
    </div>

    <!-- Results -->
    <template v-else>
      <!-- Summary KPI Strip -->
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div class="rounded-[6px] border border-[#dce2ea] bg-white p-3 shadow-xs">
          <div class="text-[11px] text-[#64748b]">중복 그룹</div>
          <div class="mt-1 text-[18px] font-bold tabular-nums text-[#0f172a]">
            {{ result.totalGroups.toLocaleString() }}개
          </div>
        </div>
        <div class="rounded-[6px] border border-[#dce2ea] bg-white p-3 shadow-xs">
          <div class="text-[11px] text-[#64748b]">정리 가능 사본</div>
          <div class="mt-1 text-[18px] font-bold tabular-nums text-[#0f172a]">
            {{ result.duplicateFiles.toLocaleString() }}개
          </div>
        </div>
        <div class="rounded-[6px] border border-[#dce2ea] bg-white p-3 shadow-xs">
          <div class="text-[11px] text-[#64748b]">확보 가능 용량</div>
          <div class="mt-1 text-[18px] font-bold tabular-nums text-[#0572ec]">
            {{ formatBytes(result.reclaimableBytes) }}
          </div>
        </div>
        <div class="rounded-[6px] border border-[#dce2ea] bg-white p-3 shadow-xs">
          <div class="text-[11px] text-[#64748b]">검사 파일 / 소요</div>
          <div class="mt-1 text-[13px] font-semibold tabular-nums text-[#334155]">
            {{ result.scannedFiles.toLocaleString() }}개 · {{ result.scannedMs }}ms
          </div>
          <div v-if="result.truncated" class="mt-0.5 text-[10.5px] text-[#d97706]">상위 100그룹만 표시</div>
        </div>
      </div>

      <!-- Empty Result -->
      <div
        v-if="result.groups.length === 0"
        class="rounded-[6px] border border-[#bbf7d0] bg-[#f0fdf4] py-12 text-center text-[#15803d]"
      >
        <CheckCircle2 class="mx-auto mb-2 h-8 w-8" />
        <div class="text-[13px] font-semibold">중복 파일이 발견되지 않았습니다</div>
        <div class="mt-1 text-[11.5px] text-[#166534]">
          조건({{ formatBytes(minSizeKB * 1024) }} 이상)에 해당하는 중복 파일이 없습니다.
        </div>
      </div>

      <!-- Action Toolbar + Duplicate Groups -->
      <template v-else>
        <div class="flex flex-wrap items-center justify-between gap-2 rounded-[6px] border border-[#dce2ea] bg-white px-3.5 py-2.5 shadow-xs">
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="dsm-btn !h-7 !px-2.5 !text-[11.5px]"
              :disabled="result.readOnly"
              @click="selectDuplicatesKeepOldest"
            >
              <CheckCheck class="h-3.5 w-3.5 text-[#0572ec]" />
              <span>원본 외 중복 자동 선택</span>
            </button>
            <button
              v-if="selectedPaths.length > 0"
              type="button"
              class="dsm-btn !h-7 !px-2.5 !text-[11.5px]"
              @click="clearSelection"
            >
              선택 해제
            </button>
            <span v-if="result.readOnly" class="text-[11px] font-medium text-[#b45309]">
              읽기 전용 폴더는 삭제할 수 없습니다.
            </span>
          </div>

          <div class="flex items-center gap-2.5">
            <span v-if="selectedStats.count > 0" class="text-[11.5px] text-[#334155]">
              선택 <strong class="tabular-nums">{{ selectedStats.count }}</strong>개 ·
              <strong class="tabular-nums text-[#0572ec]">{{ formatBytes(selectedStats.bytes) }}</strong>
            </span>
            <button
              type="button"
              class="dsm-btn dsm-btn-danger-solid !h-7 !px-3 !text-[11.5px]"
              :disabled="result.readOnly || selectedStats.count === 0 || deleting"
              @click="moveSelectedToRecycle"
            >
              <Trash2 class="h-3.5 w-3.5" />
              <span>{{ deleting ? '정리 중...' : '휴지통으로 이동' }}</span>
            </button>
          </div>
        </div>

        <div class="space-y-3">
          <div
            v-for="group in result.groups"
            :key="group.hash"
            class="overflow-hidden rounded-[6px] border border-[#dce2ea] bg-white shadow-xs"
          >
            <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[#e2e8f0] bg-[#f8fafc] px-3.5 py-2 text-[11.5px]">
              <div class="flex items-center gap-2">
                <span class="font-mono font-semibold text-[#0f172a]">{{ formatBytes(group.size) }}</span>
                <span class="rounded bg-[#e2e8f0] px-1.5 py-0.5 text-[10.5px] font-medium text-[#334155]">
                  {{ group.count }}개 동일
                </span>
                <span class="font-mono text-[10.5px] text-[#94a3b8]" :title="group.hash">
                  SHA-256: {{ group.hash.slice(0, 12) }}…
                </span>
                <span
                  v-if="isFullGroupSelected(group)"
                  class="inline-flex items-center gap-1 rounded bg-[#fff1f2] px-1.5 py-0.5 text-[10.5px] font-medium text-[#be123c]"
                >
                  <AlertTriangle class="h-3 w-3" />
                  <span>그룹 전체 선택됨</span>
                </span>
              </div>
              <span class="font-medium tabular-nums text-[#d97706]">
                낭비 {{ formatBytes(group.wastedBytes) }}
              </span>
            </div>

            <div class="divide-y divide-[#f1f5f9]">
              <label
                v-for="(file, idx) in group.files"
                :key="file.relPath"
                class="flex cursor-pointer items-center justify-between gap-3 px-3.5 py-2 transition-colors hover:bg-[#f6f9fc]"
                :class="selectedSet.has(file.relPath) ? 'bg-[#fff5f6]' : ''"
              >
                <div class="flex min-w-0 flex-1 items-center gap-2.5">
                  <input
                    type="checkbox"
                    class="h-3.5 w-3.5 shrink-0 accent-[#e11d48]"
                    :disabled="result.readOnly"
                    :checked="selectedSet.has(file.relPath)"
                    @change="toggleFile(file.relPath)"
                  />
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <span
                        v-if="idx === 0"
                        class="shrink-0 rounded bg-[#e7f3ff] px-1.5 py-0.5 text-[10px] font-semibold text-[#0058cc]"
                      >
                        원본 권장
                      </span>
                      <span class="truncate text-[12px] font-medium text-[#1e293b]" :title="file.name">
                        {{ file.name }}
                      </span>
                    </div>
                    <div class="truncate font-mono text-[10.5px] text-[#64748b]" :title="file.relPath">
                      /{{ result.rootName }}{{ file.parentRel ? `/${file.parentRel}` : '' }}
                    </div>
                  </div>
                </div>

                <div class="flex shrink-0 items-center gap-3">
                  <span class="hidden text-[11px] tabular-nums text-[#64748b] sm:inline">
                    {{ formatDateTime(file.modTime) }}
                  </span>
                  <button
                    type="button"
                    class="inline-flex cursor-pointer items-center gap-1 rounded px-2 py-0.5 text-[11px] text-[#0572ec] hover:bg-[#e7f3ff]"
                    @click.prevent.stop="openInFileStation(file.parentRel)"
                  >
                    <FolderOpen class="h-3 w-3" />
                    <span>폴더 열기</span>
                  </button>
                </div>
              </label>
            </div>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>
