<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ChevronLeft,
  ChevronRight,
  ExternalLink,
  FileText,
  Film,
  Folder,
  FolderArchive,
  FolderOpen,
  Image,
  Music,
  PieChart,
  RefreshCw,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useDesktopStore } from '../../stores/desktop'
import type {
  DiskUsageChild,
  DiskUsageResponse,
  FileKind,
  MountRoot,
} from '../../types/api'
import { formatBytes, formatDateTime } from '../../utils/format'

interface TreemapBlock {
  readonly id: string
  readonly name: string
  readonly relPath: string
  readonly isDir: boolean
  readonly bytes: number
  readonly percent: number
  readonly x: number
  readonly y: number
  readonly w: number
  readonly h: number
  readonly color: string
  readonly clickable: boolean
}

const TREEMAP_PALETTE = [
  '#0284c7',
  '#2563eb',
  '#0d9488',
  '#7c3aed',
  '#d97706',
  '#e11d48',
  '#059669',
  '#4f46e5',
  '#0891b2',
  '#ea580c',
  '#9333ea',
  '#475569',
] as const

const desktopStore = useDesktopStore()

const roots = ref<readonly MountRoot[]>([])
const selectedRootId = ref('')
const currentRelPath = ref('')
const topCount = ref<number>(20)
const usage = ref<DiskUsageResponse | null>(null)
const loading = ref(false)
const errorMessage = ref('')
const showAllChildren = ref(false)

let activeAbort: AbortController | null = null

const breadcrumbs = computed(() => {
  if (!currentRelPath.value) return []
  const parts = currentRelPath.value.split('/').filter(Boolean)
  return parts.map((name, idx) => ({
    name,
    relPath: parts.slice(0, idx + 1).join('/'),
  }))
})

const selectedRootName = computed(
  () => roots.value.find((r) => r.id === selectedRootId.value)?.name ?? selectedRootId.value,
)

const visibleChildren = computed(() => {
  const list = usage.value?.children ?? []
  if (showAllChildren.value || list.length <= 25) return list
  return list.slice(0, 25)
})

function kindLabel(kind: FileKind): string {
  switch (kind) {
    case 'video':
      return '동영상'
    case 'image':
      return '이미지'
    case 'audio':
      return '오디오'
    case 'archive':
      return '압축 파일'
    case 'code':
      return '문서 / 코드'
    case 'dir':
      return '폴더'
    case 'file':
      return '기타 파일'
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}

function kindColor(kind: FileKind): string {
  switch (kind) {
    case 'video':
      return '#e11d48'
    case 'image':
      return '#0284c7'
    case 'archive':
      return '#7c3aed'
    case 'audio':
      return '#16a374'
    case 'code':
      return '#d97706'
    case 'dir':
      return '#f59e0b'
    case 'file':
      return '#64748b'
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}

// Recursive binary-partition treemap layout in percentage coordinates (0..100).
const treemapBlocks = computed<readonly TreemapBlock[]>(() => {
  const data = usage.value
  if (!data || data.totalBytes <= 0 || data.children.length === 0) return []

  const nonEmpty = data.children.filter((c) => c.bytes > 0)
  if (nonEmpty.length === 0) return []

  interface RawNode {
    readonly id: string
    readonly name: string
    readonly relPath: string
    readonly isDir: boolean
    readonly bytes: number
    readonly percent: number
    readonly color: string
    readonly clickable: boolean
  }

  const MAX_TILES = 11
  const nodes: RawNode[] = []
  const head = nonEmpty.slice(0, MAX_TILES)
  head.forEach((child, idx) => {
    nodes.push({
      id: child.relPath,
      name: child.name,
      relPath: child.relPath,
      isDir: child.isDir,
      bytes: child.bytes,
      percent: child.percent,
      color: TREEMAP_PALETTE[idx % TREEMAP_PALETTE.length] ?? '#475569',
      clickable: child.isDir,
    })
  })
  if (nonEmpty.length > MAX_TILES) {
    const rest = nonEmpty.slice(MAX_TILES)
    const restBytes = rest.reduce((acc, item) => acc + item.bytes, 0)
    const restPct = Math.round((restBytes / data.totalBytes) * 1000) / 10
    nodes.push({
      id: '__other__',
      name: `기타 (${rest.length}개 항목)`,
      relPath: '',
      isDir: false,
      bytes: restBytes,
      percent: restPct,
      color: '#64748b',
      clickable: false,
    })
  }

  const out: TreemapBlock[] = []
  function layout(items: readonly RawNode[], x: number, y: number, w: number, h: number): void {
    if (items.length === 0 || w <= 0 || h <= 0) return
    if (items.length === 1) {
      const only = items[0]
      if (!only) return
      out.push({ ...only, x, y, w, h })
      return
    }
    const total = items.reduce((sum, item) => sum + item.bytes, 0)
    if (total <= 0) return

    // Split items into two balanced halves by cumulative bytes.
    let halfSum = 0
    let splitIdx = 1
    for (let i = 0; i < items.length - 1; i += 1) {
      halfSum += items[i]?.bytes ?? 0
      splitIdx = i + 1
      if (halfSum >= total / 2) break
    }
    const first = items.slice(0, splitIdx)
    const second = items.slice(splitIdx)
    const ratio = halfSum / total

    if (w >= h) {
      const w1 = w * ratio
      layout(first, x, y, w1, h)
      layout(second, x + w1, y, w - w1, h)
    } else {
      const h1 = h * ratio
      layout(first, x, y, w, h1)
      layout(second, x, y + h1, w, h - h1)
    }
  }

  layout(nodes, 0, 0, 100, 100)
  return out
})

async function analyze(rootId: string, relPath: string): Promise<void> {
  if (!rootId) return
  if (activeAbort) {
    activeAbort.abort()
  }
  const controller = new AbortController()
  activeAbort = controller

  selectedRootId.value = rootId
  currentRelPath.value = relPath
  showAllChildren.value = false
  loading.value = true
  errorMessage.value = ''

  try {
    const res = await api.fetchDiskUsage({
      rootId,
      relPath,
      top: topCount.value,
      signal: controller.signal,
    })
    if (controller.signal.aborted) return
    usage.value = res
  } catch (err) {
    if (controller.signal.aborted) return
    errorMessage.value = err instanceof Error ? err.message : '폴더 용량 분석에 실패했습니다.'
  } finally {
    if (!controller.signal.aborted) {
      loading.value = false
    }
  }
}

async function initRoots(): Promise<void> {
  try {
    const list = await api.fetchRoots()
    roots.value = list
    const first = list[0]
    if (first) {
      await analyze(first.id, '')
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '마운트 폴더 목록을 불러오지 못했습니다.'
  }
}

function goUp(): void {
  if (!currentRelPath.value) return
  const idx = currentRelPath.value.lastIndexOf('/')
  const parent = idx > 0 ? currentRelPath.value.slice(0, idx) : ''
  void analyze(selectedRootId.value, parent)
}

function openChild(child: DiskUsageChild): void {
  if (!child.isDir) return
  void analyze(selectedRootId.value, child.relPath)
}

function openInFileStation(relPath: string): void {
  if (!selectedRootId.value) return
  desktopStore.openWindow({
    title: 'File Station',
    payload: {
      kind: 'file-station',
      initialRootId: selectedRootId.value,
      initialPath: relPath,
    },
  })
}

function handleTopCountChange(): void {
  if (selectedRootId.value) {
    void analyze(selectedRootId.value, currentRelPath.value)
  }
}

onMounted(() => {
  void initRoots()
})

onUnmounted(() => {
  if (activeAbort) {
    activeAbort.abort()
    activeAbort = null
  }
})
</script>

<template>
  <div class="space-y-4">
    <!-- Control & Mount Selector Card -->
    <div class="rounded-[6px] border border-[#dce2ea] bg-white p-3.5 shadow-xs">
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <div class="flex flex-wrap items-center gap-1.5">
          <span class="mr-1 text-[11px] font-semibold text-[#64748b]">공유 폴더</span>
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
            @click="analyze(r.id, '')"
          >
            {{ r.name }}
          </button>
        </div>

        <div class="flex items-center gap-2">
          <label class="flex items-center gap-1.5 text-[11.5px] text-[#475569]">
            <span>대용량 Top</span>
            <select
              v-model.number="topCount"
              class="dsm-select !h-7 !py-0 !text-[11.5px]"
              @change="handleTopCountChange"
            >
              <option :value="10">10</option>
              <option :value="20">20</option>
              <option :value="50">50</option>
            </select>
          </label>
          <button
            type="button"
            class="dsm-btn !h-7 !px-2.5 !text-[11.5px]"
            :disabled="loading || !selectedRootId"
            @click="analyze(selectedRootId, currentRelPath)"
          >
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            <span>다시 분석</span>
          </button>
        </div>
      </div>

      <!-- Breadcrumb Bar -->
      <div class="mt-2.5 flex items-center justify-between gap-2 rounded-[4px] border border-[#e2e8f0] bg-[#f8fafc] px-2.5 py-1.5 text-[11.5px]">
        <div class="flex min-w-0 items-center gap-1 overflow-x-auto">
          <button
            v-if="currentRelPath"
            type="button"
            class="mr-1 inline-flex shrink-0 cursor-pointer items-center gap-0.5 rounded px-1.5 py-0.5 text-[#475569] hover:bg-[#e2e8f0]"
            title="상위 폴더로"
            @click="goUp"
          >
            <ChevronLeft class="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            class="shrink-0 cursor-pointer font-semibold text-[#0572ec] hover:underline"
            @click="analyze(selectedRootId, '')"
          >
            /{{ selectedRootName }}
          </button>
          <template v-for="crumb in breadcrumbs" :key="crumb.relPath">
            <ChevronRight class="h-3 w-3 shrink-0 text-[#94a3b8]" />
            <button
              type="button"
              class="shrink-0 cursor-pointer text-[#334155] hover:text-[#0572ec] hover:underline"
              @click="analyze(selectedRootId, crumb.relPath)"
            >
              {{ crumb.name }}
            </button>
          </template>
        </div>

        <button
          v-if="selectedRootId"
          type="button"
          class="inline-flex shrink-0 cursor-pointer items-center gap-1 rounded px-2 py-0.5 text-[11px] font-medium text-[#0572ec] hover:bg-[#e7f3ff]"
          @click="openInFileStation(currentRelPath)"
        >
          <FolderOpen class="h-3.5 w-3.5" />
          <span>File Station에서 열기</span>
        </button>
      </div>
    </div>

    <!-- Error -->
    <div
      v-if="errorMessage"
      class="rounded-[4px] border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[12px] font-medium text-[#be123c]"
    >
      {{ errorMessage }}
    </div>

    <!-- Loading -->
    <div
      v-if="loading && !usage"
      class="rounded-[6px] border border-[#dce2ea] bg-white py-16 text-center text-[#64748b]"
    >
      하위 폴더와 파일 용량을 집계하는 중...
    </div>

    <div
      v-else-if="roots.length === 0 && !loading"
      class="rounded-[6px] border border-[#dce2ea] bg-white py-16 text-center text-[#64748b]"
    >
      분석할 마운트 폴더가 없습니다.
    </div>

    <template v-else-if="usage">
      <!-- Summary Strip + File Type Breakdown -->
      <div class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-xs">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <div class="flex flex-wrap items-baseline gap-3">
            <div>
              <span class="text-[11px] text-[#64748b]">선택 폴더 총 용량</span>
              <div class="text-[20px] font-bold tabular-nums text-[#0f172a]">
                {{ formatBytes(usage.totalBytes) }}
              </div>
            </div>
            <div class="text-[11.5px] text-[#475569]">
              파일 <strong class="tabular-nums text-[#1e293b]">{{ usage.fileCount.toLocaleString() }}</strong>개 ·
              폴더 <strong class="tabular-nums text-[#1e293b]">{{ usage.dirCount.toLocaleString() }}</strong>개
            </div>
          </div>
          <div class="text-[11px] tabular-nums text-[#94a3b8]">
            분석 소요 {{ usage.scannedMs }}ms
            <span v-if="usage.truncated" class="ml-1 font-medium text-[#d97706]">(항목 상한 도달로 일부 생략)</span>
          </div>
        </div>

        <!-- Stacked Type Bar -->
        <div v-if="usage.byKind.length > 0 && usage.totalBytes > 0" class="mt-3">
          <div class="flex h-3 w-full overflow-hidden rounded-full bg-[#e2e8f0]">
            <div
              v-for="stat in usage.byKind"
              :key="stat.kind"
              class="h-full transition-all"
              :style="{
                width: `${Math.max(stat.percent, 0.4)}%`,
                backgroundColor: kindColor(stat.kind),
              }"
              :title="`${kindLabel(stat.kind)}: ${formatBytes(stat.bytes)} (${stat.percent}%)`"
            />
          </div>
          <div class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-[11px] text-[#475569]">
            <div v-for="stat in usage.byKind" :key="stat.kind" class="flex items-center gap-1.5">
              <span
                class="inline-block h-2.5 w-2.5 rounded-[2px]"
                :style="{ backgroundColor: kindColor(stat.kind) }"
              />
              <span class="font-medium text-[#1e293b]">{{ kindLabel(stat.kind) }}</span>
              <span class="tabular-nums text-[#64748b]">
                {{ formatBytes(stat.bytes) }} ({{ stat.percent }}%, {{ stat.count.toLocaleString() }}개)
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Visual Treemap -->
      <div class="rounded-[6px] border border-[#dce2ea] bg-white p-4 shadow-xs">
        <div class="mb-2.5 flex items-center justify-between">
          <div class="flex items-center gap-1.5 text-[12.5px] font-semibold text-[#1e293b]">
            <PieChart class="h-4 w-4 text-[#0572ec]" />
            <span>디스크 사용량 트리맵</span>
          </div>
          <span class="text-[11px] text-[#64748b]">폴더 블록을 클릭하면 하위 폴더로 드릴다운합니다</span>
        </div>

        <div
          v-if="treemapBlocks.length === 0"
          class="flex h-36 items-center justify-center rounded-[5px] border border-dashed border-[#cbd5e1] bg-[#f8fafc] text-[12px] text-[#94a3b8]"
        >
          이 폴더는 비어 있거나 사용 중인 용량이 0 바이트입니다.
        </div>

        <div
          v-else
          class="relative h-56 w-full overflow-hidden rounded-[5px] border border-[#cbd5e1] bg-[#0f172a]"
          :class="{ 'opacity-60': loading }"
        >
          <button
            v-for="block in treemapBlocks"
            :key="block.id"
            type="button"
            class="absolute flex flex-col justify-between overflow-hidden border border-white/80 p-2 text-left text-white transition-all"
            :class="block.clickable ? 'cursor-pointer hover:brightness-110' : 'cursor-default'"
            :style="{
              left: `${block.x}%`,
              top: `${block.y}%`,
              width: `${block.w}%`,
              height: `${block.h}%`,
              backgroundColor: block.color,
            }"
            :title="`${block.name} — ${formatBytes(block.bytes)} (${block.percent}%)`"
            @click="block.clickable && analyze(selectedRootId, block.relPath)"
          >
            <div v-if="block.w >= 9 && block.h >= 16" class="min-w-0">
              <div class="flex items-center gap-1 truncate text-[11.5px] font-semibold drop-shadow-xs">
                <Folder v-if="block.isDir" class="h-3.5 w-3.5 shrink-0 opacity-90" />
                <span class="truncate">{{ block.name }}</span>
              </div>
              <div v-if="block.h >= 24" class="mt-0.5 truncate text-[10.5px] tabular-nums text-white/90">
                {{ formatBytes(block.bytes) }} ({{ block.percent }}%)
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- Subfolder & Direct Items Breakdown Table -->
      <div class="overflow-hidden rounded-[6px] border border-[#dce2ea] bg-white shadow-xs">
        <div class="flex items-center justify-between border-b border-[#e2e8f0] bg-[#f8fafc] px-4 py-2.5">
          <div class="text-[12.5px] font-semibold text-[#1e293b]">
            하위 폴더 및 항목별 점유율 ({{ usage.children.length }}개)
          </div>
          <button
            v-if="usage.children.length > 25"
            type="button"
            class="cursor-pointer text-[11px] font-medium text-[#0572ec] hover:underline"
            @click="showAllChildren = !showAllChildren"
          >
            {{ showAllChildren ? '상위 25개만 보기' : `전체 ${usage.children.length}개 보기` }}
          </button>
        </div>

        <div v-if="visibleChildren.length === 0" class="py-10 text-center text-[#94a3b8]">
          표시할 하위 항목이 없습니다.
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full border-collapse text-left text-[12px]">
            <thead class="border-b border-[#e2e8f0] bg-[#f8fafc] text-[11px] text-[#64748b]">
              <tr>
                <th class="px-3.5 py-2 font-medium">이름</th>
                <th class="w-44 px-3 py-2 font-medium">점유율</th>
                <th class="w-28 px-3 py-2 text-right font-medium">크기</th>
                <th class="hidden w-28 px-3 py-2 text-right font-medium sm:table-cell">파일 수</th>
                <th class="w-20 px-3 py-2 text-right font-medium">작업</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#f1f5f9]">
              <tr
                v-for="child in visibleChildren"
                :key="child.relPath"
                class="transition-colors hover:bg-[#f6f9fc]"
                :class="child.isDir ? 'cursor-pointer' : ''"
                @click="openChild(child)"
              >
                <td class="max-w-[260px] px-3.5 py-2">
                  <div class="flex items-center gap-2">
                    <Folder v-if="child.isDir" class="h-4 w-4 shrink-0 fill-[#ffd266] text-[#f5a623]" />
                    <Film v-else-if="child.kind === 'video'" class="h-4 w-4 shrink-0 text-[#e11d48]" />
                    <Image v-else-if="child.kind === 'image'" class="h-4 w-4 shrink-0 text-[#0284c7]" />
                    <Music v-else-if="child.kind === 'audio'" class="h-4 w-4 shrink-0 text-[#16a374]" />
                    <FolderArchive v-else-if="child.kind === 'archive'" class="h-4 w-4 shrink-0 text-[#7c3aed]" />
                    <FileText v-else class="h-4 w-4 shrink-0 text-[#64748b]" />
                    <span
                      class="truncate font-medium"
                      :class="child.isDir ? 'text-[#0f172a] hover:text-[#0572ec]' : 'text-[#334155]'"
                      :title="child.name"
                    >
                      {{ child.name }}
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2">
                  <div class="flex items-center gap-2">
                    <div class="h-2 flex-1 overflow-hidden rounded-full bg-[#e2e8f0]">
                      <div
                        class="h-full rounded-full"
                        :style="{
                          width: `${Math.min(100, Math.max(child.percent, child.bytes > 0 ? 1 : 0))}%`,
                          backgroundColor: child.isDir ? '#0572ec' : kindColor(child.kind),
                        }"
                      />
                    </div>
                    <span class="w-11 text-right text-[11px] tabular-nums text-[#475569]">
                      {{ child.percent.toFixed(1) }}%
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2 text-right font-mono font-medium whitespace-nowrap text-[#1e293b]">
                  {{ formatBytes(child.bytes) }}
                </td>
                <td class="hidden px-3 py-2 text-right tabular-nums text-[#64748b] sm:table-cell">
                  {{ child.isDir ? `${child.fileCount.toLocaleString()}개` : '-' }}
                </td>
                <td class="px-3 py-2 text-right" @click.stop>
                  <button
                    type="button"
                    class="inline-flex cursor-pointer items-center gap-1 rounded px-2 py-0.5 text-[11px] text-[#0572ec] hover:bg-[#e7f3ff]"
                    title="File Station에서 열기"
                    @click="openInFileStation(child.isDir ? child.relPath : currentRelPath)"
                  >
                    <ExternalLink class="h-3 w-3" />
                    <span>열기</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Top-N Largest Files Table -->
      <div class="overflow-hidden rounded-[6px] border border-[#dce2ea] bg-white shadow-xs">
        <div class="flex items-center justify-between border-b border-[#e2e8f0] bg-[#f8fafc] px-4 py-2.5">
          <div class="text-[12.5px] font-semibold text-[#1e293b]">
            대용량 파일 Top {{ usage.largestFiles.length }}
          </div>
          <span class="text-[11px] text-[#64748b]">하위 폴더 전체 기준</span>
        </div>

        <div v-if="usage.largestFiles.length === 0" class="py-10 text-center text-[#94a3b8]">
          집계된 파일이 없습니다.
        </div>

        <div v-else class="overflow-x-auto">
          <table class="w-full border-collapse text-left text-[12px]">
            <thead class="border-b border-[#e2e8f0] bg-[#f8fafc] text-[11px] text-[#64748b]">
              <tr>
                <th class="w-10 px-3 py-2 text-center font-medium">#</th>
                <th class="px-3 py-2 font-medium">파일 / 위치</th>
                <th class="hidden w-24 px-3 py-2 font-medium md:table-cell">유형</th>
                <th class="w-28 px-3 py-2 text-right font-medium">크기</th>
                <th class="hidden w-36 px-3 py-2 text-right font-medium lg:table-cell">수정한 날짜</th>
                <th class="w-24 px-3 py-2 text-right font-medium">위치</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#f1f5f9]">
              <tr
                v-for="(file, idx) in usage.largestFiles"
                :key="file.relPath"
                class="hover:bg-[#f6f9fc]"
              >
                <td class="px-3 py-2 text-center font-mono text-[11px] text-[#94a3b8]">
                  {{ idx + 1 }}
                </td>
                <td class="max-w-[300px] px-3 py-2">
                  <div class="truncate font-medium text-[#1e293b]" :title="file.name">
                    {{ file.name }}
                  </div>
                  <div class="truncate font-mono text-[10.5px] text-[#64748b]" :title="file.parentRel || '/'">
                    /{{ selectedRootName }}{{ file.parentRel ? `/${file.parentRel}` : '' }}
                  </div>
                </td>
                <td class="hidden px-3 py-2 md:table-cell">
                  <span
                    class="inline-flex items-center rounded px-1.5 py-0.5 text-[10.5px] font-medium text-white"
                    :style="{ backgroundColor: kindColor(file.kind) }"
                  >
                    {{ kindLabel(file.kind) }}
                  </span>
                </td>
                <td class="px-3 py-2 text-right font-mono font-semibold whitespace-nowrap text-[#0f172a]">
                  {{ formatBytes(file.bytes) }}
                </td>
                <td class="hidden px-3 py-2 text-right tabular-nums text-[#64748b] lg:table-cell">
                  {{ formatDateTime(file.modTime) }}
                </td>
                <td class="px-3 py-2 text-right">
                  <button
                    type="button"
                    class="inline-flex cursor-pointer items-center gap-1 rounded px-2 py-0.5 text-[11px] text-[#0572ec] hover:bg-[#e7f3ff]"
                    @click="openInFileStation(file.parentRel)"
                  >
                    <FolderOpen class="h-3 w-3" />
                    <span>폴더 열기</span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>
