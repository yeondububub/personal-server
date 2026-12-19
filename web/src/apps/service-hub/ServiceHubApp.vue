<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ExternalLink, Globe, Pencil, Plus, RefreshCw, Search, Trash2 } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import type { ServiceBookmarkItem } from '../../types/features'

const authStore = useAuthStore()

const bookmarks = ref<readonly ServiceBookmarkItem[]>([])
const loading = ref(false)
const searchQuery = ref('')
const activeCategory = ref('전체')
const errorMessage = ref('')

const formOpen = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const formName = ref('')
const formUrl = ref('')
const formDesc = ref('')
const formCategory = ref('인프라')
const formColor = ref('#0086e5')

const COLOR_PRESETS = ['#0086e5', '#16a34a', '#7c3aed', '#e11d48', '#f59e0b', '#0ea5a0', '#334155'] as const

const categories = computed<readonly string[]>(() => {
  const set = new Set<string>(['전체'])
  for (const b of bookmarks.value) {
    set.add(b.category || '일반')
  }
  return Array.from(set)
})

const filteredBookmarks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return bookmarks.value.filter((b) => {
    if (activeCategory.value !== '전체' && (b.category || '일반') !== activeCategory.value) return false
    if (!q) return true
    return (
      b.name.toLowerCase().includes(q) ||
      b.description.toLowerCase().includes(q) ||
      b.url.toLowerCase().includes(q)
    )
  })
})

async function refresh(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    bookmarks.value = await api.listServiceBookmarks()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '서비스 목록을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

function openCreateForm(): void {
  editingId.value = null
  formName.value = ''
  formUrl.value = 'http://'
  formDesc.value = ''
  formCategory.value = '인프라'
  formColor.value = '#0086e5'
  formOpen.value = true
}

function openEditForm(item: ServiceBookmarkItem): void {
  editingId.value = item.id
  formName.value = item.name
  formUrl.value = item.url
  formDesc.value = item.description
  formCategory.value = item.category
  formColor.value = item.iconColor
  formOpen.value = true
}

async function handleSave(): Promise<void> {
  if (!formName.value.trim() || !formUrl.value.trim() || saving.value) return
  saving.value = true
  errorMessage.value = ''
  try {
    const payload = {
      name: formName.value.trim(),
      url: formUrl.value.trim(),
      description: formDesc.value.trim(),
      category: formCategory.value.trim() || '일반',
      iconColor: formColor.value,
    }
    if (editingId.value !== null) {
      await api.updateServiceBookmark(editingId.value, payload)
    } else {
      await api.createServiceBookmark(payload)
    }
    formOpen.value = false
    await refresh()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '서비스 저장에 실패했습니다.'
  } finally {
    saving.value = false
  }
}

async function handleDelete(id: number): Promise<void> {
  try {
    await api.deleteServiceBookmark(id)
    bookmarks.value = bookmarks.value.filter((b) => b.id !== id)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '삭제에 실패했습니다.'
  }
}

function hostLabel(rawUrl: string): string {
  try {
    return new URL(rawUrl).host
  } catch {
    return rawUrl
  }
}

onMounted(() => {
  void refresh()
})
</script>

<template>
  <div class="flex h-full w-full flex-col bg-[#f6f8fa] text-[12px] text-[#1e293b]">
    <!-- Top Bar -->
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-[#dce2ea] bg-white px-3.5 py-2.5">
      <div class="flex items-center gap-1.5 overflow-x-auto">
        <button
          v-for="cat in categories"
          :key="cat"
          type="button"
          class="shrink-0 cursor-pointer rounded-full px-3 py-1 text-[11.5px] font-medium transition-colors"
          :class="activeCategory === cat ? 'bg-[#0086e5] text-white' : 'bg-[#eef2f6] text-[#475569] hover:bg-[#e2e8f0]'"
          @click="activeCategory = cat"
        >
          {{ cat }}
        </button>
      </div>

      <div class="flex items-center gap-1.5">
        <div class="relative">
          <Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-[#94a3b8]" />
          <input v-model="searchQuery" type="text" placeholder="서비스 검색..." class="dsm-input w-40 pl-8" />
        </div>
        <button type="button" class="dsm-btn !px-2" :disabled="loading" @click="refresh">
          <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
        </button>
        <button v-if="authStore.isAdmin" type="button" class="dsm-btn dsm-btn-primary" @click="openCreateForm">
          <Plus class="h-3.5 w-3.5" />
          <span>서비스 등록</span>
        </button>
      </div>
    </div>

    <div v-if="errorMessage" class="shrink-0 bg-[#fff1f2] px-3.5 py-1.5 text-[12px] text-[#be123c]">
      {{ errorMessage }}
    </div>

    <!-- Add/Edit Form -->
    <form
      v-if="formOpen && authStore.isAdmin"
      class="shrink-0 border-b border-[#b6dcfb] bg-[#f0f7ff] p-3.5 space-y-2.5"
      @submit.prevent="handleSave"
    >
      <div class="text-[12.5px] font-semibold text-[#005fa8]">
        {{ editingId !== null ? '서비스 정보 수정' : '새 외부 웹 서비스 등록' }}
      </div>
      <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
        <input v-model="formName" type="text" placeholder="서비스 이름 (예: Nginx Proxy Manager)" class="dsm-input bg-white" />
        <input v-model="formUrl" type="url" placeholder="URL (예: http://100.64.0.10:81)" class="dsm-input bg-white font-mono" />
        <input v-model="formDesc" type="text" placeholder="설명 (예: 리버스 프록시 및 SSL 인증서 관리)" class="dsm-input bg-white" />
        <input v-model="formCategory" type="text" placeholder="카테고리 (예: 인프라, 미디어, 개발)" class="dsm-input bg-white" />
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-1.5">
          <span class="text-[11px] text-[#475569]">아이콘 색상:</span>
          <button
            v-for="c in COLOR_PRESETS"
            :key="c"
            type="button"
            class="h-5 w-5 cursor-pointer rounded-full border-2 transition-transform"
            :class="formColor === c ? 'scale-110 border-[#0f172a]' : 'border-white'"
            :style="{ backgroundColor: c }"
            @click="formColor = c"
          />
        </div>
        <div class="flex gap-2">
          <button type="button" class="dsm-btn" @click="formOpen = false">취소</button>
          <button type="submit" class="dsm-btn dsm-btn-primary" :disabled="saving">
            {{ saving ? '저장 중...' : '저장' }}
          </button>
        </div>
      </div>
    </form>

    <!-- Service Cards Grid -->
    <div class="min-h-0 flex-1 overflow-y-auto p-4">
      <div v-if="filteredBookmarks.length === 0" class="py-16 text-center text-[#7f8c9a]">
        <Globe class="mx-auto mb-2.5 h-8 w-8 text-[#94a3b8]" />
        <p>등록된 외부 서비스가 없습니다.</p>
        <p v-if="authStore.isAdmin" class="mt-1 text-[11.5px]">Docker로 실행 중인 웹 서비스(NPM, Grafana, Jupyter 등)를 등록해 한곳에서 열어보세요.</p>
      </div>

      <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="item in filteredBookmarks"
          :key="item.id"
          class="group flex flex-col justify-between rounded-[8px] border border-[#e2e8f0] bg-white p-3.5 shadow-2xs transition-all hover:border-[#0086e5]/50 hover:shadow-sm"
        >
          <div class="flex items-start gap-3">
            <div
              class="flex h-10 w-10 shrink-0 items-center justify-center rounded-[10px] text-[15px] font-bold text-white shadow-xs"
              :style="{ backgroundColor: item.iconColor }"
            >
              {{ item.name.slice(0, 1).toUpperCase() }}
            </div>
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-1">
                <a
                  :href="item.url"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="truncate text-[13.5px] font-semibold text-[#0f172a] no-underline hover:text-[#0086e5]"
                >
                  {{ item.name }}
                </a>
                <span class="shrink-0 rounded bg-[#f1f5f9] px-1.5 py-0.5 text-[10px] text-[#64748b]">
                  {{ item.category }}
                </span>
              </div>
              <p v-if="item.description" class="mt-0.5 line-clamp-2 text-[11.5px] text-[#64748b]">
                {{ item.description }}
              </p>
              <div class="mt-1 truncate font-mono text-[10.5px] text-[#94a3b8]">{{ hostLabel(item.url) }}</div>
            </div>
          </div>

          <div class="mt-3 flex items-center justify-between border-t border-[#f1f5f9] pt-2.5">
            <a
              :href="item.url"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-1 text-[11.5px] font-semibold text-[#0086e5] no-underline hover:underline"
            >
              <ExternalLink class="h-3.5 w-3.5" />
              <span>새 탭에서 열기</span>
            </a>
            <div v-if="authStore.isAdmin" class="flex items-center gap-1 opacity-80 group-hover:opacity-100">
              <button
                type="button"
                class="flex h-6 w-6 cursor-pointer items-center justify-center rounded text-[#64748b] hover:bg-[#eef2f6] hover:text-[#1e293b]"
                title="수정"
                @click="openEditForm(item)"
              >
                <Pencil class="h-3 w-3" />
              </button>
              <button
                type="button"
                class="flex h-6 w-6 cursor-pointer items-center justify-center rounded text-[#64748b] hover:bg-[#fff1f2] hover:text-[#d9304f]"
                title="삭제"
                @click="handleDelete(item.id)"
              >
                <Trash2 class="h-3 w-3" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
