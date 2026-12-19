<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  ChevronLeft,
  ChevronRight,
  Download,
  Maximize2,
  Minimize2,
  Pause,
  Play,
  RotateCw,
  ZoomIn,
  ZoomOut,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useDesktopStore } from '../../stores/desktop'
import type { FileEntry } from '../../types/api'
import { formatBytes } from '../../utils/format'

const props = defineProps<{
  readonly windowId: string
  readonly rootId: string
  readonly relPath: string
  readonly fileName: string
}>()

const desktopStore = useDesktopStore()

const stageRef = ref<HTMLDivElement | null>(null)
const filmstripRef = ref<HTMLDivElement | null>(null)
const currentRelPath = ref(props.relPath)
const currentFileName = ref(props.fileName)
const siblings = ref<readonly FileEntry[]>([])
const loading = ref(true)
const loadError = ref('')

const naturalWidth = ref(0)
const naturalHeight = ref(0)
const zoomMode = ref<'fit' | 'custom'>('fit')
const zoomScale = ref(1)
const rotationDeg = ref(0)
const panX = ref(0)
const panY = ref(0)
const isPanning = ref(false)
const isFullscreen = ref(false)
const slideshowPlaying = ref(false)

let panStartX = 0
let panStartY = 0
let panOriginX = 0
let panOriginY = 0
let touchStartX = 0
let touchStartY = 0
let touchTracking = false
let slideshowTimer: ReturnType<typeof setInterval> | null = null
const preloadedUrls = new Set<string>()

function parentDirectoryOf(relPath: string): string {
  const idx = relPath.lastIndexOf('/')
  return idx === -1 ? '' : relPath.slice(0, idx)
}

const currentIndex = computed(() =>
  siblings.value.findIndex((item) => item.relPath === currentRelPath.value),
)

const currentEntry = computed<FileEntry | null>(() => {
  const idx = currentIndex.value
  return idx >= 0 ? (siblings.value[idx] ?? null) : null
})

const imageUrl = computed(() =>
  api.rawFileUrl({ rootId: props.rootId, relPath: currentRelPath.value }),
)

const hasPrev = computed(() => currentIndex.value > 0)
const hasNext = computed(() => currentIndex.value >= 0 && currentIndex.value < siblings.value.length - 1)

const zoomPercentLabel = computed(() => {
  if (zoomMode.value === 'fit') return '맞춤'
  return `${Math.round(zoomScale.value * 100)}%`
})

const imageTransformStyle = computed<Record<string, string>>(() => {
  if (zoomMode.value === 'fit') {
    return {
      transform: `rotate(${rotationDeg.value}deg)`,
    }
  }
  return {
    transform: `translate(${panX.value}px, ${panY.value}px) scale(${zoomScale.value}) rotate(${rotationDeg.value}deg)`,
  }
})

function resetView(): void {
  zoomMode.value = 'fit'
  zoomScale.value = 1
  rotationDeg.value = 0
  panX.value = 0
  panY.value = 0
}

function stopSlideshow(): void {
  slideshowPlaying.value = false
  if (slideshowTimer) {
    clearInterval(slideshowTimer)
    slideshowTimer = null
  }
}

function toggleSlideshow(): void {
  if (siblings.value.length <= 1) return
  if (slideshowPlaying.value) {
    stopSlideshow()
    return
  }
  slideshowPlaying.value = true
  slideshowTimer = setInterval(() => {
    if (siblings.value.length <= 1) {
      stopSlideshow()
      return
    }
    const nextIdx = (currentIndex.value + 1) % siblings.value.length
    const target = siblings.value[nextIdx]
    if (target) selectImage(target, true)
  }, 3000)
}

function preloadAdjacentImages(): void {
  const idx = currentIndex.value
  if (idx < 0) return
  const candidates = [siblings.value[idx - 1], siblings.value[idx + 1]]
  for (const item of candidates) {
    if (!item) continue
    const url = api.rawFileUrl({ rootId: props.rootId, relPath: item.relPath })
    if (preloadedUrls.has(url)) continue
    preloadedUrls.add(url)
    const img = new window.Image()
    img.src = url
  }
}

function scrollActiveThumbIntoView(): void {
  void nextTick(() => {
    const strip = filmstripRef.value
    if (!strip) return
    const activeEl = strip.querySelector<HTMLElement>('[data-active-thumb="true"]')
    activeEl?.scrollIntoView({ behavior: 'smooth', inline: 'center', block: 'nearest' })
  })
}

watch(currentIndex, () => {
  preloadAdjacentImages()
  scrollActiveThumbIntoView()
})

function selectImage(entry: FileEntry, fromSlideshow = false): void {
  if (!fromSlideshow && slideshowPlaying.value) {
    stopSlideshow()
  }
  currentRelPath.value = entry.relPath
  currentFileName.value = entry.name
  loading.value = true
  loadError.value = ''
  naturalWidth.value = 0
  naturalHeight.value = 0
  resetView()
  desktopStore.setWindowTitle({
    windowId: props.windowId,
    title: `이미지 뷰어 - ${entry.name}`,
  })
}

function goPrev(): void {
  if (!hasPrev.value) return
  const target = siblings.value[currentIndex.value - 1]
  if (target) selectImage(target)
}

function goNext(): void {
  if (!hasNext.value) return
  const target = siblings.value[currentIndex.value + 1]
  if (target) selectImage(target)
}

function zoomBy(factor: number): void {
  const base = zoomMode.value === 'fit' ? 1 : zoomScale.value
  const next = Math.min(5, Math.max(0.25, Math.round(base * factor * 100) / 100))
  zoomMode.value = 'custom'
  zoomScale.value = next
  if (next <= 1) {
    panX.value = 0
    panY.value = 0
  }
}

function setActualSize(): void {
  zoomMode.value = 'custom'
  zoomScale.value = 1
  panX.value = 0
  panY.value = 0
}

function rotateClockwise(): void {
  rotationDeg.value = (rotationDeg.value + 90) % 360
}

function handleWheel(ev: WheelEvent): void {
  ev.preventDefault()
  zoomBy(ev.deltaY < 0 ? 1.15 : 1 / 1.15)
}

function handlePointerDown(ev: PointerEvent): void {
  if (ev.button !== 0 || zoomMode.value !== 'custom') return
  ev.preventDefault()
  isPanning.value = true
  panStartX = ev.clientX
  panStartY = ev.clientY
  panOriginX = panX.value
  panOriginY = panY.value
  window.addEventListener('pointermove', handlePointerMove)
  window.addEventListener('pointerup', handlePointerUp)
}

function handlePointerMove(ev: PointerEvent): void {
  if (!isPanning.value) return
  panX.value = panOriginX + (ev.clientX - panStartX)
  panY.value = panOriginY + (ev.clientY - panStartY)
}

function handlePointerUp(): void {
  isPanning.value = false
  window.removeEventListener('pointermove', handlePointerMove)
  window.removeEventListener('pointerup', handlePointerUp)
}

function handleTouchStart(ev: TouchEvent): void {
  if (ev.touches.length !== 1 || zoomMode.value !== 'fit') {
    touchTracking = false
    return
  }
  const touch = ev.touches[0]
  if (!touch) return
  touchStartX = touch.clientX
  touchStartY = touch.clientY
  touchTracking = true
}

function handleTouchEnd(ev: TouchEvent): void {
  if (!touchTracking || zoomMode.value !== 'fit') {
    touchTracking = false
    return
  }
  touchTracking = false
  const touch = ev.changedTouches[0]
  if (!touch) return
  const dx = touch.clientX - touchStartX
  const dy = touch.clientY - touchStartY
  if (Math.abs(dx) >= 48 && Math.abs(dx) > Math.abs(dy) * 1.2) {
    if (dx < 0) {
      goNext()
    } else {
      goPrev()
    }
  }
}

function handleImgLoad(ev: Event): void {
  loading.value = false
  loadError.value = ''
  if (ev.target instanceof HTMLImageElement) {
    naturalWidth.value = ev.target.naturalWidth
    naturalHeight.value = ev.target.naturalHeight
  }
}

function handleImgError(): void {
  loading.value = false
  loadError.value = '이미지를 불러올 수 없습니다.'
}

function downloadCurrent(): void {
  window.open(
    api.downloadUrl({ rootId: props.rootId, relPath: currentRelPath.value }),
    '_blank',
  )
}

async function toggleFullscreen(): Promise<void> {
  const el = stageRef.value
  if (!el) return
  try {
    if (document.fullscreenElement === el) {
      await document.exitFullscreen()
    } else {
      await el.requestFullscreen()
    }
  } catch {
    return
  }
}

function handleFullscreenChange(): void {
  isFullscreen.value = stageRef.value !== null && document.fullscreenElement === stageRef.value
}

function handleKeyDown(ev: KeyboardEvent): void {
  const isActive = isFullscreen.value || desktopStore.activeWindowId === props.windowId
  if (!isActive || ev.metaKey || ev.ctrlKey || ev.altKey) return
  switch (ev.key) {
    case 'ArrowLeft':
      ev.preventDefault()
      goPrev()
      return
    case 'ArrowRight':
      ev.preventDefault()
      goNext()
      return
    case ' ':
      ev.preventDefault()
      toggleSlideshow()
      return
    case '+':
    case '=':
      ev.preventDefault()
      zoomBy(1.2)
      return
    case '-':
      ev.preventDefault()
      zoomBy(1 / 1.2)
      return
    case '0':
      ev.preventDefault()
      resetView()
      return
    case '1':
      ev.preventDefault()
      setActualSize()
      return
    case 'r':
    case 'R':
      ev.preventDefault()
      rotateClockwise()
      return
    case 'f':
    case 'F':
      ev.preventDefault()
      void toggleFullscreen()
      return
    default:
      return
  }
}

async function loadSiblingImages(): Promise<void> {
  try {
    const parentDir = parentDirectoryOf(props.relPath)
    const list = await api.listFiles({ rootId: props.rootId, relPath: parentDir })
    const showHidden =
      props.fileName.startsWith('.') ||
      (typeof window !== 'undefined' && window.localStorage.getItem('ps_file_station_show_hidden') === 'true')
    const imgs = list.entries
      .filter((entry) => !entry.isDir && entry.kind === 'image' && (showHidden || !entry.name.startsWith('.')))
      .slice()
      .sort((a, b) => a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' }))
    siblings.value = imgs
    preloadAdjacentImages()
    scrollActiveThumbIntoView()
  } catch {
    siblings.value = []
  }
}

onMounted(() => {
  void loadSiblingImages()
  window.addEventListener('keydown', handleKeyDown)
  document.addEventListener('fullscreenchange', handleFullscreenChange)
})

onUnmounted(() => {
  stopSlideshow()
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('pointermove', handlePointerMove)
  window.removeEventListener('pointerup', handlePointerUp)
  document.removeEventListener('fullscreenchange', handleFullscreenChange)
})
</script>

<template>
  <div ref="stageRef" class="flex h-full w-full flex-col bg-[#0f172a] text-[12px] text-slate-200 select-none">
    <div class="flex shrink-0 flex-nowrap items-center justify-between gap-2 overflow-x-auto border-b border-white/10 bg-[#1e293b] px-3 py-1.5">
      <div class="flex min-w-0 items-center gap-2">
        <span class="truncate font-medium text-white" :title="currentFileName">{{ currentFileName }}</span>
        <span
          v-if="siblings.length > 0 && currentIndex >= 0"
          class="shrink-0 whitespace-nowrap rounded-[3px] bg-white/10 px-1.5 py-0.5 font-mono text-[11px] tabular-nums text-slate-300"
        >
          {{ currentIndex + 1 }} / {{ siblings.length }}
        </span>
      </div>

      <div class="flex shrink-0 flex-nowrap items-center gap-1">
        <button
          v-if="siblings.length > 1"
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center gap-1 rounded-[4px] px-2 text-[11px] whitespace-nowrap transition-colors"
          :class="
            slideshowPlaying
              ? 'bg-[#0086e5] text-white hover:bg-[#0074c8]'
              : 'text-slate-200 hover:bg-white/10'
          "
          :title="slideshowPlaying ? '슬라이드쇼 정지 (Space)' : '슬라이드쇼 재생 (Space)'"
          @click="toggleSlideshow"
        >
          <Pause v-if="slideshowPlaying" class="h-3.5 w-3.5" />
          <Play v-else class="h-3.5 w-3.5" />
          <span class="hidden sm:inline">{{ slideshowPlaying ? '정지' : '슬라이드쇼' }}</span>
        </button>

        <button
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center rounded-[4px] px-2 text-slate-200 hover:bg-white/10"
          title="축소 (-)"
          @click="zoomBy(1 / 1.2)"
        >
          <ZoomOut class="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          class="flex h-7 min-w-[46px] cursor-pointer items-center justify-center rounded-[4px] px-1.5 font-mono text-[11px] tabular-nums text-slate-200 hover:bg-white/10"
          title="화면 맞춤 (0)"
          @click="resetView"
        >
          {{ zoomPercentLabel }}
        </button>

        <button
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center rounded-[4px] px-2 text-slate-200 hover:bg-white/10"
          title="확대 (+)"
          @click="zoomBy(1.2)"
        >
          <ZoomIn class="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center rounded-[4px] px-2 text-[11px] whitespace-nowrap text-slate-200 hover:bg-white/10"
          title="원본 크기 (1)"
          @click="setActualSize"
        >
          100%
        </button>

        <button
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center rounded-[4px] px-2 text-slate-200 hover:bg-white/10"
          title="90도 회전 (R)"
          @click="rotateClockwise"
        >
          <RotateCw class="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center rounded-[4px] px-2 text-slate-200 hover:bg-white/10"
          title="원본 다운로드"
          @click="downloadCurrent"
        >
          <Download class="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          class="flex h-7 cursor-pointer items-center justify-center rounded-[4px] px-2 text-slate-200 hover:bg-white/10"
          title="전체 화면 (F)"
          @click="toggleFullscreen"
        >
          <Minimize2 v-if="isFullscreen" class="h-3.5 w-3.5" />
          <Maximize2 v-else class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>

    <div
      class="relative flex min-h-0 flex-1 items-center justify-center overflow-hidden bg-[#0b1120]"
      :class="zoomMode === 'custom' ? (isPanning ? 'cursor-grabbing' : 'cursor-grab') : 'cursor-default'"
      @wheel="handleWheel"
      @pointerdown="handlePointerDown"
      @touchstart.passive="handleTouchStart"
      @touchend.passive="handleTouchEnd"
      @dblclick="zoomMode === 'fit' ? zoomBy(2) : resetView()"
    >
      <div v-if="loading" class="pointer-events-none absolute inset-0 z-10 flex items-center justify-center text-slate-400">
        이미지를 불러오는 중...
      </div>

      <div v-if="loadError" class="px-4 text-center text-rose-400">
        {{ loadError }}
      </div>

      <img
        v-show="!loadError"
        :key="currentRelPath"
        :src="imageUrl"
        :alt="currentFileName"
        draggable="false"
        class="transition-transform duration-75"
        :class="zoomMode === 'fit' ? 'max-h-full max-w-full object-contain' : 'max-h-none max-w-none'"
        :style="imageTransformStyle"
        @load="handleImgLoad"
        @error="handleImgError"
      />

      <button
        v-if="hasPrev"
        type="button"
        class="absolute left-3 top-1/2 z-20 flex h-10 w-10 -translate-y-1/2 cursor-pointer items-center justify-center rounded-full bg-black/55 text-white shadow-lg transition hover:bg-black/80"
        title="이전 이미지 (←)"
        @pointerdown.stop
        @click="goPrev"
      >
        <ChevronLeft class="h-5 w-5" />
      </button>

      <button
        v-if="hasNext"
        type="button"
        class="absolute right-3 top-1/2 z-20 flex h-10 w-10 -translate-y-1/2 cursor-pointer items-center justify-center rounded-full bg-black/55 text-white shadow-lg transition hover:bg-black/80"
        title="다음 이미지 (→)"
        @pointerdown.stop
        @click="goNext"
      >
        <ChevronRight class="h-5 w-5" />
      </button>
    </div>

    <div
      v-if="siblings.length > 1"
      ref="filmstripRef"
      class="flex h-14 shrink-0 items-center gap-1.5 overflow-x-auto border-t border-white/10 bg-[#141c2c] px-3 py-1.5"
    >
      <button
        v-for="item in siblings"
        :key="item.relPath"
        :data-active-thumb="item.relPath === currentRelPath ? 'true' : 'false'"
        type="button"
        class="h-10 w-14 shrink-0 cursor-pointer overflow-hidden rounded-[4px] border-2 transition"
        :class="
          item.relPath === currentRelPath
            ? 'border-[#38bdf8] opacity-100'
            : 'border-transparent opacity-55 hover:opacity-90'
        "
        :title="item.name"
        @click="selectImage(item)"
      >
        <img
          :src="api.mediaThumbnailUrl({ rootId: props.rootId, relPath: item.relPath })"
          :alt="item.name"
          loading="lazy"
          decoding="async"
          class="h-full w-full object-cover"
        />
      </button>
    </div>

    <div class="flex h-7 shrink-0 flex-nowrap items-center justify-between gap-3 overflow-x-auto border-t border-white/10 bg-[#1e293b] px-3 text-[11px] text-slate-300">
      <div class="flex shrink-0 items-center gap-3 whitespace-nowrap tabular-nums">
        <span v-if="naturalWidth > 0 && naturalHeight > 0">{{ naturalWidth }} × {{ naturalHeight }}</span>
        <span v-if="currentEntry">{{ formatBytes(currentEntry.size) }}</span>
      </div>
      <span class="shrink-0 whitespace-nowrap text-slate-400">←/→·스와이프 이동 · Space 슬라이드쇼 · 휠 확대 · R 회전</span>
    </div>
  </div>
</template>
