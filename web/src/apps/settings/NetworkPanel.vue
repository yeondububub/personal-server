<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Globe, Network, RefreshCw, ShieldCheck, Wifi } from 'lucide-vue-next'
import { api } from '../../api/client'
import type { NetworkStatusResult } from '../../types/api'
import { formatBytes } from '../../utils/format'

const loading = ref(false)
const error = ref('')
const data = ref<NetworkStatusResult | null>(null)

async function refresh(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    data.value = await api.fetchNetworkStatus()
  } catch (err) {
    error.value = err instanceof Error ? err.message : '네트워크 상태를 불러오지 못했습니다.'
  } finally {
    loading.value = false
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
        <h3 class="text-[16px] font-semibold text-slate-900">네트워크</h3>
        <p class="mt-0.5 text-[12px] text-slate-500">
          네트워크 인터페이스 IP, 누적 트래픽 및 VPN(Tailscale, WireGuard) 연결 상태를 확인합니다.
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

    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      {{ error }}
    </div>

    <div v-if="data" class="space-y-5">
      <!-- VPN Status Cards -->
      <div class="rounded-xl border border-slate-200 bg-white p-4">
        <div class="mb-3 flex items-center justify-between">
          <div class="flex items-center gap-2 text-[13px] font-semibold text-slate-800">
            <ShieldCheck class="h-4 w-4 text-sky-600" />
            VPN 연결 상태
          </div>
          <span class="text-[11px] text-slate-500">호스트명: {{ data.hostname || '-' }}</span>
        </div>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div
            v-for="vpn in data.vpns"
            :key="vpn.name"
            class="rounded-lg border border-slate-200/80 bg-slate-50/70 p-3.5"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <Globe class="h-4 w-4 text-slate-600" />
                <span class="text-[13px] font-semibold text-slate-900">{{ vpn.name }}</span>
              </div>
              <span
                class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                :class="
                  vpn.connected
                    ? 'bg-emerald-100 text-emerald-700'
                    : vpn.installed
                      ? 'bg-amber-100 text-amber-700'
                      : 'bg-slate-200 text-slate-600'
                "
              >
                {{ vpn.connected ? '연결됨' : vpn.state || '미사용' }}
              </span>
            </div>
            <div class="mt-2.5 space-y-1 text-[12px] text-slate-600">
              <div v-if="vpn.ips.length > 0" class="flex justify-between gap-2">
                <span class="text-slate-500">할당 IP</span>
                <span class="font-mono text-slate-800">{{ vpn.ips.join(', ') }}</span>
              </div>
              <div v-if="vpn.hostname" class="flex justify-between gap-2">
                <span class="text-slate-500">DNS 이름</span>
                <span class="truncate font-mono text-slate-800">{{ vpn.hostname }}</span>
              </div>
              <div v-if="vpn.connected && vpn.name === 'Tailscale'" class="flex justify-between gap-2">
                <span class="text-slate-500">온라인 피어</span>
                <span class="font-medium text-slate-800">{{ vpn.peers }}대</span>
              </div>
              <div v-if="!vpn.connected && vpn.detail" class="truncate text-[11px] text-slate-500">
                {{ vpn.detail }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Network Interfaces Table -->
      <div class="rounded-xl border border-slate-200 bg-white">
        <div class="flex items-center gap-2 border-b border-slate-100 px-4 py-3 text-[13px] font-semibold text-slate-800">
          <Network class="h-4 w-4 text-sky-600" />
          네트워크 인터페이스 ({{ data.interfaces.length }})
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left text-[12px]">
            <thead class="border-b border-slate-100 bg-slate-50 text-[11px] font-semibold text-slate-500">
              <tr>
                <th class="px-4 py-2.5">인터페이스</th>
                <th class="px-3 py-2.5">상태</th>
                <th class="px-3 py-2.5">IP 주소</th>
                <th class="px-3 py-2.5">MAC / MTU</th>
                <th class="px-4 py-2.5 text-right">누적 수신 / 송신</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
              <tr v-for="iface in data.interfaces" :key="iface.name" class="hover:bg-slate-50/70">
                <td class="px-4 py-2.5">
                  <div class="flex items-center gap-2">
                    <Wifi v-if="iface.kind === 'wifi'" class="h-3.5 w-3.5 text-sky-600" />
                    <Network v-else class="h-3.5 w-3.5 text-slate-500" />
                    <span class="font-mono font-semibold text-slate-900">{{ iface.name }}</span>
                    <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] uppercase text-slate-500">
                      {{ iface.kind }}
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2.5">
                  <span
                    class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="iface.up ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'"
                  >
                    <span class="h-1.5 w-1.5 rounded-full" :class="iface.up ? 'bg-emerald-500' : 'bg-slate-400'" />
                    {{ iface.up ? 'UP' : 'DOWN' }}
                  </span>
                </td>
                <td class="px-3 py-2.5 font-mono text-[11px] text-slate-700">
                  <div v-for="ip in iface.ipv4" :key="ip">{{ ip }}</div>
                  <div v-for="ip6 in iface.ipv6" :key="ip6" class="text-slate-400">{{ ip6 }}</div>
                  <span v-if="iface.ipv4.length === 0 && iface.ipv6.length === 0" class="text-slate-400">-</span>
                </td>
                <td class="px-3 py-2.5 font-mono text-[11px] text-slate-500">
                  <div>{{ iface.mac || '-' }}</div>
                  <div class="text-[10px] text-slate-400">MTU {{ iface.mtu }}</div>
                </td>
                <td class="px-4 py-2.5 text-right font-mono text-[11px] text-slate-700">
                  <div>↓ {{ formatBytes(iface.bytesRecv) }}</div>
                  <div class="text-slate-500">↑ {{ formatBytes(iface.bytesSent) }}</div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>
