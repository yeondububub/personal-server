<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { FileText, Play, RefreshCw, RotateCw, Search, Server, Square, X } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useConfirmStore } from '../../stores/confirm'
import type { SystemdListResult, SystemdUnit } from '../../types/api'

const authStore = useAuthStore()
const confirmStore = useConfirmStore()
const isPrivate = computed(() => authStore.accessTier === 'private')

const loading = ref(false)
const busyUnit = ref('')
const error = ref('')
const notice = ref('')
const query = ref('')
const onlyActive = ref(false)
const result = ref<SystemdListResult | null>(null)

const logsUnit = ref('')
const logsLines = ref<readonly string[]>([])
const logsLoading = ref(false)

function showNotice(msg: string): void {
  notice.value = msg
  setTimeout(() => {
    if (notice.value === msg) notice.value = ''
  }, 2600)
}

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    result.value = await api.listSystemdServices({
      q: query.value.trim(),
      onlyActive: onlyActive.value,
    })
  } catch (err) {
    error.value = err instanceof Error ? err.message : '시스템 서비스 목록을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleAction(u: SystemdUnit, action: 'start' | 'stop' | 'restart'): Promise<void> {
  if (busyUnit.value || !isPrivate.value) return
  if (action === 'stop') {
    const ok = await confirmStore.ask({
      title: '서비스 중지',
      message: `${u.unit} 서비스를 중지하시겠습니까?`,
      confirmText: '중지',
      danger: true,
    })
    if (!ok) return
  }
  if (action === 'restart' && u.protected) {
    const ok = await confirmStore.ask({
      title: '핵심 서비스 재시작',
      message: `핵심 서비스(${u.unit})를 재시작하시겠습니까?`,
      confirmText: '재시작',
      danger: true,
    })
    if (!ok) return
  }
  busyUnit.value = u.unit
  error.value = ''
  try {
    await api.controlSystemdService(u.unit, action)
    showNotice(`${u.unit} 서비스에 ${action} 명령을 실행했습니다.`)
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : '서비스 제어에 실패했습니다.'
  } finally {
    busyUnit.value = ''
  }
}

async function openLogs(unit: string): Promise<void> {
  logsUnit.value = unit
  logsLoading.value = true
  logsLines.value = []
  try {
    const res = await api.fetchSystemdLogs(unit, 150)
    logsLines.value = res.lines
  } catch (err) {
    logsLines.value = [err instanceof Error ? err.message : '로그를 불러오지 못했습니다.']
  } finally {
    logsLoading.value = false
  }
}

onMounted(() => {
  void refresh()
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h3 class="text-[16px] font-semibold text-slate-900">시스템 서비스 (systemd)</h3>
        <p class="mt-0.5 text-[12px] text-slate-500">
          Ubuntu systemd 데몬의 실행 상태를 확인하고 시작·중지·재시작 및 journalctl 로그를 조회합니다.
        </p>
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-[12px] font-medium text-slate-700 hover:bg-slate-50"
        :disabled="loading"
        @click="refresh"
      >
        <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
        새로고침
      </button>
    </div>

    <div
      v-if="!isPrivate"
      class="rounded-lg border border-amber-200 bg-amber-50 px-3.5 py-2.5 text-[12px] text-amber-800"
    >
      현재 외부망(Public) 접속입니다. 서비스 시작·중지·재시작은 내부망(Private/Tailscale) 접속에서만 허용됩니다.
    </div>

    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      {{ error }}
    </div>
    <div v-if="notice" class="rounded-lg border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-[12px] text-emerald-700">
      {{ notice }}
    </div>

    <div
      v-if="result && !result.available"
      class="flex items-start gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-[12px] text-slate-600"
    >
      <Server class="mt-0.5 h-5 w-5 shrink-0 text-slate-400" />
      <div>
        <div class="font-semibold text-slate-800">systemd를 사용할 수 없는 환경입니다</div>
        <p class="mt-1">{{ result.reason }}</p>
      </div>
    </div>

    <template v-else-if="result">
      <!-- Filter bar -->
      <div class="flex flex-wrap items-center gap-2.5">
        <div class="relative flex-1 min-w-[200px]">
          <Search class="pointer-events-none absolute left-2.5 top-2.5 h-3.5 w-3.5 text-slate-400" />
          <input
            v-model="query"
            type="text"
            placeholder="서비스명 또는 설명 검색 (예: docker, ssh, nginx)..."
            class="w-full rounded-lg border border-slate-200 bg-white py-2 pl-8 pr-3 text-[12px] text-slate-800"
            @keyup.enter="refresh"
          />
        </div>
        <label class="inline-flex cursor-pointer items-center gap-1.5 text-[12px] text-slate-600">
          <input v-model="onlyActive" type="checkbox" class="rounded border-slate-300" @change="refresh" />
          실행 중만 표시
        </label>
        <button
          type="button"
          class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px] font-medium text-slate-700 hover:bg-slate-50"
          @click="refresh"
        >
          검색
        </button>
      </div>

      <!-- Services Table -->
      <div class="rounded-xl border border-slate-200 bg-white">
        <div class="max-h-[420px] overflow-auto">
          <table class="w-full text-left text-[12px]">
            <thead class="sticky top-0 border-b border-slate-100 bg-slate-50 text-[11px] font-semibold text-slate-500">
              <tr>
                <th class="px-4 py-2.5">서비스 유닛</th>
                <th class="px-3 py-2.5">상태</th>
                <th class="px-3 py-2.5">설명</th>
                <th class="px-4 py-2.5 text-right">제어 / 로그</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="u in result.units" :key="u.unit" class="hover:bg-slate-50/70">
                <td class="px-4 py-2">
                  <div class="flex items-center gap-1.5">
                    <span class="font-mono font-semibold text-slate-900">{{ u.unit }}</span>
                    <span
                      v-if="u.important"
                      class="rounded bg-sky-100 px-1.5 py-0.5 text-[10px] font-medium text-sky-700"
                    >
                      주요
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2 whitespace-nowrap">
                  <span
                    class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="
                      u.active === 'active'
                        ? 'bg-emerald-100 text-emerald-700'
                        : u.active === 'failed'
                          ? 'bg-red-100 text-red-700'
                          : 'bg-slate-100 text-slate-500'
                    "
                  >
                    {{ u.active }} ({{ u.sub }})
                  </span>
                </td>
                <td class="max-w-[240px] truncate px-3 py-2 text-slate-600" :title="u.description">
                  {{ u.description || '-' }}
                </td>
                <td class="px-4 py-2 text-right whitespace-nowrap">
                  <div class="inline-flex items-center gap-1">
                    <button
                      v-if="u.active !== 'active'"
                      type="button"
                      class="rounded p-1.5 text-emerald-600 hover:bg-emerald-50 disabled:opacity-40"
                      :disabled="!isPrivate || busyUnit === u.unit"
                      title="시작"
                      @click="handleAction(u, 'start')"
                    >
                      <Play class="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      class="rounded p-1.5 text-sky-600 hover:bg-sky-50 disabled:opacity-40"
                      :disabled="!isPrivate || busyUnit === u.unit"
                      title="재시작"
                      @click="handleAction(u, 'restart')"
                    >
                      <RotateCw class="h-3.5 w-3.5" :class="{ 'animate-spin': busyUnit === u.unit }" />
                    </button>
                    <button
                      v-if="u.active === 'active'"
                      type="button"
                      class="rounded p-1.5 text-red-600 hover:bg-red-50 disabled:opacity-30"
                      :disabled="!isPrivate || u.protected || busyUnit === u.unit"
                      :title="u.protected ? '핵심 서비스는 중지할 수 없습니다' : '중지'"
                      @click="handleAction(u, 'stop')"
                    >
                      <Square class="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      class="rounded p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-900"
                      title="journalctl 로그 보기"
                      @click="openLogs(u.unit)"
                    >
                      <FileText class="h-3.5 w-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Journalctl Log Viewer -->
      <div v-if="logsUnit" class="rounded-xl border border-slate-800 bg-slate-950 text-slate-100">
        <div class="flex items-center justify-between border-b border-slate-800 px-4 py-2.5">
          <div class="font-mono text-[12px] font-semibold text-sky-300">
            journalctl -u {{ logsUnit }}
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="rounded px-2 py-1 text-[11px] text-slate-300 hover:bg-slate-800"
              @click="openLogs(logsUnit)"
            >
              새로고침
            </button>
            <button
              type="button"
              class="rounded p-1 text-slate-400 hover:bg-slate-800 hover:text-white"
              @click="logsUnit = ''"
            >
              <X class="h-4 w-4" />
            </button>
          </div>
        </div>
        <div class="max-h-[260px] overflow-auto p-3 font-mono text-[11px] leading-relaxed">
          <div v-if="logsLoading" class="text-slate-400">로그를 불러오는 중...</div>
          <div v-else-if="logsLines.length === 0" class="text-slate-500">기록된 로그가 없습니다.</div>
          <div v-else v-for="(line, idx) in logsLines" :key="idx" class="whitespace-pre-wrap break-all">
            {{ line }}
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
