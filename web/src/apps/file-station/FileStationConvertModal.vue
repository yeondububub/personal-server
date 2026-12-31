<script setup lang="ts">
import { ref, watch } from 'vue'
import { Film, X } from 'lucide-vue-next'
import { useTasksStore } from '../../stores/tasks'
import type { ConvertTarget } from './fileStationHelpers'

const props = defineProps<{
  readonly target: ConvertTarget | null
}>()

const emit = defineEmits<{
  close: []
  error: [message: string]
}>()

const tasksStore = useTasksStore()
const replaceOriginal = ref(false)
const submitting = ref(false)

watch(
  () => props.target,
  (next) => {
    if (next) {
      replaceOriginal.value = false
    }
  },
)

async function submitConvert(): Promise<void> {
  const target = props.target
  if (!target || submitting.value) return
  submitting.value = true
  try {
    await tasksStore.startVideoConvert({
      rootId: target.rootId,
      relPath: target.relPath,
      replaceOriginal: replaceOriginal.value,
    })
    emit('close')
  } catch (err) {
    emit('error', err instanceof Error ? err.message : '영상 변환을 시작하지 못했습니다.')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="target"
      class="fixed inset-0 z-[1300] flex items-center justify-center bg-black/40 p-4"
      @click.self="emit('close')"
    >
      <div class="w-full max-w-md overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-xl">
        <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-white px-4 py-3 text-[13px] font-semibold text-[#2b3643]">
          <div class="flex items-center gap-2">
            <Film class="h-4 w-4 text-[#0086e5]" />
            <span>MP4 (H.264 / AAC) 변환</span>
          </div>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] text-[#7f8c9a] hover:bg-[#eef2f6]"
            @click="emit('close')"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="space-y-3 p-4 text-[12px]">
          <div class="rounded-[4px] border border-[#e5e9ef] bg-[#f8fafc] p-3">
            <div class="truncate font-semibold text-[#1f2937]" :title="target.name">
              {{ target.name }}
            </div>
            <div class="mt-1.5 flex items-center gap-2 text-[11px] text-[#5a6776]">
              <span>현재 코덱:</span>
              <span class="rounded border border-[#dce2ea] bg-white px-1.5 py-0.5 font-mono text-[#334155]">
                {{ (target.videoCodec || '?').toUpperCase() }} / {{ (target.audioCodec || '?').toUpperCase() }}
              </span>
              <span>→</span>
              <span class="rounded bg-[#e7f3ff] px-1.5 py-0.5 font-mono font-semibold text-[#0058cc]">
                H.264 / AAC (MP4)
              </span>
            </div>
          </div>

          <p class="leading-relaxed text-[#5a6776]">
            브라우저에서 CPU 부담 없이 바로 재생(Direct Play)할 수 있는 MP4(H.264/AAC, FastStart) 파일로 백그라운드에서 변환합니다. 진행률은 상단 작업 관리자에서 확인할 수 있습니다.
          </p>

          <label class="flex cursor-pointer items-center gap-2 rounded-[4px] border border-[#fde68a] bg-[#fffbeb] px-3 py-2 text-[11.5px] text-[#92400e]">
            <input v-model="replaceOriginal" type="checkbox" class="h-3.5 w-3.5 accent-[#d97706]" />
            <span>변환 완료 후 원본 파일 삭제(교체)</span>
          </label>
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-[#e5e9ef] bg-white px-4 py-2.5">
          <button type="button" class="dsm-btn !rounded-full !px-4" @click="emit('close')">
            취소
          </button>
          <button
            type="button"
            class="dsm-btn dsm-btn-primary !rounded-full !px-5"
            :disabled="submitting"
            @click="submitConvert"
          >
            {{ submitting ? '시작 중...' : '변환 시작' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
