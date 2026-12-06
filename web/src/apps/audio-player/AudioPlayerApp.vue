<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  Download,
  Music,
  Pause,
  Play,
  Repeat,
  SkipBack,
  SkipForward,
  Volume2,
  VolumeX,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import { useDesktopStore } from '../../stores/desktop'
import type { FileEntry } from '../../types/api'
import { formatDuration } from '../../utils/format'

const props = defineProps<{
  readonly windowId: string
  readonly rootId: string
  readonly relPath: string
  readonly fileName: string
}>()

const desktopStore = useDesktopStore()

const audioRef = ref<HTMLAudioElement | null>(null)
const currentRelPath = ref(props.relPath)
const currentFileName = ref(props.fileName)
const playlist = ref<readonly FileEntry[]>([])
const isPlaying = ref(false)
const currentTime = ref(0)
const duration = ref(0)
const volume = ref(1)
const isMuted = ref(false)
const loopOne = ref(false)

function parentDirectoryOf(relPath: string): string {
  const idx = relPath.lastIndexOf('/')
  return idx > 0 ? relPath.slice(0, idx) : ''
}

const audioUrl = computed(() =>
  api.rawFileUrl({ rootId: props.rootId, relPath: currentRelPath.value }),
)

const downloadUrl = computed(() =>
  api.downloadUrl({ rootId: props.rootId, relPath: currentRelPath.value }),
)

const currentIndex = computed(() =>
  playlist.value.findIndex((item) => item.relPath === currentRelPath.value),
)

const prevTrack = computed<FileEntry | null>(() => {
  const idx = currentIndex.value
  return idx > 0 ? (playlist.value[idx - 1] ?? null) : null
})

const nextTrack = computed<FileEntry | null>(() => {
  const idx = currentIndex.value
  return idx >= 0 && idx < playlist.value.length - 1 ? (playlist.value[idx + 1] ?? null) : null
})

function selectTrack(entry: FileEntry): void {
  currentRelPath.value = entry.relPath
  currentFileName.value = entry.name
  currentTime.value = 0
  duration.value = 0
  desktopStore.setWindowTitle({ windowId: props.windowId, title: `오디오 플레이어 - ${entry.name}` })
  const el = audioRef.value
  if (el) {
    el.src = api.rawFileUrl({ rootId: props.rootId, relPath: entry.relPath })
    void el.play().catch(() => undefined)
  }
}

function togglePlay(): void {
  const el = audioRef.value
  if (!el) return
  if (el.paused) {
    void el.play().catch(() => undefined)
  } else {
    el.pause()
  }
}

function handleSeekInput(ev: Event): void {
  const el = audioRef.value
  if (!el || !(ev.target instanceof HTMLInputElement)) return
  const target = Number(ev.target.value)
  if (Number.isFinite(target)) {
    el.currentTime = target
    currentTime.value = target
  }
}

function handleVolumeInput(ev: Event): void {
  const el = audioRef.value
  if (!el || !(ev.target instanceof HTMLInputElement)) return
  const next = Math.min(1, Math.max(0, Number(ev.target.value)))
  volume.value = next
  isMuted.value = next === 0
  el.volume = next
  el.muted = next === 0
}

function toggleMute(): void {
  const el = audioRef.value
  if (!el) return
  isMuted.value = !isMuted.value
  el.muted = isMuted.value
}

function handleEnded(): void {
  if (loopOne.value && audioRef.value) {
    audioRef.value.currentTime = 0
    void audioRef.value.play().catch(() => undefined)
    return
  }
  if (nextTrack.value) {
    selectTrack(nextTrack.value)
  } else {
    isPlaying.value = false
  }
}

function handleKeydown(ev: KeyboardEvent): void {
  if (desktopStore.activeWindowId !== props.windowId) return
  if (ev.target instanceof HTMLElement && ['INPUT', 'TEXTAREA', 'SELECT'].includes(ev.target.tagName)) return
  if (ev.key === ' ') {
    ev.preventDefault()
    togglePlay()
  }
}

async function loadPlaylist(): Promise<void> {
  try {
    const res = await api.listFiles({
      rootId: props.rootId,
      relPath: parentDirectoryOf(props.relPath),
    })
    playlist.value = res.entries
      .filter((e) => !e.isDir && e.kind === 'audio')
      .slice()
      .sort((a, b) => a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' }))
  } catch {
    playlist.value = []
  }
}

onMounted(() => {
  void loadPlaylist()
  window.addEventListener('keydown', handleKeydown)
  if (audioRef.value) {
    audioRef.value.src = audioUrl.value
    void audioRef.value.play().catch(() => undefined)
  }
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
  if (audioRef.value) {
    audioRef.value.pause()
  }
})
</script>

<template>
  <div class="flex h-full w-full flex-col bg-[#f8fafc] text-[12px] text-[#334155]">
    <audio
      ref="audioRef"
      preload="metadata"
      @play="isPlaying = true"
      @pause="isPlaying = false"
      @loadedmetadata="duration = audioRef?.duration || 0"
      @timeupdate="currentTime = audioRef?.currentTime || 0"
      @ended="handleEnded"
    />

    <!-- Now Playing Card -->
    <div class="shrink-0 bg-gradient-to-br from-[#1e293b] to-[#0f172a] p-5 text-white">
      <div class="flex items-center gap-4">
        <div
          class="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-[#10b981] to-[#059669] shadow-lg"
        >
          <Music class="h-7 w-7 text-white" />
        </div>
        <div class="min-w-0 flex-1">
          <div class="truncate text-[14px] font-semibold text-white" :title="currentFileName">
            {{ currentFileName }}
          </div>
          <div class="mt-0.5 text-[11px] text-slate-300">
            {{ playlist.length > 1 && currentIndex >= 0 ? `트랙 ${currentIndex + 1} / ${playlist.length}` : '오디오 재생' }}
          </div>
        </div>
        <a
          :href="downloadUrl"
          class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-white/10 text-white hover:bg-white/20"
          title="다운로드"
        >
          <Download class="h-4 w-4" />
        </a>
      </div>

      <!-- Seek bar -->
      <div class="mt-4">
        <input
          type="range"
          min="0"
          :max="duration || 0"
          step="0.2"
          :value="currentTime"
          class="h-1.5 w-full cursor-pointer accent-[#10b981]"
          @input="handleSeekInput"
        />
        <div class="mt-1 flex justify-between font-mono text-[10.5px] tabular-nums text-slate-300">
          <span>{{ formatDuration(currentTime) }}</span>
          <span>{{ formatDuration(duration) }}</span>
        </div>
      </div>

      <!-- Controls -->
      <div class="mt-3 flex items-center justify-between gap-3">
        <div class="flex items-center gap-1.5">
          <button
            type="button"
            class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-full text-white/80 hover:bg-white/10 disabled:opacity-30"
            :disabled="!prevTrack"
            title="이전 트랙"
            @click="prevTrack && selectTrack(prevTrack)"
          >
            <SkipBack class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="flex h-10 w-10 cursor-pointer items-center justify-center rounded-full bg-[#10b981] text-white shadow hover:bg-[#059669]"
            :title="isPlaying ? '일시정지 (Space)' : '재생 (Space)'"
            @click="togglePlay"
          >
            <Pause v-if="isPlaying" class="h-5 w-5" />
            <Play v-else class="ml-0.5 h-5 w-5" />
          </button>
          <button
            type="button"
            class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-full text-white/80 hover:bg-white/10 disabled:opacity-30"
            :disabled="!nextTrack"
            title="다음 트랙"
            @click="nextTrack && selectTrack(nextTrack)"
          >
            <SkipForward class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-full transition"
            :class="loopOne ? 'bg-[#10b981]/30 text-[#34d399]' : 'text-white/60 hover:bg-white/10'"
            title="한 곡 반복"
            @click="loopOne = !loopOne"
          >
            <Repeat class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="flex items-center gap-1.5">
          <button
            type="button"
            class="flex h-7 w-7 cursor-pointer items-center justify-center rounded hover:bg-white/10"
            @click="toggleMute"
          >
            <VolumeX v-if="isMuted || volume === 0" class="h-4 w-4 text-slate-300" />
            <Volume2 v-else class="h-4 w-4 text-slate-200" />
          </button>
          <input
            type="range"
            min="0"
            max="1"
            step="0.05"
            :value="isMuted ? 0 : volume"
            class="h-1 w-20 cursor-pointer accent-[#10b981]"
            @input="handleVolumeInput"
          />
        </div>
      </div>
    </div>

    <!-- Folder Playlist -->
    <div class="min-h-0 flex-1 overflow-y-auto p-2">
      <div class="px-2 py-1 text-[11px] font-semibold text-slate-500">
        폴더 재생목록 ({{ playlist.length }})
      </div>
      <div class="mt-1 space-y-0.5">
        <button
          v-for="(item, idx) in playlist"
          :key="item.relPath"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2 rounded-[4px] px-2.5 py-2 text-left transition"
          :class="
            item.relPath === currentRelPath
              ? 'bg-emerald-50 font-semibold text-emerald-700'
              : 'text-slate-700 hover:bg-slate-200/60'
          "
          @click="selectTrack(item)"
        >
          <span class="w-5 shrink-0 text-right font-mono text-[10.5px] text-slate-400">
            {{ idx + 1 }}
          </span>
          <span class="min-w-0 flex-1 truncate">{{ item.name }}</span>
        </button>
      </div>
    </div>
  </div>
</template>
