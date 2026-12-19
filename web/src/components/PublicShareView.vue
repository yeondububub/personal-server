<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  AlertCircle,
  ArrowLeft,
  ChevronRight,
  Download,
  ExternalLink,
  FileCode2,
  FileText,
  Film,
  Folder,
  FolderArchive,
  Image as ImageIcon,
  Lock,
  Music,
  X,
} from 'lucide-vue-next'
import { api } from '../api/client'
import type { FileEntry, FileKind, PublicShareState } from '../types/api'
import { formatBytes, formatDateTime } from '../utils/format'
import DsmAppIcon from './desktop/DsmAppIcon.vue'
import DsmWallpaper from './desktop/DsmWallpaper.vue'

const props = defineProps<{
  readonly token: string
}>()

type ViewState =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error'; readonly message: string }
  | { readonly kind: 'ready'; readonly share: PublicShareState }

const view = ref<ViewState>({ kind: 'loading' })
const passwordInput = ref('')
const unlockError = ref('')
const unlocking = ref(false)

// Folder share browsing state
const dirRelPath = ref('')
const dirEntries = ref<readonly FileEntry[]>([])
const dirLoading = ref(false)
const dirError = ref('')
const previewEntry = ref<FileEntry | null>(null)

const dirBreadcrumbs = computed(() => {
  if (!dirRelPath.value) return []
  const parts = dirRelPath.value.split('/').filter(Boolean)
  return parts.map((name, idx) => ({
    name,
    relPath: parts.slice(0, idx + 1).join('/'),
  }))
})

async function loadSharedDir(subPath: string): Promise<void> {
  dirLoading.value = true
  dirError.value = ''
  previewEntry.value = null
  try {
    const res = await api.listPublicShareDir({ token: props.token, path: subPath })
    dirRelPath.value = res.relPath
    dirEntries.value = res.entries
  } catch (err) {
    dirError.value = err instanceof Error ? err.message : '폴더 목록을 불러오지 못했습니다.'
    dirEntries.value = []
  } finally {
    dirLoading.value = false
  }
}

function goUpSharedDir(): void {
  if (!dirRelPath.value) return
  const idx = dirRelPath.value.lastIndexOf('/')
  const parent = idx > 0 ? dirRelPath.value.slice(0, idx) : ''
  void loadSharedDir(parent)
}

function handleSharedEntryClick(entry: FileEntry): void {
  if (entry.isDir) {
    void loadSharedDir(entry.relPath)
    return
  }
  if (
    entry.kind === 'image' ||
    entry.kind === 'video' ||
    entry.kind === 'audio' ||
    entry.name.toLowerCase().endsWith('.pdf')
  ) {
    previewEntry.value = entry
    return
  }
  if (view.value.kind === 'ready' && view.value.share.kind === 'unlocked' && view.value.share.allowDownload) {
    window.open(api.publicShareDownloadUrl(props.token, entry.relPath), '_blank')
  }
}

function iconForKind(kind: FileKind) {
  switch (kind) {
    case 'dir':
      return Folder
    case 'video':
      return Film
    case 'audio':
      return Music
    case 'image':
      return ImageIcon
    case 'code':
      return FileCode2
    case 'archive':
      return FolderArchive
    case 'file':
      return FileText
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}

async function loadShare(): Promise<void> {
  view.value = { kind: 'loading' }
  try {
    const share = await api.fetchPublicShare(props.token)
    view.value = { kind: 'ready', share }
    if (share.kind === 'unlocked' && share.isDir) {
      await loadSharedDir('')
    }
  } catch (err) {
    view.value = {
      kind: 'error',
      message: err instanceof Error ? err.message : '공유 링크를 불러올 수 없습니다.',
    }
  }
}

async function handleUnlock(): Promise<void> {
  if (!passwordInput.value) {
    unlockError.value = '비밀번호를 입력하세요.'
    return
  }
  unlocking.value = true
  unlockError.value = ''
  try {
    await api.unlockPublicShare({ token: props.token, password: passwordInput.value })
    passwordInput.value = ''
    await loadShare()
  } catch (err) {
    unlockError.value = err instanceof Error ? err.message : '비밀번호가 일치하지 않습니다.'
  } finally {
    unlocking.value = false
  }
}

onMounted(() => {
  void loadShare()
})
</script>

<template>
  <div class="relative flex min-h-full w-full items-center justify-center overflow-y-auto bg-[#0b3b6e] p-4 sm:p-6">
    <DsmWallpaper theme="ocean" />

    <div
      v-if="view.kind === 'loading'"
      class="relative z-10 rounded-[8px] border border-slate-200/80 bg-white px-6 py-4 text-[13px] text-slate-600 shadow-2xl"
    >
      공유 항목을 확인하는 중...
    </div>

    <div
      v-else-if="view.kind === 'error'"
      class="relative z-10 flex w-full max-w-md flex-col items-center gap-2.5 rounded-[8px] border border-slate-200/80 bg-white p-8 text-center text-slate-800 shadow-2xl"
    >
      <AlertCircle class="h-9 w-9 text-[#d92d4b]" />
      <h2 class="text-[15px] font-semibold text-[#1e293b]">공유 링크에 접근할 수 없습니다</h2>
      <p class="text-[12px] text-[#64748b]">{{ view.message }}</p>
    </div>

    <div
      v-else-if="view.share.kind === 'locked'"
      class="relative z-10 w-full max-w-sm rounded-[8px] border border-slate-200/80 bg-white p-6 text-slate-800 shadow-2xl"
    >
      <div class="mb-5 flex items-center gap-3">
        <div class="relative shrink-0">
          <DsmAppIcon app-id="file-station" size="md" />
          <span
            class="absolute -right-1 -bottom-1 flex h-4.5 w-4.5 items-center justify-center rounded-full border border-white bg-[#1e293b] text-white"
          >
            <Lock class="h-2.5 w-2.5" />
          </span>
        </div>
        <div class="min-w-0">
          <h2 class="text-[14px] font-semibold text-[#1e293b]">비밀번호로 보호된 공유 링크</h2>
          <p class="mt-0.5 text-[11.5px] text-[#64748b]">만료: {{ formatDateTime(view.share.expiresAt) }}</p>
        </div>
      </div>

      <form class="space-y-3" @submit.prevent="handleUnlock">
        <input
          v-model="passwordInput"
          type="password"
          placeholder="공유 비밀번호 입력"
          class="dsm-input !h-9 w-full !text-[13px]"
        />
        <p v-if="unlockError" class="text-[12px] font-medium text-[#c81e3a]">{{ unlockError }}</p>
        <button
          type="submit"
          :disabled="unlocking"
          class="dsm-btn dsm-btn-primary !h-9 w-full !text-[13px]"
        >
          {{ unlocking ? '확인 중...' : '잠금 해제' }}
        </button>
      </form>
    </div>

    <div
      v-else
      class="relative z-10 w-full max-w-4xl rounded-[8px] border border-slate-200/80 bg-white p-4 text-slate-800 shadow-2xl sm:p-6"
    >
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3 border-b border-[#dce2ea] pb-4">
        <div class="flex min-w-0 items-center gap-3">
          <DsmAppIcon :app-id="view.share.fileKind === 'video' ? 'video-player' : 'file-station'" size="md" />
          <div class="min-w-0">
            <h1 class="truncate text-[15px] font-semibold text-[#1e293b]">{{ view.share.name }}</h1>
            <p class="mt-0.5 text-[12px] text-[#64748b]">
              {{ view.share.isDir ? '공유 폴더' : formatBytes(view.share.size) }}
              · 만료 {{ formatDateTime(view.share.expiresAt) }}
            </p>
          </div>
        </div>

        <a
          v-if="view.share.allowDownload"
          :href="api.publicShareDownloadUrl(view.share.token, view.share.isDir ? dirRelPath || undefined : undefined)"
          class="dsm-btn dsm-btn-primary no-underline"
        >
          <Download class="h-3.5 w-3.5" />
          <span>{{ view.share.isDir ? '현재 폴더 ZIP 다운로드' : '다운로드' }}</span>
        </a>
      </div>

      <!-- Shared Folder Explorer -->
      <div v-if="view.share.isDir" class="space-y-3">
        <!-- Breadcrumb Bar -->
        <div class="flex items-center gap-1.5 overflow-x-auto rounded-[5px] border border-[#e2e8f0] bg-[#f8fafc] px-2.5 py-1.5 text-[12px]">
          <button
            v-if="dirRelPath"
            type="button"
            class="flex h-6 w-6 shrink-0 cursor-pointer items-center justify-center rounded bg-white text-[#475569] shadow-2xs hover:bg-[#e2e8f0]"
            title="상위 폴더"
            @click="goUpSharedDir"
          >
            <ArrowLeft class="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            class="shrink-0 cursor-pointer rounded px-1.5 py-0.5 font-semibold text-[#0086e5] hover:bg-[#e7f3ff]"
            @click="loadSharedDir('')"
          >
            {{ view.share.name }}
          </button>
          <template v-for="crumb in dirBreadcrumbs" :key="crumb.relPath">
            <ChevronRight class="h-3.5 w-3.5 shrink-0 text-[#94a3b8]" />
            <button
              type="button"
              class="shrink-0 cursor-pointer rounded px-1.5 py-0.5 text-[#334155] hover:bg-[#e2e8f0]"
              @click="loadSharedDir(crumb.relPath)"
            >
              {{ crumb.name }}
            </button>
          </template>
        </div>

        <!-- Inline Preview Panel for Selected File Inside Shared Folder -->
        <div
          v-if="previewEntry"
          class="overflow-hidden rounded-[6px] border border-[#cbd5e1] bg-[#0f172a] text-white"
        >
          <div class="flex items-center justify-between gap-2 border-b border-white/10 bg-[#1e293b] px-3 py-2 text-[12px]">
            <span class="truncate font-medium">{{ previewEntry.name }}</span>
            <div class="flex shrink-0 items-center gap-1.5">
              <a
                v-if="view.share.allowDownload"
                :href="api.publicShareDownloadUrl(view.share.token, previewEntry.relPath)"
                class="inline-flex h-7 items-center gap-1 rounded bg-[#0086e5] px-2.5 text-[11.5px] font-medium text-white no-underline hover:bg-[#0074c8]"
              >
                <Download class="h-3.5 w-3.5" />
                <span>저장</span>
              </a>
              <button
                type="button"
                class="flex h-7 w-7 cursor-pointer items-center justify-center rounded text-slate-300 hover:bg-white/10 hover:text-white"
                @click="previewEntry = null"
              >
                <X class="h-4 w-4" />
              </button>
            </div>
          </div>

          <div class="flex items-center justify-center bg-black p-2">
            <img
              v-if="previewEntry.kind === 'image'"
              :src="api.publicShareStreamUrl(view.share.token, previewEntry.relPath)"
              :alt="previewEntry.name"
              class="max-h-[60vh] max-w-full object-contain"
            />
            <video
              v-else-if="previewEntry.kind === 'video'"
              controls
              playsinline
              preload="metadata"
              class="aspect-video max-h-[60vh] w-full bg-black"
              :src="api.publicShareStreamUrl(view.share.token, previewEntry.relPath)"
              crossorigin="use-credentials"
            />
            <div v-else-if="previewEntry.kind === 'audio'" class="w-full p-4">
              <audio
                controls
                class="w-full"
                :src="api.publicShareStreamUrl(view.share.token, previewEntry.relPath)"
              />
            </div>
            <div v-else-if="previewEntry.name.toLowerCase().endsWith('.pdf')" class="flex w-full flex-col items-center gap-3 bg-[#1e293b] py-6 text-center">
              <p class="text-[12.5px] text-slate-200">PDF 문서는 새 탭에서 열면 모든 페이지를 안정적으로 볼 수 있습니다.</p>
              <a
                :href="api.publicShareStreamUrl(view.share.token, previewEntry.relPath)"
                target="_blank"
                rel="noopener noreferrer"
                class="dsm-btn dsm-btn-primary no-underline"
              >
                <ExternalLink class="h-3.5 w-3.5" />
                <span>새 탭에서 PDF 열기</span>
              </a>
            </div>
          </div>
        </div>

        <div v-if="dirError" class="rounded border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[12px] text-[#be123c]">
          {{ dirError }}
        </div>

        <div class="max-h-[55vh] overflow-y-auto rounded-[6px] border border-[#e2e8f0]">
          <div v-if="dirLoading" class="py-10 text-center text-[12.5px] text-[#64748b]">
            폴더 내용을 불러오는 중...
          </div>
          <div v-else-if="dirEntries.length === 0" class="py-10 text-center text-[12.5px] text-[#64748b]">
            이 폴더는 비어 있습니다.
          </div>
          <ul v-else class="divide-y divide-[#f1f5f9]">
            <li
              v-for="entry in dirEntries"
              :key="entry.relPath"
              class="flex cursor-pointer items-center justify-between gap-3 px-3 py-2.5 transition-colors hover:bg-[#f6f9fc]"
              @click="handleSharedEntryClick(entry)"
            >
              <div class="flex min-w-0 items-center gap-2.5">
                <component
                  :is="iconForKind(entry.kind)"
                  class="h-4.5 w-4.5 shrink-0"
                  :class="entry.isDir ? 'fill-[#ffd266] text-[#f5a623]' : 'text-[#64748b]'"
                />
                <div class="min-w-0">
                  <div class="truncate text-[13px] font-medium text-[#1e293b]">{{ entry.name }}</div>
                  <div class="text-[11px] text-[#64748b]">
                    {{ entry.isDir ? '폴더' : formatBytes(entry.size) }}
                    · {{ formatDateTime(entry.modTime) }}
                  </div>
                </div>
              </div>
              <a
                v-if="view.share.allowDownload"
                :href="api.publicShareDownloadUrl(view.share.token, entry.relPath)"
                class="dsm-btn !h-7 shrink-0 !px-2.5 !text-[11.5px] no-underline"
                title="다운로드"
                @click.stop
              >
                <Download class="h-3.5 w-3.5" />
                <span class="hidden sm:inline">{{ entry.isDir ? 'ZIP' : '저장' }}</span>
              </a>
            </li>
          </ul>
        </div>
      </div>

      <!-- Single File Share Preview -->
      <div v-else-if="view.share.fileKind === 'video'" class="overflow-hidden rounded-[4px] border border-[#dce2ea] bg-[#000000]">
        <video
          controls
          playsinline
          preload="metadata"
          class="aspect-video max-h-[70vh] w-full bg-[#000000]"
          :src="api.publicShareStreamUrl(view.share.token)"
          crossorigin="use-credentials"
        >
          <track
            v-for="(sub, idx) in view.share.subtitles"
            :key="sub.relPath"
            kind="subtitles"
            :label="sub.name"
            :srclang="'ko'"
            :src="api.publicShareSubtitleUrl({ token: view.share.token, relPath: sub.relPath })"
            :default="idx === 0"
          />
        </video>
      </div>

      <div
        v-else-if="view.share.fileKind === 'image'"
        class="flex items-center justify-center overflow-hidden rounded-[4px] border border-[#dce2ea] bg-[#0f172a] p-2"
      >
        <img
          :src="api.publicShareStreamUrl(view.share.token)"
          :alt="view.share.name"
          class="max-h-[70vh] max-w-full object-contain"
        />
      </div>

      <div
        v-else-if="view.share.fileKind === 'audio'"
        class="rounded-[4px] border border-[#e2e8f0] bg-[#f8fafc] p-6"
      >
        <audio controls class="w-full" :src="api.publicShareStreamUrl(view.share.token)" />
      </div>

      <div
        v-else
        class="rounded-[4px] border border-[#e2e8f0] bg-[#f8fafc] py-10 text-center text-[12.5px] text-[#64748b]"
      >
        상단의 다운로드 버튼을 눌러 파일을 저장하세요.
      </div>
    </div>

    <div class="pointer-events-none absolute bottom-4 left-6 z-10 select-none text-[11.5px] text-white/75">
      File Station 공유 · Personal NAS
    </div>
  </div>
</template>
