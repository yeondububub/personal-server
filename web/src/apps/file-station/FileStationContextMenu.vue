<script setup lang="ts">
import { ref } from 'vue'
import {
  ClipboardPaste,
  Copy,
  CornerUpRight,
  Download,
  FileCode2,
  FilePlus2,
  FolderInput,
  FolderOpen,
  FolderPlus,
  Info,
  PackageOpen,
  Pencil,
  RefreshCw,
  RotateCcw,
  Scissors,
  Share2,
  Trash2,
  Upload,
} from 'lucide-vue-next'
import type { FileEntry } from '../../types/api'
import { formatBytes } from '../../utils/format'
import { fileTypeLabel, type ContextMenuState } from './fileStationHelpers'

defineProps<{
  readonly menu: ContextMenuState
  readonly isMobile: boolean
  readonly selectedEntry: FileEntry | null
  readonly selectedCount: number
  readonly advSearchActive: boolean
  readonly canExtractSelected: boolean
  readonly isInRecycleBin: boolean
  readonly currentReadOnly: boolean
  readonly clipboardCount: number
}>()

const emit = defineEmits<{
  close: []
  openEntry: [entry: FileEntry]
  revealLocation: [entry: FileEntry]
  download: []
  openInEditor: []
  extractZip: []
  restore: []
  copy: []
  cut: []
  paste: []
  move: []
  share: []
  rename: []
  properties: []
  delete: []
  mkdir: []
  newFile: []
  upload: []
  refresh: []
}>()

const menuEl = ref<HTMLDivElement | null>(null)

defineExpose({
  menuEl,
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="menu.open && isMobile"
      class="fixed inset-0 z-[1200] bg-black/40"
      @click="emit('close')"
    />
    <div
      v-if="menu.open"
      ref="menuEl"
      :class="
        isMobile
          ? 'fixed inset-x-0 bottom-0 z-[1210] max-h-[78vh] overflow-y-auto rounded-t-2xl border-t border-[#c6ced9] bg-white py-2 pb-[calc(0.5rem+env(safe-area-inset-bottom))] text-[14px] text-[#1f2937] shadow-2xl [&_button]:px-4 [&_button]:py-2.5'
          : 'fixed z-[1210] max-h-[calc(100vh-16px)] w-48 overflow-y-auto rounded-[4px] border border-[#c6ced9] bg-white py-1 text-[12px] text-[#333f4d] shadow-[0_10px_28px_rgba(0,0,0,0.22)]'
      "
      :style="isMobile ? undefined : { left: `${menu.x}px`, top: `${menu.y}px` }"
      @click.stop
      @contextmenu.prevent
    >
      <div
        v-if="isMobile && menu.mode === 'entry' && selectedEntry"
        class="mb-1 border-b border-[#eef2f6] px-4 pt-1 pb-2.5"
      >
        <div class="truncate text-[13.5px] font-semibold text-[#1f2937]">{{ selectedEntry.name }}</div>
        <div class="text-[11.5px] text-[#64748b]">
          {{ selectedEntry.isDir ? '폴더' : `${formatBytes(selectedEntry.size)} · ${fileTypeLabel(selectedEntry)}` }}
        </div>
      </div>

      <template v-if="menu.mode === 'entry'">
        <button
          v-if="selectedEntry"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('openEntry', selectedEntry)"
        >
          <FolderOpen class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>열기</span>
        </button>

        <button
          v-if="advSearchActive && selectedEntry"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('revealLocation', selectedEntry)"
        >
          <CornerUpRight class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>파일 위치 열기</span>
        </button>

        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('download')"
        >
          <Download class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>{{ selectedCount > 1 ? `ZIP 다운로드 (${selectedCount})` : '다운로드' }}</span>
        </button>

        <button
          v-if="selectedEntry && !selectedEntry.isDir"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('openInEditor')"
        >
          <FileCode2 class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>텍스트 편집기로 열기</span>
        </button>

        <button
          v-if="canExtractSelected"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('extractZip')"
        >
          <PackageOpen class="h-3.5 w-3.5 text-[#7c3aed]" />
          <span>여기에 압축 풀기</span>
        </button>

        <button
          v-if="isInRecycleBin && !currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left text-[#15803d] hover:bg-[#f0fdf4]"
          @click="emit('restore')"
        >
          <RotateCcw class="h-3.5 w-3.5" />
          <span>복원</span>
        </button>

        <div class="my-1 border-t border-[#eef2f6]" />

        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('copy')"
        >
          <Copy class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>복사</span>
        </button>

        <button
          v-if="!currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('cut')"
        >
          <Scissors class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>잘라내기</span>
        </button>

        <button
          v-if="clipboardCount > 0 && !currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('paste')"
        >
          <ClipboardPaste class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>여기에 붙여넣기</span>
        </button>

        <button
          v-if="selectedCount > 0 && !currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('move')"
        >
          <FolderInput class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>{{ selectedCount > 1 ? `이동 (${selectedCount})...` : '이동...' }}</span>
        </button>

        <div class="my-1 border-t border-[#eef2f6]" />

        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('share')"
        >
          <Share2 class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>공유 링크 생성</span>
        </button>

        <button
          v-if="selectedEntry && !currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('rename')"
        >
          <Pencil class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>이름 변경</span>
        </button>

        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('properties')"
        >
          <Info class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>속성</span>
        </button>

        <template v-if="!currentReadOnly">
          <div class="my-1 border-t border-[#eef2f6]" />
          <button
            type="button"
            class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left text-[#d9304f] hover:bg-[#fff0f2]"
            @click="emit('delete')"
          >
            <Trash2 class="h-3.5 w-3.5" />
            <span>{{ selectedCount > 1 ? `삭제 (${selectedCount})` : '삭제' }}</span>
          </button>
        </template>
      </template>

      <template v-else>
        <button
          v-if="!currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('mkdir')"
        >
          <FolderPlus class="h-3.5 w-3.5 text-[#f5a623]" />
          <span>새 폴더 생성</span>
        </button>
        <button
          v-if="!currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('newFile')"
        >
          <FilePlus2 class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>새 텍스트 파일</span>
        </button>
        <button
          v-if="!currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('upload')"
        >
          <Upload class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>파일 업로드...</span>
        </button>
        <button
          v-if="clipboardCount > 0 && !currentReadOnly"
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('paste')"
        >
          <ClipboardPaste class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>여기에 붙여넣기 ({{ clipboardCount }})</span>
        </button>
        <div v-if="!currentReadOnly" class="my-1 border-t border-[#eef2f6]" />
        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('properties')"
        >
          <Info class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>폴더 속성</span>
        </button>
        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2.5 px-3 py-1.5 text-left hover:bg-[#e7f3ff] hover:text-[#005fa8]"
          @click="emit('refresh')"
        >
          <RefreshCw class="h-3.5 w-3.5 text-[#5a6776]" />
          <span>새로고침</span>
        </button>
      </template>
    </div>
  </Teleport>
</template>
