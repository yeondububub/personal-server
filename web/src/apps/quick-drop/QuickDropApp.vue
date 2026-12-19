<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Check, Clipboard, ExternalLink, Pin, Plus, RefreshCw, Search, Trash2 } from 'lucide-vue-next'
import { api } from '../../api/client'
import type { QuickNoteItem } from '../../types/features'
import { formatDateTime } from '../../utils/format'

const notes = ref<readonly QuickNoteItem[]>([])
const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')
const copiedId = ref<number | null>(null)

const searchQuery = ref('')
const titleInput = ref('')
const contentInput = ref('')

const filteredNotes = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return notes.value
  return notes.value.filter(
    (n) => n.title.toLowerCase().includes(q) || n.content.toLowerCase().includes(q),
  )
})

function extractLinkUrl(text: string): string | null {
  const trimmed = text.trim()
  if (!trimmed || /\s/.test(trimmed)) return null
  if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
    try {
      const parsed = new URL(trimmed)
      return parsed.href
    } catch {
      return null
    }
  }
  return null
}

async function refreshNotes(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    notes.value = await api.listQuickNotes()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '메모를 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  const content = contentInput.value.trim()
  if (!content || saving.value) return
  saving.value = true
  errorMessage.value = ''
  try {
    await api.createQuickNote({
      title: titleInput.value.trim(),
      content,
      kind: 'note',
    })
    titleInput.value = ''
    contentInput.value = ''
    await refreshNotes()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '저장에 실패했습니다.'
  } finally {
    saving.value = false
  }
}

async function handleCopy(note: QuickNoteItem): Promise<void> {
  try {
    await navigator.clipboard.writeText(note.content)
    copiedId.value = note.id
    setTimeout(() => {
      if (copiedId.value === note.id) copiedId.value = null
    }, 1500)
  } catch {
    errorMessage.value = '클립보드 복사에 실패했습니다.'
  }
}

async function handleTogglePin(note: QuickNoteItem): Promise<void> {
  try {
    await api.updateQuickNote(note.id, { pinned: !note.pinned })
    await refreshNotes()
  } catch {
    errorMessage.value = '고정 상태 변경에 실패했습니다.'
  }
}

async function handleDelete(id: number): Promise<void> {
  try {
    await api.deleteQuickNote(id)
    notes.value = notes.value.filter((n) => n.id !== id)
  } catch {
    errorMessage.value = '삭제에 실패했습니다.'
  }
}

function handleTextareaKeydown(ev: KeyboardEvent): void {
  if ((ev.metaKey || ev.ctrlKey) && ev.key === 'Enter') {
    ev.preventDefault()
    void handleSave()
  }
}

onMounted(() => {
  void refreshNotes()
})
</script>

<template>
  <div class="flex h-full w-full flex-col bg-[#f6f8fa] text-[12px] text-[#1e293b]">
    <!-- Note Composer -->
    <form class="shrink-0 space-y-2 border-b border-[#dce2ea] bg-white p-3.5" @submit.prevent="handleSave">
      <div class="flex items-center gap-2">
        <input
          v-model="titleInput"
          type="text"
          placeholder="제목 (선택)"
          class="dsm-input min-w-0 flex-1"
        />
        <button type="submit" class="dsm-btn dsm-btn-primary shrink-0" :disabled="saving || !contentInput.trim()">
          <Plus class="h-3.5 w-3.5" />
          <span>{{ saving ? '저장 중...' : '저장' }}</span>
        </button>
      </div>
      <textarea
        v-model="contentInput"
        rows="2"
        placeholder="메모, 명령어, 링크를 입력하세요 (Cmd/Ctrl + Enter로 바로 저장)"
        class="dsm-input w-full py-1.5 font-mono text-[12px]"
        @keydown="handleTextareaKeydown"
      />
    </form>

    <!-- Search & Refresh Bar -->
    <div class="flex shrink-0 items-center justify-between gap-2 border-b border-[#e5e9ef] bg-[#f8fafc] px-3.5 py-2">
      <span class="text-[11.5px] font-medium text-[#64748b]">총 {{ filteredNotes.length }}개</span>
      <div class="flex items-center gap-1.5">
        <div class="relative">
          <Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-[#94a3b8]" />
          <input v-model="searchQuery" type="text" placeholder="메모 검색..." class="dsm-input w-44 pl-8" />
        </div>
        <button type="button" class="dsm-btn !px-2" :disabled="loading" title="새로고침" @click="refreshNotes">
          <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
        </button>
      </div>
    </div>

    <div v-if="errorMessage" class="shrink-0 bg-[#fff1f2] px-3.5 py-1.5 text-[12px] text-[#be123c]">
      {{ errorMessage }}
    </div>

    <!-- Notes List -->
    <div class="min-h-0 flex-1 space-y-2.5 overflow-y-auto p-3.5">
      <div v-if="filteredNotes.length === 0" class="py-12 text-center text-[#7f8c9a]">
        저장된 메모가 없습니다.
      </div>

      <div
        v-for="note in filteredNotes"
        :key="note.id"
        class="rounded-[6px] border bg-white p-3 shadow-2xs transition-colors"
        :class="note.pinned ? 'border-[#f59e0b]/60 bg-[#fffbeb]/40' : 'border-[#e2e8f0]'"
      >
        <div class="mb-1.5 flex items-center justify-between gap-2">
          <div class="flex min-w-0 items-center gap-2">
            <span v-if="note.title" class="truncate text-[12.5px] font-semibold text-[#0f172a]">{{ note.title }}</span>
            <span class="shrink-0 text-[10.5px] text-[#94a3b8]">{{ formatDateTime(note.updatedAt) }}</span>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <a
              v-if="extractLinkUrl(note.content)"
              :href="extractLinkUrl(note.content) ?? undefined"
              target="_blank"
              rel="noopener noreferrer"
              class="dsm-btn !h-7 !px-2 no-underline"
              title="링크 열기"
            >
              <ExternalLink class="h-3.5 w-3.5 text-[#0086e5]" />
            </a>
            <button type="button" class="dsm-btn !h-7 !px-2.5" @click="handleCopy(note)">
              <Check v-if="copiedId === note.id" class="h-3.5 w-3.5 text-[#16a34a]" />
              <Clipboard v-else class="h-3.5 w-3.5" />
              <span>{{ copiedId === note.id ? '복사됨' : '복사' }}</span>
            </button>
            <button
              type="button"
              class="dsm-btn !h-7 !px-2"
              :title="note.pinned ? '고정 해제' : '상단 고정'"
              @click="handleTogglePin(note)"
            >
              <Pin class="h-3.5 w-3.5" :class="note.pinned ? 'fill-[#f59e0b] text-[#f59e0b]' : 'text-[#64748b]'" />
            </button>
            <button type="button" class="dsm-btn dsm-btn-danger !h-7 !px-2" title="삭제" @click="handleDelete(note.id)">
              <Trash2 class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
        <pre class="max-h-40 overflow-auto rounded bg-[#f8fafc] p-2.5 font-mono text-[12px] whitespace-pre-wrap break-all text-[#1e293b]">{{ note.content }}</pre>
      </div>
    </div>
  </div>
</template>
