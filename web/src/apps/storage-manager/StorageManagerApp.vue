<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  CopyCheck,
  Cpu,
  Database,
  HardDrive,
  Info,
  Layers,
  PieChart,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Thermometer,
  X,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import type {
  SmartDetail,
  StorageHealth,
  StorageOverview,
  StoragePhysicalDrive,
} from '../../types/api'
import { formatBytes } from '../../utils/format'
import { useStorageJobsStore, type StorageManagerTab } from '../../stores/storageJobs'
import DiskUsageAnalyzer from './DiskUsageAnalyzer.vue'
import DuplicateFinder from './DuplicateFinder.vue'

type StorageTab = StorageManagerTab

const storageJobs = useStorageJobsStore()
const activeTab = ref<StorageTab>(storageJobs.consumeRequestedTab() ?? 'overview')

watch(
  () => storageJobs.requestedTab,
  (next) => {
    if (next) {
      activeTab.value = next
      storageJobs.requestedTab = null
    }
  },
)
const overview = ref<StorageOverview | null>(null)
const loading = ref(false)
const errorMessage = ref('')
const expandedDriveNames = ref<readonly string[]>([])

const smartModalOpen = ref(false)
const smartLoading = ref(false)
const smartTargetDrive = ref<StoragePhysicalDrive | null>(null)
const smartDetail = ref<SmartDetail | null>(null)
const smartError = ref('')

let pollTimer: ReturnType<typeof setInterval> | null = null

async function loadOverview(silent = false): Promise<void> {
  if (!silent) {
    loading.value = true
  }
  errorMessage.value = ''
  try {
    overview.value = await api.fetchStorageOverview()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '스토리지 정보를 불러오지 못했습니다.'
  } finally {
    if (!silent) {
      loading.value = false
    }
  }
}

onMounted(() => {
  void loadOverview()
  pollTimer = setInterval(() => {
    void loadOverview(true)
  }, 5000)
})

onUnmounted(() => {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
})

function toggleDriveExpand(name: string): void {
  if (expandedDriveNames.value.includes(name)) {
    expandedDriveNames.value = expandedDriveNames.value.filter((n) => n !== name)
  } else {
    expandedDriveNames.value = [...expandedDriveNames.value, name]
  }
}

async function openSmartModal(drive: StoragePhysicalDrive): Promise<void> {
  smartTargetDrive.value = drive
  smartDetail.value = null
  smartError.value = ''
  smartModalOpen.value = true
  smartLoading.value = true
  try {
    smartDetail.value = await api.fetchStorageSmart(drive.device)
  } catch (err) {
    smartError.value = err instanceof Error ? err.message : 'S.M.A.R.T. 정보를 불러오지 못했습니다.'
  } finally {
    smartLoading.value = false
  }
}

function closeSmartModal(): void {
  smartModalOpen.value = false
}

function inspectDriveFromOverview(drive: StoragePhysicalDrive): void {
  activeTab.value = 'drives'
  if (!expandedDriveNames.value.includes(drive.name)) {
    expandedDriveNames.value = [...expandedDriveNames.value, drive.name]
  }
}

function healthLabel(health: StorageHealth): string {
  switch (health) {
    case 'healthy':
      return '정상'
    case 'warning':
      return '주의'
    case 'critical':
      return '위험'
    case 'unknown':
      return '확인 불가'
    default: {
      const _exhaustive: never = health
      return _exhaustive
    }
  }
}

function healthBadgeClass(health: StorageHealth): string {
  switch (health) {
    case 'healthy':
      return 'border-[#bbf7d0] bg-[#f0fdf4] text-[#15803d]'
    case 'warning':
      return 'border-[#fde68a] bg-[#fffbeb] text-[#b45309]'
    case 'critical':
      return 'border-[#fecdd3] bg-[#fff1f2] text-[#be123c]'
    case 'unknown':
      return 'border-[#dce2ea] bg-[#f8fafc] text-[#64748b]'
    default: {
      const _exhaustive: never = health
      return _exhaustive
    }
  }
}

function barColorClass(percent: number): string {
  if (percent >= 90) return 'bg-[#e11d48]'
  if (percent >= 80) return 'bg-[#f59e0b]'
  return 'bg-[#0572ec]'
}

function formatRate(bps: number): string {
  if (!Number.isFinite(bps) || bps <= 0) return '0 B/s'
  return `${formatBytes(bps)}/s`
}

const donutCircumference = 2 * Math.PI * 42

const donutDashOffset = computed<number>(() => {
  const pct = overview.value?.summary.usedPercent ?? 0
  const clamped = Math.min(100, Math.max(0, pct))
  return donutCircumference * (1 - clamped / 100)
})

const donutStrokeColor = computed<string>(() => {
  const pct = overview.value?.summary.usedPercent ?? 0
  if (pct >= 90) return '#e11d48'
  if (pct >= 80) return '#f59e0b'
  return '#0572ec'
})

const NAV_ITEMS: readonly { readonly id: StorageTab; readonly label: string }[] = [
  { id: 'overview', label: '개요' },
  { id: 'volumes', label: '스토리지' },
  { id: 'drives', label: 'HDD/SSD' },
  { id: 'usage', label: '용량 분석' },
  { id: 'duplicates', label: '중복 파일' },
]
</script>

<template>
  <div class="relative flex h-full w-full overflow-hidden bg-[#f4f6f9] text-[12px] text-[#1e293b]">
    <!-- Left DSM Sidebar -->
    <aside class="flex w-44 shrink-0 flex-col justify-between border-r border-[#dce2ea] bg-[#f5f7fa] p-2">
      <div>
        <div class="mb-1.5 px-2.5 pt-1 text-[11px] font-semibold text-[#64748b]">저장소 관리자</div>
        <nav class="space-y-1">
          <button
            v-for="item in NAV_ITEMS"
            :key="item.id"
            type="button"
            class="flex w-full cursor-pointer items-center gap-2 rounded-[4px] px-2.5 py-2 text-left text-[12px] transition"
            :class="
              activeTab === item.id
                ? 'bg-[#e6f0ff] font-semibold text-[#0058cc]'
                : 'text-[#334155] hover:bg-[#eaeef4]'
            "
            @click="activeTab = item.id"
          >
            <Activity v-if="item.id === 'overview'" class="h-4 w-4 shrink-0" />
            <Layers v-else-if="item.id === 'volumes'" class="h-4 w-4 shrink-0" />
            <HardDrive v-else-if="item.id === 'drives'" class="h-4 w-4 shrink-0" />
            <PieChart v-else-if="item.id === 'usage'" class="h-4 w-4 shrink-0" />
            <CopyCheck v-else class="h-4 w-4 shrink-0" />
            <span class="truncate">{{ item.label }}</span>
          </button>
        </nav>
      </div>

      <div v-if="overview" class="rounded-[4px] border border-[#dce2ea] bg-white p-2.5 text-[11px] text-[#475569]">
        <div class="font-semibold text-[#1e293b]">{{ overview.hostname || 'DiskStation' }}</div>
        <div class="mt-1 flex items-center justify-between">
          <span>드라이브</span>
          <span class="font-mono font-semibold text-[#1e293b]">{{ overview.summary.driveCount }}개</span>
        </div>
        <div class="mt-0.5 flex items-center justify-between">
          <span>볼륨</span>
          <span class="font-mono font-semibold text-[#1e293b]">{{ overview.summary.volumeCount }}개</span>
        </div>
      </div>
    </aside>

    <!-- Main Content -->
    <div class="flex min-w-0 flex-1 flex-col overflow-hidden">
      <!-- Top Bar -->
      <header class="flex shrink-0 items-center justify-between gap-2 border-b border-[#dce2ea] bg-white px-4 py-2.5">
        <div class="flex items-center gap-2">
          <Database class="h-4 w-4 text-[#0572ec]" />
          <h2 class="text-[13.5px] font-semibold text-[#1e293b]">
            {{
              activeTab === 'overview'
                ? '스토리지 개요'
                : activeTab === 'volumes'
                  ? '스토리지 볼륨'
                  : activeTab === 'drives'
                    ? 'HDD / SSD 드라이브'
                    : activeTab === 'usage'
                      ? '폴더별 용량 분석'
                      : '중복 파일 찾기'
            }}
          </h2>
        </div>
        <button
          v-if="activeTab !== 'usage' && activeTab !== 'duplicates'"
          type="button"
          class="dsm-btn"
          :disabled="loading"
          @click="loadOverview()"
        >
          <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
          <span>새로고침</span>
        </button>
      </header>

      <div class="min-w-0 flex-1 overflow-y-auto p-4">
        <div
          v-if="errorMessage"
          class="mb-3 rounded-[4px] border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[12px] font-medium text-[#be123c]"
        >
          {{ errorMessage }}
        </div>

        <div v-if="activeTab === 'usage'">
          <DiskUsageAnalyzer />
        </div>

        <div v-else-if="activeTab === 'duplicates'">
          <DuplicateFinder />
        </div>

        <div v-else-if="!overview && loading" class="py-16 text-center text-[#64748b]">
          저장장치 정보를 불러오는 중...
        </div>

        <!-- TAB 1: OVERVIEW -->
        <div v-else-if="overview && activeTab === 'overview'" class="space-y-4">
          <!-- Synology Health Banner -->
          <section
            class="flex flex-wrap items-center justify-between gap-4 rounded-[6px] border p-4 shadow-2xs"
            :class="
              overview.health === 'healthy'
                ? 'border-[#bbf7d0] bg-gradient-to-r from-[#f0fdf4] to-white'
                : overview.health === 'warning'
                  ? 'border-[#fde68a] bg-gradient-to-r from-[#fffbeb] to-white'
                  : 'border-[#fecdd3] bg-gradient-to-r from-[#fff1f2] to-white'
            "
          >
            <div class="flex items-center gap-3.5">
              <div
                class="flex h-11 w-11 shrink-0 items-center justify-center rounded-full"
                :class="
                  overview.health === 'healthy'
                    ? 'bg-[#dcfce7] text-[#15803d]'
                    : overview.health === 'warning'
                      ? 'bg-[#fef3c7] text-[#b45309]'
                      : 'bg-[#ffe4e6] text-[#be123c]'
                "
              >
                <ShieldCheck v-if="overview.health === 'healthy'" class="h-6 w-6" />
                <AlertTriangle v-else-if="overview.health === 'warning'" class="h-6 w-6" />
                <ShieldAlert v-else class="h-6 w-6" />
              </div>
              <div>
                <div class="flex items-center gap-2">
                  <span class="text-[15px] font-bold text-[#0f172a]">
                    {{ overview.health === 'healthy' ? '정상' : overview.health === 'warning' ? '주의 필요' : '위험' }}
                  </span>
                  <span
                    class="rounded-[3px] border px-1.5 py-0.5 text-[10.5px] font-semibold"
                    :class="healthBadgeClass(overview.health)"
                  >
                    {{ overview.summary.driveCount }}개 드라이브 · {{ overview.summary.volumeCount }}개 볼륨
                  </span>
                </div>
                <p class="mt-0.5 text-[12px] text-[#475569]">{{ overview.healthMessage }}</p>
              </div>
            </div>

            <div class="flex items-center gap-5 text-right tabular-nums">
              <div>
                <div class="text-[11px] text-[#64748b]">전체 용량</div>
                <div class="text-[14px] font-bold text-[#0f172a]">
                  {{ formatBytes(overview.summary.totalCapacityBytes) }}
                </div>
              </div>
              <div>
                <div class="text-[11px] text-[#64748b]">사용 중</div>
                <div class="text-[14px] font-bold text-[#0572ec]">
                  {{ formatBytes(overview.summary.usedBytes) }}
                </div>
              </div>
              <div>
                <div class="text-[11px] text-[#64748b]">사용 가능</div>
                <div class="text-[14px] font-bold text-[#0d9488]">
                  {{ formatBytes(overview.summary.freeBytes) }}
                </div>
              </div>
            </div>
          </section>

          <!-- Drive Bay Chassis + Capacity Donut -->
          <div class="grid grid-cols-1 gap-4 lg:grid-cols-3">
            <!-- NAS Drive Bay Visual -->
            <section class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs lg:col-span-2">
              <div class="mb-3 flex items-center justify-between">
                <div>
                  <h3 class="text-[13px] font-semibold text-[#1e293b]">드라이브 베이 상태</h3>
                  <p class="text-[11px] text-[#64748b]">연결된 물리 저장장치 슬롯 현황입니다. 클릭해 상세 정보를 확인하세요.</p>
                </div>
                <button
                  type="button"
                  class="cursor-pointer text-[11.5px] font-medium text-[#0572ec] hover:underline"
                  @click="activeTab = 'drives'"
                >
                  전체 보기
                </button>
              </div>

              <div class="rounded-[8px] border border-[#334155] bg-[#1e293b] p-3">
                <div class="mb-2.5 flex items-center justify-between text-[10.5px] text-slate-400">
                  <span class="font-semibold tracking-wider text-slate-300 uppercase">DISKSTATION BAY</span>
                  <span class="flex items-center gap-1.5">
                    <span class="h-2 w-2 rounded-full bg-[#22c55e]" />
                    정상 작동
                  </span>
                </div>

                <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                  <button
                    v-for="(drive, idx) in overview.drives"
                    :key="drive.device"
                    type="button"
                    class="group flex cursor-pointer items-center justify-between gap-3 rounded-[6px] border border-slate-700 bg-[#0f172a]/90 p-3 text-left transition hover:border-[#38bdf8] hover:bg-[#17253a]"
                    @click="inspectDriveFromOverview(drive)"
                  >
                    <div class="flex min-w-0 items-center gap-3">
                      <div class="flex flex-col items-center gap-1.5">
                        <span
                          class="h-2.5 w-2.5 rounded-full shadow-xs"
                          :class="
                            drive.health === 'critical'
                              ? 'bg-[#f43f5e]'
                              : drive.health === 'warning'
                                ? 'bg-[#f59e0b]'
                                : 'bg-[#22c55e]'
                          "
                        />
                        <span class="font-mono text-[10px] font-bold text-slate-400">B{{ idx + 1 }}</span>
                      </div>
                      <div class="min-w-0">
                        <div class="flex items-center gap-1.5">
                          <span class="truncate text-[12px] font-semibold text-white">{{ drive.model }}</span>
                        </div>
                        <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-[10.5px] text-slate-400">
                          <span class="rounded bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] text-sky-300">
                            {{ drive.driveType }}
                          </span>
                          <span class="font-mono">{{ drive.device }}</span>
                        </div>
                      </div>
                    </div>

                    <div class="shrink-0 text-right tabular-nums">
                      <div class="text-[12px] font-bold text-slate-100">{{ formatBytes(drive.sizeBytes) }}</div>
                      <div v-if="drive.temperatureC !== null" class="mt-0.5 text-[10.5px] text-emerald-400">
                        {{ drive.temperatureC }} °C
                      </div>
                      <div v-else class="mt-0.5 text-[10.5px] text-slate-400">
                        {{ healthLabel(drive.health) }}
                      </div>
                    </div>
                  </button>
                </div>
              </div>
            </section>

            <!-- Overall Capacity Donut -->
            <section class="flex flex-col items-center justify-between rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs">
              <div class="w-full">
                <h3 class="text-[13px] font-semibold text-[#1e293b]">전체 스토리지 사용률</h3>
                <p class="text-[11px] text-[#64748b]">마운트된 모든 저장장치 합산</p>
              </div>

              <div class="relative my-3 flex h-32 w-32 items-center justify-center">
                <svg viewBox="0 0 100 100" class="h-full w-full -rotate-90">
                  <circle cx="50" cy="50" r="42" fill="none" stroke="#e2e8f0" stroke-width="10" />
                  <circle
                    cx="50"
                    cy="50"
                    r="42"
                    fill="none"
                    :stroke="donutStrokeColor"
                    stroke-width="10"
                    stroke-linecap="round"
                    :stroke-dasharray="donutCircumference"
                    :stroke-dashoffset="donutDashOffset"
                    class="transition-all duration-500"
                  />
                </svg>
                <div class="absolute inset-0 flex flex-col items-center justify-center tabular-nums">
                  <span class="text-[20px] font-bold text-[#0f172a]">
                    {{ overview.summary.usedPercent.toFixed(1) }}%
                  </span>
                  <span class="text-[10.5px] text-[#64748b]">사용 중</span>
                </div>
              </div>

              <div class="w-full space-y-1 border-t border-[#eef2f6] pt-2.5 text-[11.5px] tabular-nums">
                <div class="flex justify-between">
                  <span class="text-[#64748b]">사용 용량</span>
                  <span class="font-semibold text-[#1e293b]">{{ formatBytes(overview.summary.usedBytes) }}</span>
                </div>
                <div class="flex justify-between">
                  <span class="text-[#64748b]">여유 공간</span>
                  <span class="font-semibold text-[#0d9488]">{{ formatBytes(overview.summary.freeBytes) }}</span>
                </div>
              </div>
            </section>
          </div>

          <!-- Volume Usage Summary List -->
          <section class="rounded-[6px] border border-[#dce2ea] bg-white shadow-2xs">
            <div class="flex items-center justify-between border-b border-[#dce2ea] bg-[#f8fafc] px-4 py-2.5">
              <h3 class="text-[13px] font-semibold text-[#1e293b]">볼륨 사용 현황</h3>
              <button
                type="button"
                class="cursor-pointer text-[11.5px] font-medium text-[#0572ec] hover:underline"
                @click="activeTab = 'volumes'"
              >
                상세 관리
              </button>
            </div>
            <div class="divide-y divide-[#eef2f6]">
              <div v-for="vol in overview.volumes" :key="vol.id" class="space-y-1.5 px-4 py-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-center gap-2">
                    <span class="font-semibold text-[#1e293b]">{{ vol.name }}</span>
                    <span class="rounded-[3px] border border-[#dce2ea] bg-[#f8fafc] px-1.5 py-0.5 font-mono text-[10px] text-[#64748b]">
                      {{ vol.fsType || 'disk' }}
                    </span>
                    <span
                      class="rounded-[3px] border px-1.5 py-0.5 text-[10px] font-semibold"
                      :class="healthBadgeClass(vol.health)"
                    >
                      {{ healthLabel(vol.health) }}
                    </span>
                  </div>
                  <div class="font-mono text-[11.5px] tabular-nums text-[#475569]">
                    <strong class="text-[#1e293b]">{{ formatBytes(vol.usedBytes) }}</strong>
                    / {{ formatBytes(vol.totalBytes) }}
                    <span class="ml-1.5 font-semibold text-[#0572ec]">({{ vol.usedPercent.toFixed(1) }}%)</span>
                  </div>
                </div>
                <div class="h-2 w-full overflow-hidden rounded-full bg-[#e2e8f0]">
                  <div
                    class="h-full rounded-full transition-all"
                    :class="barColorClass(vol.usedPercent)"
                    :style="{ width: `${Math.min(100, Math.max(0, vol.usedPercent))}%` }"
                  />
                </div>
              </div>
            </div>
          </section>
        </div>

        <!-- TAB 2: VOLUMES -->
        <div v-else-if="overview && activeTab === 'volumes'" class="space-y-3">
          <div
            v-for="(vol, idx) in overview.volumes"
            :key="vol.id"
            class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-2xs"
          >
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="flex items-center gap-2.5">
                <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-[6px] bg-[#eff6ff] text-[#0572ec]">
                  <Layers class="h-5 w-5" />
                </div>
                <div>
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-[13.5px] font-bold text-[#1e293b]">볼륨 {{ idx + 1 }} · {{ vol.name }}</span>
                    <span
                      class="rounded-[3px] border px-1.5 py-0.5 text-[10.5px] font-semibold"
                      :class="healthBadgeClass(vol.health)"
                    >
                      {{ healthLabel(vol.health) }}
                    </span>
                    <span
                      v-if="vol.readOnly"
                      class="rounded-[3px] border border-[#fde68a] bg-[#fffbeb] px-1.5 py-0.5 text-[10.5px] font-semibold text-[#b45309]"
                    >
                      읽기 전용
                    </span>
                  </div>
                  <div class="mt-0.5 flex flex-wrap items-center gap-2 font-mono text-[11px] text-[#64748b]">
                    <span>장치 {{ vol.device }}</span>
                    <span>·</span>
                    <span>마운트 {{ vol.mountpoint }}</span>
                    <span>·</span>
                    <span>파일 시스템 {{ vol.fsType || '알 수 없음' }}</span>
                  </div>
                </div>
              </div>

              <div class="text-right font-mono tabular-nums">
                <div class="text-[15px] font-bold text-[#0572ec]">{{ vol.usedPercent.toFixed(1) }}%</div>
                <div class="text-[11px] text-[#64748b]">사용률</div>
              </div>
            </div>

            <div class="mt-3 h-2.5 w-full overflow-hidden rounded-full bg-[#e2e8f0]">
              <div
                class="h-full rounded-full transition-all"
                :class="barColorClass(vol.usedPercent)"
                :style="{ width: `${Math.min(100, Math.max(0, vol.usedPercent))}%` }"
              />
            </div>

            <div class="mt-3 grid grid-cols-3 gap-2 rounded-[4px] border border-[#eef2f6] bg-[#f8fafc] px-3 py-2 text-[11.5px] tabular-nums">
              <div>
                <div class="text-[10.5px] text-[#64748b]">전체 용량</div>
                <div class="font-semibold text-[#1e293b]">{{ formatBytes(vol.totalBytes) }}</div>
              </div>
              <div>
                <div class="text-[10.5px] text-[#64748b]">사용 용량</div>
                <div class="font-semibold text-[#1e293b]">{{ formatBytes(vol.usedBytes) }}</div>
              </div>
              <div>
                <div class="text-[10.5px] text-[#64748b]">사용 가능</div>
                <div class="font-semibold text-[#0d9488]">{{ formatBytes(vol.freeBytes) }}</div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 3: HDD/SSD -->
        <div v-else-if="overview && activeTab === 'drives'" class="space-y-3">
          <div
            v-for="(drive, idx) in overview.drives"
            :key="drive.device"
            class="overflow-hidden rounded-[6px] border border-[#dce2ea] bg-white shadow-2xs"
          >
            <div class="flex flex-wrap items-center justify-between gap-3 p-4">
              <div class="flex min-w-0 items-center gap-3">
                <button
                  type="button"
                  class="flex h-6 w-6 shrink-0 cursor-pointer items-center justify-center rounded text-[#64748b] hover:bg-[#f1f5f9] hover:text-[#1e293b]"
                  @click="toggleDriveExpand(drive.name)"
                >
                  <ChevronDown v-if="expandedDriveNames.includes(drive.name)" class="h-4 w-4" />
                  <ChevronRight v-else class="h-4 w-4" />
                </button>

                <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-[6px] bg-[#0f172a] text-sky-400">
                  <Cpu v-if="drive.driveType.includes('NVMe')" class="h-5 w-5" />
                  <HardDrive v-else class="h-5 w-5" />
                </div>

                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-[13px] font-bold text-[#1e293b]">드라이브 {{ idx + 1 }}</span>
                    <span class="truncate text-[13px] font-semibold text-[#334155]">{{ drive.model }}</span>
                    <span class="rounded-[3px] border border-[#bfdbfe] bg-[#eff6ff] px-1.5 py-0.5 text-[10.5px] font-semibold text-[#0058cc]">
                      {{ drive.driveType }}
                    </span>
                    <span
                      class="rounded-[3px] border px-1.5 py-0.5 text-[10.5px] font-semibold"
                      :class="healthBadgeClass(drive.health)"
                    >
                      {{ healthLabel(drive.health) }}
                    </span>
                  </div>
                  <div class="mt-0.5 flex flex-wrap items-center gap-2.5 text-[11px] text-[#64748b]">
                    <span class="font-mono">{{ drive.device }}</span>
                    <span>용량 <strong class="text-[#1e293b]">{{ formatBytes(drive.sizeBytes) }}</strong></span>
                    <span v-if="drive.transport">인터페이스 {{ drive.transport }}</span>
                    <span v-if="drive.serial" class="font-mono">S/N {{ drive.serial }}</span>
                    <span v-if="drive.temperatureC !== null" class="inline-flex items-center gap-0.5 text-[#0d9488]">
                      <Thermometer class="h-3 w-3" />
                      {{ drive.temperatureC }} °C
                    </span>
                    <span v-if="overview.os === 'linux'" class="font-mono">
                      R {{ formatRate(drive.readBytesPerSec) }} / W {{ formatRate(drive.writeBytesPerSec) }}
                    </span>
                  </div>
                </div>
              </div>

              <button
                type="button"
                class="dsm-btn shrink-0"
                @click="openSmartModal(drive)"
              >
                <Info class="h-3.5 w-3.5 text-[#0572ec]" />
                <span>상태 정보 (S.M.A.R.T.)</span>
              </button>
            </div>

            <!-- Expanded Partition Map -->
            <div
              v-if="expandedDriveNames.includes(drive.name)"
              class="border-t border-[#eef2f6] bg-[#f8fafc] px-4 py-3"
            >
              <div class="mb-2 text-[11px] font-semibold text-[#475569]">
                파티션 구성 ({{ drive.partitions.length }}개)
              </div>
              <div v-if="drive.partitions.length === 0" class="text-[11.5px] text-[#64748b]">
                감지된 파티션이 없습니다.
              </div>
              <div v-else class="overflow-x-auto rounded-[4px] border border-[#dce2ea] bg-white">
                <table class="w-full border-collapse text-left text-[11.5px]">
                  <thead>
                    <tr class="border-b border-[#dce2ea] bg-[#f8fafc] text-[#475569]">
                      <th class="px-3 py-1.5 font-semibold whitespace-nowrap">파티션</th>
                      <th class="px-3 py-1.5 font-semibold whitespace-nowrap">파일 시스템</th>
                      <th class="px-3 py-1.5 font-semibold whitespace-nowrap">크기</th>
                      <th class="px-3 py-1.5 font-semibold whitespace-nowrap">마운트 경로</th>
                      <th class="px-3 py-1.5 font-semibold whitespace-nowrap">라벨</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-[#eef2f6]">
                    <tr v-for="part in drive.partitions" :key="part.device">
                      <td class="px-3 py-1.5 font-mono whitespace-nowrap text-[#1e293b]">{{ part.device }}</td>
                      <td class="px-3 py-1.5 font-mono whitespace-nowrap text-[#475569]">{{ part.fsType || '-' }}</td>
                      <td class="px-3 py-1.5 font-mono tabular-nums whitespace-nowrap text-[#1e293b]">
                        {{ formatBytes(part.sizeBytes) }}
                      </td>
                      <td class="px-3 py-1.5 font-mono whitespace-nowrap text-[#0572ec]">
                        {{ part.mountpoint || '마운트 안 됨' }}
                      </td>
                      <td class="px-3 py-1.5 whitespace-nowrap text-[#64748b]">{{ part.label || '-' }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- S.M.A.R.T. Health Modal -->
    <div
      v-if="smartModalOpen"
      class="absolute inset-0 z-30 flex items-center justify-center bg-slate-900/45 p-4 backdrop-blur-[1px]"
      @click.self="closeSmartModal"
    >
      <div class="flex max-h-[88%] w-full max-w-[680px] flex-col overflow-hidden rounded-[8px] border border-[#cbd5e1] bg-white shadow-2xl">
        <div class="flex items-center justify-between border-b border-[#dce2ea] bg-[#f8fafc] px-4 py-3">
          <div>
            <h3 class="text-[13.5px] font-semibold text-[#1e293b]">
              S.M.A.R.T. 상태 정보 · {{ smartTargetDrive?.device }}
            </h3>
            <p class="text-[11px] text-[#64748b]">{{ smartTargetDrive?.model }}</p>
          </div>
          <button
            type="button"
            class="flex h-7 w-7 cursor-pointer items-center justify-center rounded text-[#64748b] hover:bg-[#e2e8f0] hover:text-[#1e293b]"
            @click="closeSmartModal"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto p-4">
          <div v-if="smartLoading" class="py-12 text-center text-[#64748b]">
            S.M.A.R.T. 데이터를 조회하는 중...
          </div>

          <div
            v-else-if="smartError"
            class="rounded-[4px] border border-[#fecdd3] bg-[#fff1f2] px-3 py-2.5 text-[12px] text-[#be123c]"
          >
            {{ smartError }}
          </div>

          <div v-else-if="smartDetail && !smartDetail.available" class="space-y-3">
            <div class="rounded-[6px] border border-[#fde68a] bg-[#fffbeb] p-3.5 text-[12px] text-[#92400e]">
              <div class="font-semibold">S.M.A.R.T. 정보를 읽을 수 없습니다</div>
              <p class="mt-1">{{ smartDetail.message }}</p>
            </div>
            <div class="rounded-[6px] border border-[#dce2ea] bg-[#f8fafc] p-3 text-[11.5px] text-[#475569]">
              <div class="font-semibold text-[#1e293b]">Ubuntu 서버에서 S.M.A.R.T. 활성화 방법</div>
              <pre class="mt-1.5 overflow-x-auto rounded bg-[#0f172a] p-2.5 font-mono text-[11px] text-slate-200">sudo apt install -y smartmontools
echo "$USER ALL=(root) NOPASSWD: /usr/sbin/smartctl" | sudo tee /etc/sudoers.d/personal-server-smart</pre>
            </div>
          </div>

          <div v-else-if="smartDetail" class="space-y-4">
            <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
              <div class="rounded-[6px] border border-[#dce2ea] bg-[#f8fafc] p-2.5">
                <div class="text-[10.5px] text-[#64748b]">진단 결과</div>
                <div class="mt-1 flex items-center gap-1 text-[13px] font-bold">
                  <CheckCircle2 v-if="smartDetail.passed" class="h-4 w-4 text-[#15803d]" />
                  <AlertTriangle v-else class="h-4 w-4 text-[#be123c]" />
                  <span :class="smartDetail.passed ? 'text-[#15803d]' : 'text-[#be123c]'">
                    {{ smartDetail.passed === null ? '확인 불가' : smartDetail.passed ? '정상 (PASSED)' : '이상 감지' }}
                  </span>
                </div>
              </div>
              <div class="rounded-[6px] border border-[#dce2ea] bg-[#f8fafc] p-2.5 tabular-nums">
                <div class="text-[10.5px] text-[#64748b]">온도</div>
                <div class="mt-1 text-[13px] font-bold text-[#1e293b]">
                  {{ smartDetail.temperatureC !== null ? `${smartDetail.temperatureC} °C` : '-' }}
                </div>
              </div>
              <div class="rounded-[6px] border border-[#dce2ea] bg-[#f8fafc] p-2.5 tabular-nums">
                <div class="text-[10.5px] text-[#64748b]">사용 시간</div>
                <div class="mt-1 text-[13px] font-bold text-[#1e293b]">
                  {{ smartDetail.powerOnHours !== null ? `${smartDetail.powerOnHours.toLocaleString()} 시간` : '-' }}
                </div>
              </div>
              <div class="rounded-[6px] border border-[#dce2ea] bg-[#f8fafc] p-2.5 tabular-nums">
                <div class="text-[10.5px] text-[#64748b]">
                  {{ smartDetail.percentageUsed !== null ? '수명 소모율' : '전원 횟수' }}
                </div>
                <div class="mt-1 text-[13px] font-bold text-[#1e293b]">
                  {{
                    smartDetail.percentageUsed !== null
                      ? `${smartDetail.percentageUsed}%`
                      : smartDetail.powerCycles !== null
                        ? `${smartDetail.powerCycles.toLocaleString()} 회`
                        : '-'
                  }}
                </div>
              </div>
            </div>

            <div class="overflow-x-auto rounded-[6px] border border-[#dce2ea]">
              <table class="w-full border-collapse text-left text-[11.5px]">
                <thead>
                  <tr class="border-b border-[#dce2ea] bg-[#f8fafc] text-[#475569]">
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">ID</th>
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">속성</th>
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">현재값</th>
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">최악값</th>
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">임계값</th>
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">원시값</th>
                    <th class="px-3 py-2 font-semibold whitespace-nowrap">상태</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-[#eef2f6]">
                  <tr v-for="attr in smartDetail.attributes" :key="`${attr.id}-${attr.name}`">
                    <td class="px-3 py-1.5 font-mono tabular-nums text-[#64748b]">{{ attr.id }}</td>
                    <td class="px-3 py-1.5 font-medium text-[#1e293b]">{{ attr.name }}</td>
                    <td class="px-3 py-1.5 font-mono tabular-nums text-[#475569]">{{ attr.value }}</td>
                    <td class="px-3 py-1.5 font-mono tabular-nums text-[#475569]">{{ attr.worst || '-' }}</td>
                    <td class="px-3 py-1.5 font-mono tabular-nums text-[#475569]">{{ attr.threshold || '-' }}</td>
                    <td class="px-3 py-1.5 font-mono tabular-nums text-[#1e293b]">{{ attr.rawString }}</td>
                    <td class="px-3 py-1.5">
                      <span
                        class="inline-flex rounded-[3px] border px-1.5 py-0.5 text-[10px] font-semibold"
                        :class="
                          attr.status === 'failed'
                            ? 'border-[#fecdd3] bg-[#fff1f2] text-[#be123c]'
                            : attr.status === 'warning'
                              ? 'border-[#fde68a] bg-[#fffbeb] text-[#b45309]'
                              : 'border-[#bbf7d0] bg-[#f0fdf4] text-[#15803d]'
                        "
                      >
                        {{ attr.status === 'failed' ? '위험' : attr.status === 'warning' ? '주의' : '정상' }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <div class="flex justify-end border-t border-[#dce2ea] bg-[#f8fafc] px-4 py-2.5">
          <button type="button" class="dsm-btn" @click="closeSmartModal">닫기</button>
        </div>
      </div>
    </div>
  </div>
</template>
