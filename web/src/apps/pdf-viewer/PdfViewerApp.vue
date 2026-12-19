<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ChevronLeft, ChevronRight, Download, ExternalLink, Eye, FileText, RefreshCw } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useDesktopStore } from '../../stores/desktop'
import { useUiStore } from '../../stores/ui'
import type { FileEntry } from '../../types/api'

const props = defineProps<{
  readonly windowId: string
  readonly rootId: string
  readonly relPath: string
  readonly fileName: string
}>()

const desktopStore = useDesktopStore()
const uiStore = useUiStore()

const currentRelPath = ref(props.relPath)
const currentFileName = ref(props.fileName)
const siblings = ref<readonly FileEntry[]>([])
const reloadNonce = ref(0)
const forceMobileInline = ref(false)

function parentDirectoryOf(relPath: string): string {
  const idx = relPath.lastIndexOf('/')
  return idx > 0 ? relPath.slice(0, idx) : ''
}

const rawPdfUrl = computed(() => {
  const base = api.rawFileUrl({ rootId: props.rootId, relPath: currentRelPath.value })
  const sep = base.includes('?') ? '&' : '?'
  return `${base}${sep}v=${reloadNonce.value}`
})

const downloadPdfUrl = computed(() =>
  api.downloadUrl({ rootId: props.rootId, relPath: currentRelPath.value }),
)

const currentIndex = computed(() =>
  siblings.value.findIndex((item) => item.relPath === currentRelPath.value),
)

const prevPdf = computed<FileEntry | null>(() => {
  const idx = currentIndex.value
  return idx > 0 ? (siblings.value[idx - 1] ?? null) : null
})

const nextPdf = computed<FileEntry | null>(() => {
  const idx = currentIndex.value
  return idx >= 0 && idx < siblings.value.length - 1 ? (siblings.value[idx + 1] ?? null) : null
})

function switchTo(entry: FileEntry): void {
  currentRelPath.value = entry.relPath
  currentFileName.value = entry.name
  forceMobileInline.value = false
  desktopStore.setWindowTitle({ windowId: props.windowId, title: `PDF 뷰어 - ${entry.name}` })
}

function handleReload(): void {
  reloadNonce.value += 1
}

async function loadSiblings(): Promise<void> {
  try {
    const res = await api.listFiles({
      rootId: props.rootId,
      relPath: parentDirectoryOf(props.relPath),
    })
    siblings.value = res.entries
      .filter((e) => !e.isDir && e.name.toLowerCase().endsWith('.pdf'))
      .slice()
      .sort((a, b) => a.name.localeCompare(b.name, 'ko', { numeric: true, sensitivity: 'base' }))
  } catch {
    siblings.value = []
  }
}

onMounted(() => {
  void loadSiblings()
})
</script>

<template>
  <div class="flex h-full w-full flex-col bg-[#525659] text-[12px]">
    <!-- Top DSM Toolbar -->
    <div class="flex shrink-0 items-center justify-between gap-2 border-b border-[#d5dce4] bg-[#f8fafc] px-3 py-1.5 text-[#334155]">
      <div class="flex min-w-0 items-center gap-2">
        <FileText class="h-4 w-4 shrink-0 text-[#dc2626]" />
        <span class="truncate font-semibold text-[#1e293b]" :title="currentFileName">
          {{ currentFileName }}
        </span>
        <span
          v-if="siblings.length > 1 && currentIndex >= 0"
          class="shrink-0 rounded bg-[#e2e8f0] px-1.5 py-0.5 font-mono text-[10.5px] text-[#475569]"
        >
          {{ currentIndex + 1 }} / {{ siblings.length }}
        </span>
      </div>

      <div class="flex shrink-0 items-center gap-1.5">
        <div v-if="siblings.length > 1" class="inline-flex items-center gap-0.5">
          <button
            type="button"
            class="dsm-btn !px-2"
            :disabled="!prevPdf"
            title="이전 PDF"
            @click="prevPdf && switchTo(prevPdf)"
          >
            <ChevronLeft class="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            class="dsm-btn !px-2"
            :disabled="!nextPdf"
            title="다음 PDF"
            @click="nextPdf && switchTo(nextPdf)"
          >
            <ChevronRight class="h-3.5 w-3.5" />
          </button>
        </div>

        <button type="button" class="dsm-btn !px-2" title="새로고침" @click="handleReload">
          <RefreshCw class="h-3.5 w-3.5" />
        </button>

        <a
          :href="rawPdfUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="dsm-btn"
          title="새 탭에서 열기"
        >
          <ExternalLink class="h-3.5 w-3.5" />
          <span>새 탭</span>
        </a>

        <a :href="downloadPdfUrl" class="dsm-btn dsm-btn-primary">
          <Download class="h-3.5 w-3.5" />
          <span>다운로드</span>
        </a>
      </div>
    </div>

    <!-- Mobile-friendly PDF Fallback / Desktop Embedded PDF Viewport -->
    <div
      v-if="uiStore.isMobileLayout && !forceMobileInline"
      class="flex min-h-0 flex-1 flex-col items-center justify-center bg-[#f1f5f9] p-6 text-center text-[#1e293b]"
    >
      <div class="flex w-full max-w-sm flex-col items-center rounded-2xl border border-[#dce2ea] bg-white p-6 shadow-sm">
        <div class="mb-3 flex h-14 w-14 items-center justify-center rounded-2xl bg-[#fee2e2] text-[#dc2626]">
          <FileText class="h-7 w-7" />
        </div>
        <h3 class="w-full truncate text-[15px] font-semibold text-[#0f172a]" :title="currentFileName">
          {{ currentFileName }}
        </h3>
        <p class="mt-1.5 text-[12px] leading-relaxed text-[#64748b]">
          모바일 브라우저는 내장 프레임에서 PDF 첫 페이지만 표시되는 경우가 많아, 브라우저 기본 PDF 뷰어로 여는 것을 권장합니다.
        </p>

        <div class="mt-5 flex w-full flex-col gap-2">
          <a
            :href="rawPdfUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="dsm-btn dsm-btn-primary !h-10 w-full justify-center !text-[13px] no-underline"
          >
            <ExternalLink class="h-4 w-4" />
            <span>브라우저 뷰어로 PDF 열기</span>
          </a>
          <a
            :href="downloadPdfUrl"
            class="dsm-btn !h-10 w-full justify-center !text-[13px] no-underline"
          >
            <Download class="h-4 w-4" />
            <span>기기에 다운로드</span>
          </a>
          <button
            type="button"
            class="mt-1 inline-flex cursor-pointer items-center justify-center gap-1.5 py-1.5 text-[12px] text-[#64748b] hover:text-[#0f172a]"
            @click="forceMobileInline = true"
          >
            <Eye class="h-3.5 w-3.5" />
            <span>화면 내 미리보기 시도</span>
          </button>
        </div>
      </div>
    </div>

    <div v-else class="relative min-h-0 flex-1 bg-[#525659]">
      <iframe
        :key="`${currentRelPath}:${reloadNonce}`"
        :src="rawPdfUrl"
        :title="currentFileName"
        class="h-full w-full border-0 bg-[#525659]"
      />
    </div>
  </div>
</template>
