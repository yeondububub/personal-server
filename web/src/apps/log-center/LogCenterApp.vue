<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { FileText, RefreshCw, Search, TerminalSquare, Trash2 } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useConfirmStore } from '../../stores/confirm'
import type { AuditLogEntry, SystemLogsResult } from '../../types/api'

type LogTab = 'audit' | 'system'

const confirmStore = useConfirmStore()

const activeTab = ref<LogTab>('audit')
const category = ref('all')
const searchQuery = ref('')
const loading = ref(false)
const errorMessage = ref('')

const auditLogs = ref<readonly AuditLogEntry[]>([])
const systemLogs = ref<SystemLogsResult | null>(null)
const systemLines = ref(150)

function formatUnixTime(sec: number): string {
  if (!sec) return '-'
  const d = new Date(sec * 1000)
  const y = d.getFullYear()
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  const ss = String(d.getSeconds()).padStart(2, '0')
  return `${y}-${mo}-${day} ${hh}:${mm}:${ss}`
}

async function loadCurrentTab(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    if (activeTab.value === 'audit') {
      auditLogs.value = await api.fetchAuditLogs({
        category: category.value,
        q: searchQuery.value.trim(),
      })
    } else {
      systemLogs.value = await api.fetchSystemLogs({
        lines: systemLines.value,
        q: searchQuery.value.trim(),
      })
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '로그를 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleClearAudit(): Promise<void> {
  const ok = await confirmStore.ask({
    title: '감사 로그 비우기',
    message: '기록된 감사 로그를 모두 삭제하시겠습니까?',
    confirmText: '전체 삭제',
    danger: true,
  })
  if (!ok) return
  try {
    await api.clearAuditLogs()
    auditLogs.value = []
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '로그 삭제 실패'
  }
}

onMounted(() => {
  void loadCurrentTab()
})

watch([activeTab, category], () => {
  void loadCurrentTab()
})
</script>

<template>
  <div class="flex h-full w-full overflow-hidden bg-[#f6f8fa] text-[12px] text-[#333f4d]">
    <aside class="flex w-44 shrink-0 flex-col border-r border-[#e5e9ef] bg-white p-2">
      <div class="mb-1.5 px-2.5 pt-1 text-[11px] font-semibold text-[#7f8c9a]">로그 센터</div>
      <nav class="space-y-1">
        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2 rounded-[4px] px-2.5 py-2 text-left text-[12px] transition"
          :class="
            activeTab === 'audit'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeTab = 'audit'"
        >
          <FileText class="h-4 w-4 shrink-0" />
          <span class="truncate">감사 로그</span>
        </button>

        <button
          type="button"
          class="flex w-full cursor-pointer items-center gap-2 rounded-[4px] px-2.5 py-2 text-left text-[12px] transition"
          :class="
            activeTab === 'system'
              ? 'bg-[#e7f3ff] font-semibold text-[#0086e5]'
              : 'text-[#333f4d] hover:bg-[#f4f7fa]'
          "
          @click="activeTab = 'system'"
        >
          <TerminalSquare class="h-4 w-4 shrink-0" />
          <span class="truncate">서비스 로그</span>
        </button>
      </nav>
    </aside>

    <div class="flex min-w-0 flex-1 flex-col overflow-hidden bg-white">
      <header class="flex flex-wrap items-center justify-between gap-2 border-b border-[#e5e9ef] px-4 py-2.5">
        <div class="flex flex-wrap items-center gap-2">
          <select
            v-if="activeTab === 'audit'"
            v-model="category"
            class="dsm-select"
          >
            <option value="all">전체 분류</option>
            <option value="files">파일 작업</option>
            <option value="security">보안 / 방화벽</option>
            <option value="system">시스템</option>
          </select>

          <select
            v-else
            v-model.number="systemLines"
            class="dsm-select"
            @change="loadCurrentTab"
          >
            <option :value="100">최근 100줄</option>
            <option :value="150">최근 150줄</option>
            <option :value="300">최근 300줄</option>
          </select>

          <form class="relative" @submit.prevent="loadCurrentTab">
            <Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-[#7f8c9a]" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="키워드 검색..."
              class="dsm-input w-48 pl-8"
            />
          </form>
        </div>

        <div class="flex items-center gap-1.5">
          <button type="button" class="dsm-btn" :disabled="loading" @click="loadCurrentTab">
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            <span>새로고침</span>
          </button>
          <button
            v-if="activeTab === 'audit'"
            type="button"
            class="dsm-btn dsm-btn-danger"
            :disabled="auditLogs.length === 0"
            @click="handleClearAudit"
          >
            <Trash2 class="h-3.5 w-3.5" />
            <span>비우기</span>
          </button>
        </div>
      </header>

      <div
        v-if="errorMessage"
        class="border-b border-[#f5c2c7] bg-[#fff5f5] px-4 py-2 text-[12px] font-medium text-[#d9304f]"
      >
        {{ errorMessage }}
      </div>

      <!-- Audit Logs Table -->
      <div v-if="activeTab === 'audit'" class="min-h-0 flex-1 overflow-auto">
        <div v-if="loading && auditLogs.length === 0" class="py-12 text-center text-[#7f8c9a]">
          로그를 불러오는 중...
        </div>
        <div v-else-if="auditLogs.length === 0" class="py-12 text-center text-[#7f8c9a]">
          기록된 감사 로그가 없습니다.
        </div>
        <table v-else class="w-full border-collapse text-left text-[12px]">
          <thead class="sticky top-0 border-b border-[#e5e9ef] bg-[#f6f8fa] text-[#5a6776]">
            <tr>
              <th class="px-3.5 py-2 font-medium whitespace-nowrap">시각</th>
              <th class="px-3.5 py-2 font-medium whitespace-nowrap">분류</th>
              <th class="px-3.5 py-2 font-medium whitespace-nowrap">계정</th>
              <th class="px-3.5 py-2 font-medium whitespace-nowrap">작업</th>
              <th class="px-3.5 py-2 font-medium whitespace-nowrap">대상</th>
              <th class="px-3.5 py-2 font-medium whitespace-nowrap">상세</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#f1f5f9]">
            <tr v-for="log in auditLogs" :key="log.id" class="hover:bg-[#f6f9fc]">
              <td class="px-3.5 py-2 font-mono tabular-nums whitespace-nowrap text-[#5a6776]">
                {{ formatUnixTime(log.createdAt) }}
              </td>
              <td class="px-3.5 py-2 whitespace-nowrap">
                <span class="rounded-[3px] border border-[#dce2ea] bg-[#f8fafc] px-1.5 py-0.5 text-[10.5px] font-medium text-[#4b5563]">
                  {{ log.category === 'files' ? '파일' : '시스템' }}
                </span>
              </td>
              <td class="px-3.5 py-2 font-medium whitespace-nowrap text-[#1f2937]">{{ log.actor || '-' }}</td>
              <td class="px-3.5 py-2 font-semibold whitespace-nowrap text-[#0086e5]">{{ log.action }}</td>
              <td class="max-w-[260px] truncate px-3.5 py-2 font-mono text-[#333f4d]" :title="log.target">
                {{ log.target || '-' }}
              </td>
              <td class="max-w-[240px] truncate px-3.5 py-2 text-[#5a6776]" :title="log.detail">
                {{ log.detail || '-' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- System Service Logs (journalctl) -->
      <div v-else class="min-h-0 flex-1 overflow-auto p-4">
        <div v-if="loading && !systemLogs" class="py-12 text-center text-[#7f8c9a]">
          서비스 로그를 불러오는 중...
        </div>
        <div
          v-else-if="systemLogs && !systemLogs.available"
          class="rounded-[5px] border border-[#fde68a] bg-[#fffbeb] p-4 text-[12px] text-[#92400e]"
        >
          <div class="font-semibold">{{ systemLogs.source }}</div>
          <p class="mt-1">{{ systemLogs.message }}</p>
        </div>
        <div v-else-if="systemLogs" class="space-y-2">
          <div class="text-[11px] font-mono text-[#7f8c9a]">
            {{ systemLogs.source }} · {{ systemLogs.lines.length }}줄
          </div>
          <pre class="overflow-x-auto rounded-[5px] border border-[#1e293b] bg-[#0f172a] p-3.5 font-mono text-[11.5px] leading-relaxed text-slate-200">{{ systemLogs.lines.join('\n') || '(출력 없음)' }}</pre>
        </div>
      </div>
    </div>
  </div>
</template>
