<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Check,
  Copy,
  Download,
  ExternalLink,
  FileText,
  Folder,
  Link2,
  Lock,
  RefreshCw,
  Search,
  Trash2,
} from 'lucide-vue-next'
import { api } from '../../api/client'
import type { ShareItem } from '../../types/api'
import { formatDateTime } from '../../utils/format'

type StatusFilter = 'all' | 'active' | 'expired'

const shares = ref<readonly ShareItem[]>([])
const publicBaseUrl = ref('')
const loading = ref(false)
const busyToken = ref<string | null>(null)
const cleaningExpired = ref(false)
const confirmDeleteToken = ref<string | null>(null)
const copiedToken = ref<string | null>(null)
const query = ref('')
const statusFilter = ref<StatusFilter>('all')
const errorMessage = ref('')
const nowUnix = ref(Math.floor(Date.now() / 1000))

function isExpired(item: ShareItem): boolean {
  return item.expiresAt > 0 && item.expiresAt <= nowUnix.value
}

function buildShareUrl(token: string): string {
  const base = publicBaseUrl.value.trim().replace(/\/+$/, '') || window.location.origin
  return `${base}/s/${encodeURIComponent(token)}`
}

const activeCount = computed(() => shares.value.filter((s) => !isExpired(s)).length)
const expiredCount = computed(() => shares.value.filter((s) => isExpired(s)).length)

const filteredShares = computed<readonly ShareItem[]>(() => {
  const q = query.value.trim().toLowerCase()
  return shares.value.filter((item) => {
    const expired = isExpired(item)
    if (statusFilter.value === 'active' && expired) return false
    if (statusFilter.value === 'expired' && !expired) return false
    if (!q) return true
    return (
      item.name.toLowerCase().includes(q) ||
      item.relPath.toLowerCase().includes(q) ||
      item.rootId.toLowerCase().includes(q) ||
      item.token.toLowerCase().includes(q)
    )
  })
})

async function refreshShares(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  nowUnix.value = Math.floor(Date.now() / 1000)
  try {
    const res = await api.listShares()
    shares.value = res.shares
    publicBaseUrl.value = res.publicBaseUrl
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '공유 링크 목록을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function copyShareLink(item: ShareItem): Promise<void> {
  try {
    await navigator.clipboard.writeText(buildShareUrl(item.token))
    copiedToken.value = item.token
    setTimeout(() => {
      if (copiedToken.value === item.token) {
        copiedToken.value = null
      }
    }, 1800)
  } catch {
    errorMessage.value = '클립보드 복사에 실패했습니다.'
  }
}

async function handleRevoke(token: string): Promise<void> {
  busyToken.value = token
  errorMessage.value = ''
  try {
    await api.deleteShare(token)
    confirmDeleteToken.value = null
    shares.value = shares.value.filter((s) => s.token !== token)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '공유 링크 폐기에 실패했습니다.'
  } finally {
    busyToken.value = null
  }
}

async function handleClearExpired(): Promise<void> {
  const expiredTokens = shares.value.filter((s) => isExpired(s)).map((s) => s.token)
  if (expiredTokens.length === 0 || cleaningExpired.value) return
  cleaningExpired.value = true
  errorMessage.value = ''
  try {
    for (const token of expiredTokens) {
      await api.deleteShare(token)
    }
    await refreshShares()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '만료된 링크 정리에 실패했습니다.'
  } finally {
    cleaningExpired.value = false
  }
}

onMounted(() => {
  void refreshShares()
})
</script>

<template>
  <div class="flex h-full w-full flex-col bg-white text-[12px] text-[#1e293b]">
    <div class="flex shrink-0 flex-nowrap items-center justify-between gap-2 overflow-x-auto border-b border-[#dce2ea] bg-[#f8fafc] px-3 py-2">
      <div class="flex shrink-0 flex-nowrap items-center gap-2">
        <div class="relative shrink-0">
          <Search class="pointer-events-none absolute top-1/2 left-2.5 h-3.5 w-3.5 -translate-y-1/2 text-[#94a3b8]" />
          <input
            v-model="query"
            type="text"
            placeholder="이름, 경로, 토큰 검색..."
            class="dsm-input w-52 pl-8"
          />
        </div>

        <div class="inline-flex shrink-0 overflow-hidden rounded-[4px] border border-[#c6d0dc]">
          <button
            type="button"
            class="cursor-pointer whitespace-nowrap px-2.5 py-1 text-[11px] font-medium transition-colors"
            :class="statusFilter === 'all' ? 'bg-[#0572ec] text-white' : 'bg-white text-[#475569] hover:bg-[#f4f7fa]'"
            @click="statusFilter = 'all'"
          >
            전체 ({{ shares.length }})
          </button>
          <button
            type="button"
            class="cursor-pointer whitespace-nowrap border-l border-[#c6d0dc] px-2.5 py-1 text-[11px] font-medium transition-colors"
            :class="statusFilter === 'active' ? 'bg-[#0572ec] text-white' : 'bg-white text-[#475569] hover:bg-[#f4f7fa]'"
            @click="statusFilter = 'active'"
          >
            활성 ({{ activeCount }})
          </button>
          <button
            type="button"
            class="cursor-pointer whitespace-nowrap border-l border-[#c6d0dc] px-2.5 py-1 text-[11px] font-medium transition-colors"
            :class="statusFilter === 'expired' ? 'bg-[#0572ec] text-white' : 'bg-white text-[#475569] hover:bg-[#f4f7fa]'"
            @click="statusFilter = 'expired'"
          >
            만료됨 ({{ expiredCount }})
          </button>
        </div>
      </div>

      <div class="flex shrink-0 flex-nowrap items-center gap-1.5">
        <button
          v-if="expiredCount > 0"
          type="button"
          class="dsm-btn dsm-btn-danger"
          :disabled="cleaningExpired"
          @click="handleClearExpired"
        >
          <Trash2 class="h-3.5 w-3.5" />
          <span>{{ cleaningExpired ? '정리 중...' : '만료 링크 정리' }}</span>
        </button>

        <button type="button" class="dsm-btn" :disabled="loading" @click="refreshShares">
          <RefreshCw class="h-3.5 w-3.5 text-[#475569]" :class="{ 'animate-spin': loading }" />
          <span>새로고침</span>
        </button>
      </div>
    </div>

    <div
      v-if="errorMessage"
      class="shrink-0 border-b border-[#fecdd3] bg-[#fff1f2] px-3 py-1.5 text-[12px] font-medium text-[#be123c]"
    >
      {{ errorMessage }}
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <table class="w-full table-fixed border-collapse text-left">
        <thead class="sticky top-0 z-10 border-b border-[#dce2ea] bg-[#f8fafc] text-[11px] font-semibold text-[#64748b]">
          <tr>
            <th class="px-3.5 py-2">대상 항목</th>
            <th class="w-28 px-3 py-2">옵션</th>
            <th class="w-24 px-3 py-2">상태</th>
            <th class="w-40 px-3 py-2">만료 일시</th>
            <th class="w-44 px-3.5 py-2 text-right">작업</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[#eef2f6]">
          <tr v-if="!loading && filteredShares.length === 0">
            <td colspan="5" class="px-4 py-12 text-center text-[#64748b]">
              <div class="flex flex-col items-center gap-2">
                <Link2 class="h-7 w-7 text-[#94a3b8]" />
                <span>표시할 공유 링크가 없습니다. File Station에서 파일이나 폴더의 공유 링크를 생성하세요.</span>
              </div>
            </td>
          </tr>

          <tr v-for="item in filteredShares" :key="item.token" class="h-11 hover:bg-[#f8fafc]">
            <td class="min-w-0 px-3.5">
              <div class="flex min-w-0 items-center gap-2">
                <Folder v-if="item.isDir" class="h-4 w-4 shrink-0 fill-[#fde68a] text-[#f59e0b]" />
                <FileText v-else class="h-4 w-4 shrink-0 text-[#0572ec]" />
                <div class="min-w-0">
                  <div class="truncate font-semibold text-[#1e293b]" :title="item.name">{{ item.name }}</div>
                  <div class="truncate font-mono text-[10.5px] text-[#64748b]" :title="`${item.rootId}/${item.relPath}`">
                    {{ item.rootId }} / {{ item.relPath || '(루트)' }}
                  </div>
                </div>
              </div>
            </td>

            <td class="whitespace-nowrap px-3">
              <div class="flex items-center gap-1">
                <span
                  v-if="item.hasPassword"
                  class="inline-flex items-center gap-0.5 rounded-[3px] border border-[#fde68a] bg-[#fffbeb] px-1.5 py-0.5 text-[10px] font-medium text-[#b45309]"
                  title="비밀번호 보호됨"
                >
                  <Lock class="h-2.5 w-2.5" />
                  암호
                </span>
                <span
                  v-if="item.allowDownload"
                  class="inline-flex items-center gap-0.5 rounded-[3px] border border-[#b8d4fe] bg-[#eff6ff] px-1.5 py-0.5 text-[10px] font-medium text-[#0572ec]"
                  title="다운로드 허용"
                >
                  <Download class="h-2.5 w-2.5" />
                  다운로드
                </span>
              </div>
            </td>

            <td class="whitespace-nowrap px-3">
              <span
                v-if="isExpired(item)"
                class="inline-flex rounded-[3px] border border-[#cbd5e1] bg-[#f1f5f9] px-1.5 py-0.5 text-[10.5px] font-medium text-[#64748b]"
              >
                만료됨
              </span>
              <span
                v-else
                class="inline-flex rounded-[3px] border border-[#bbf7d0] bg-[#f0fdf4] px-1.5 py-0.5 text-[10.5px] font-medium text-[#15803d]"
              >
                활성
              </span>
            </td>

            <td class="whitespace-nowrap px-3 text-[11px] tabular-nums text-[#475569]">
              {{ formatDateTime(item.expiresAt) }}
            </td>

            <td class="whitespace-nowrap px-3.5 text-right">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  class="dsm-btn !h-6 !px-2"
                  title="공유 URL 복사"
                  @click="copyShareLink(item)"
                >
                  <Check v-if="copiedToken === item.token" class="h-3 w-3 text-[#059669]" />
                  <Copy v-else class="h-3 w-3" />
                  <span>{{ copiedToken === item.token ? '복사됨' : '복사' }}</span>
                </button>

                <a
                  :href="buildShareUrl(item.token)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="dsm-btn !h-6 !px-1.5"
                  title="새 탭에서 열기"
                >
                  <ExternalLink class="h-3 w-3 text-[#475569]" />
                </a>

                <template v-if="confirmDeleteToken === item.token">
                  <button
                    type="button"
                    class="dsm-btn dsm-btn-danger-solid !h-6 !px-2"
                    :disabled="busyToken === item.token"
                    @click="handleRevoke(item.token)"
                  >
                    폐기
                  </button>
                  <button
                    type="button"
                    class="dsm-btn !h-6 !px-1.5"
                    @click="confirmDeleteToken = null"
                  >
                    취소
                  </button>
                </template>
                <button
                  v-else
                  type="button"
                  class="dsm-btn dsm-btn-danger !h-6 !px-1.5"
                  title="공유 링크 폐기"
                  :disabled="busyToken === item.token"
                  @click="confirmDeleteToken = item.token"
                >
                  <Trash2 class="h-3 w-3" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="flex h-7 shrink-0 items-center justify-between gap-3 border-t border-[#dce2ea] bg-[#f8fafc] px-3 text-[11px] text-[#64748b]">
      <span class="shrink-0 whitespace-nowrap">총 {{ shares.length }}개 링크 (활성 {{ activeCount }}개)</span>
      <span class="truncate">외부 공유 링크를 즉시 복사하거나 만료 전 폐기할 수 있습니다.</span>
    </div>
  </div>
</template>
