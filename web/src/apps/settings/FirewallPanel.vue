<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Plus, RefreshCw, Shield, ShieldAlert, Trash2 } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useConfirmStore } from '../../stores/confirm'
import type { FirewallStatus } from '../../types/api'

const authStore = useAuthStore()
const confirmStore = useConfirmStore()
const isPrivate = computed(() => authStore.accessTier === 'private')

const loading = ref(false)
const busy = ref(false)
const error = ref('')
const notice = ref('')
const status = ref<FirewallStatus | null>(null)

const newAction = ref<'allow' | 'deny' | 'reject'>('allow')
const newPort = ref('')
const newProtocol = ref<'tcp' | 'udp' | 'any'>('tcp')
const newFrom = ref('')
const newComment = ref('')

function showNotice(msg: string): void {
  notice.value = msg
  setTimeout(() => {
    if (notice.value === msg) notice.value = ''
  }, 2800)
}

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    status.value = await api.fetchFirewallStatus()
  } catch (err) {
    error.value = err instanceof Error ? err.message : '방화벽 상태를 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleToggle(enable: boolean): Promise<void> {
  if (busy.value || !isPrivate.value) return
  if (!enable) {
    const ok = await confirmStore.ask({
      title: '방화벽 비활성화',
      message: 'UFW 방화벽을 비활성화하시겠습니까?',
      confirmText: '비활성화',
      danger: true,
    })
    if (!ok) return
  }
  busy.value = true
  error.value = ''
  try {
    status.value = await api.toggleFirewall(enable)
    showNotice(enable ? '방화벽이 활성화되었습니다.' : '방화벽이 비활성화되었습니다.')
  } catch (err) {
    error.value = err instanceof Error ? err.message : '방화벽 상태 변경에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleAddRule(): Promise<void> {
  if (busy.value || !isPrivate.value) return
  const port = newPort.value.trim()
  if (!port) {
    error.value = '포트 번호 또는 범위(예: 8080, 8000:8010)를 입력하세요.'
    return
  }
  busy.value = true
  error.value = ''
  try {
    status.value = await api.addFirewallRule({
      action: newAction.value,
      port,
      protocol: newProtocol.value,
      from: newFrom.value.trim(),
      comment: newComment.value.trim(),
    })
    newPort.value = ''
    newFrom.value = ''
    newComment.value = ''
    showNotice('방화벽 규칙이 추가되었습니다.')
  } catch (err) {
    error.value = err instanceof Error ? err.message : '방화벽 규칙 추가에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleDeleteRule(num: number): Promise<void> {
  if (busy.value || !isPrivate.value) return
  const ok = await confirmStore.ask({
    title: '방화벽 규칙 삭제',
    message: `#${num} 방화벽 규칙을 삭제하시겠습니까?`,
    confirmText: '삭제',
    danger: true,
  })
  if (!ok) return
  busy.value = true
  error.value = ''
  try {
    status.value = await api.deleteFirewallRule(num)
    showNotice(`#${num} 규칙이 삭제되었습니다.`)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '방화벽 규칙 삭제에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

onMounted(() => {
  void refresh()
})
</script>

<template>
  <div class="space-y-5">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h3 class="text-[16px] font-semibold text-slate-900">방화벽 (UFW)</h3>
        <p class="mt-0.5 text-[12px] text-slate-500">
          Ubuntu UFW 방화벽 활성화 상태와 포트 허용·차단 규칙을 관리합니다.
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
      현재 외부망(Public) 접속입니다. 방화벽 규칙 추가·삭제 및 활성화 변경은 내부망(Private/Tailscale) 접속에서만 허용됩니다.
    </div>

    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      {{ error }}
    </div>
    <div v-if="notice" class="rounded-lg border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-[12px] text-emerald-700">
      {{ notice }}
    </div>

    <div
      v-if="status && !status.available"
      class="flex items-start gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 text-[12px] text-slate-600"
    >
      <ShieldAlert class="mt-0.5 h-5 w-5 shrink-0 text-amber-500" />
      <div>
        <div class="font-semibold text-slate-800">UFW 방화벽을 사용할 수 없습니다</div>
        <p class="mt-1">{{ status.reason }}</p>
      </div>
    </div>

    <template v-else-if="status">
      <!-- General Status Card -->
      <div class="rounded-xl border border-slate-200 bg-white p-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <div
              class="flex h-10 w-10 items-center justify-center rounded-xl"
              :class="status.active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'"
            >
              <Shield class="h-5 w-5" />
            </div>
            <div>
              <div class="flex items-center gap-2">
                <span class="text-[14px] font-semibold text-slate-900">UFW 방화벽</span>
                <span
                  class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                  :class="status.active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-200 text-slate-600'"
                >
                  {{ status.active ? '활성화됨' : '비활성화됨' }}
                </span>
              </div>
              <div class="mt-0.5 text-[12px] text-slate-500">
                기본 정책 · 인바운드
                <strong class="text-slate-700">{{ status.defaultIncoming || '-' }}</strong> / 아웃바운드
                <strong class="text-slate-700">{{ status.defaultOutgoing || '-' }}</strong>
              </div>
            </div>
          </div>

          <button
            type="button"
            class="rounded-lg px-3.5 py-1.5 text-[12px] font-semibold transition"
            :class="
              status.active
                ? 'border border-red-200 bg-red-50 text-red-700 hover:bg-red-100'
                : 'bg-[#0070e0] text-white hover:bg-[#005ec0]'
            "
            :disabled="busy || !isPrivate"
            @click="handleToggle(!status.active)"
          >
            {{ status.active ? '방화벽 끄기' : '방화벽 켜기' }}
          </button>
        </div>
      </div>

      <!-- Add Rule Form -->
      <div class="rounded-xl border border-slate-200 bg-white p-4">
        <div class="mb-3 text-[13px] font-semibold text-slate-800">새 규칙 추가</div>
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-6">
          <select
            v-model="newAction"
            class="rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-[12px] text-slate-800"
            :disabled="!isPrivate || busy"
          >
            <option value="allow">허용 (ALLOW)</option>
            <option value="deny">차단 (DENY)</option>
            <option value="reject">거부 (REJECT)</option>
          </select>
          <input
            v-model="newPort"
            type="text"
            placeholder="포트 (예: 8080)"
            class="rounded-lg border border-slate-200 px-2.5 py-2 text-[12px] text-slate-800"
            :disabled="!isPrivate || busy"
          />
          <select
            v-model="newProtocol"
            class="rounded-lg border border-slate-200 bg-white px-2.5 py-2 text-[12px] text-slate-800"
            :disabled="!isPrivate || busy"
          >
            <option value="tcp">TCP</option>
            <option value="udp">UDP</option>
            <option value="any">TCP+UDP</option>
          </select>
          <input
            v-model="newFrom"
            type="text"
            placeholder="출발지 IP/CIDR (비우면 전체)"
            class="rounded-lg border border-slate-200 px-2.5 py-2 text-[12px] text-slate-800 sm:col-span-2"
            :disabled="!isPrivate || busy"
          />
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1 rounded-lg bg-[#0070e0] px-3 py-2 text-[12px] font-semibold text-white hover:bg-[#005ec0] disabled:opacity-50"
            :disabled="!isPrivate || busy"
            @click="handleAddRule"
          >
            <Plus class="h-3.5 w-3.5" />
            추가
          </button>
        </div>
        <div class="mt-2">
          <input
            v-model="newComment"
            type="text"
            placeholder="규칙 메모 (선택 사항, 예: Nginx HTTP)"
            class="w-full rounded-lg border border-slate-200 px-2.5 py-1.5 text-[12px] text-slate-800"
            :disabled="!isPrivate || busy"
          />
        </div>
      </div>

      <!-- Rules Table -->
      <div class="rounded-xl border border-slate-200 bg-white">
        <div class="border-b border-slate-100 px-4 py-3 text-[13px] font-semibold text-slate-800">
          적용된 방화벽 규칙 ({{ status.rules.length }})
        </div>
        <div v-if="status.rules.length === 0" class="px-4 py-8 text-center text-[12px] text-slate-400">
          등록된 방화벽 규칙이 없습니다.
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-[12px]">
            <thead class="border-b border-slate-100 bg-slate-50 text-[11px] font-semibold text-slate-500">
              <tr>
                <th class="w-14 px-4 py-2">#</th>
                <th class="px-3 py-2">대상 포트</th>
                <th class="px-3 py-2">동작</th>
                <th class="px-3 py-2">출발지</th>
                <th class="px-3 py-2">메모</th>
                <th class="w-16 px-4 py-2 text-right">관리</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="rule in status.rules" :key="rule.number" class="hover:bg-slate-50/70">
                <td class="px-4 py-2 font-mono text-slate-500">{{ rule.number }}</td>
                <td class="px-3 py-2 font-mono font-semibold text-slate-900">{{ rule.to }}</td>
                <td class="px-3 py-2">
                  <span
                    class="rounded px-2 py-0.5 text-[11px] font-semibold"
                    :class="
                      rule.action.startsWith('ALLOW')
                        ? 'bg-emerald-100 text-emerald-700'
                        : 'bg-red-100 text-red-700'
                    "
                  >
                    {{ rule.action }}
                  </span>
                </td>
                <td class="px-3 py-2 font-mono text-slate-700">{{ rule.from }}</td>
                <td class="px-3 py-2 text-slate-500">{{ rule.comment || '-' }}</td>
                <td class="px-4 py-2 text-right">
                  <button
                    type="button"
                    class="rounded p-1 text-slate-400 hover:bg-red-50 hover:text-red-600 disabled:opacity-40"
                    :disabled="!isPrivate || busy"
                    title="규칙 삭제"
                    @click="handleDeleteRule(rule.number)"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>
