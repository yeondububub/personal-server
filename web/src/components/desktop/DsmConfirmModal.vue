<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { AlertTriangle, HelpCircle, X } from 'lucide-vue-next'
import { useConfirmStore } from '../../stores/confirm'

const confirmStore = useConfirmStore()

function handleKeydown(ev: KeyboardEvent): void {
  if (!confirmStore.current) return
  if (ev.key === 'Escape') {
    ev.preventDefault()
    confirmStore.cancel()
  } else if (ev.key === 'Enter') {
    ev.preventDefault()
    confirmStore.accept()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="confirmStore.current"
      class="fixed inset-0 z-[1400] flex items-center justify-center bg-black/45 p-4 backdrop-blur-[1px]"
      @click.self="confirmStore.cancel()"
    >
      <div class="w-full max-w-sm overflow-hidden rounded-[6px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-2xl">
        <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-[#f8fafc] px-4 py-2.5">
          <div class="flex items-center gap-2 text-[13px] font-semibold text-[#1f2937]">
            <AlertTriangle v-if="confirmStore.current.danger" class="h-4 w-4 text-[#dc2626]" />
            <HelpCircle v-else class="h-4 w-4 text-[#0070e0]" />
            <span>{{ confirmStore.current.title }}</span>
          </div>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded text-[#64748b] hover:bg-[#e2e8f0]"
            @click="confirmStore.cancel()"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="px-4 py-4 text-[12.5px] leading-relaxed text-[#334155] whitespace-pre-line">
          {{ confirmStore.current.message }}
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-[#e5e9ef] bg-[#f8fafc] px-4 py-2.5">
          <button
            type="button"
            class="dsm-btn !rounded-full !px-4"
            @click="confirmStore.cancel()"
          >
            {{ confirmStore.current.cancelText }}
          </button>
          <button
            type="button"
            :class="
              confirmStore.current.danger
                ? 'dsm-btn dsm-btn-danger-solid !rounded-full !px-5'
                : 'dsm-btn dsm-btn-primary !rounded-full !px-5'
            "
            @click="confirmStore.accept()"
          >
            {{ confirmStore.current.confirmText }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
