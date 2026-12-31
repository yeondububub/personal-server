<script setup lang="ts">
import { X } from 'lucide-vue-next'

defineProps<{
  readonly open: boolean
}>()

const keyword = defineModel<string>('keyword', { required: true })
const recursive = defineModel<boolean>('recursive', { required: true })
const kind = defineModel<string>('kind', { required: true })
const fromDate = defineModel<string>('fromDate', { required: true })
const toDate = defineModel<string>('toDate', { required: true })
const minSizeMB = defineModel<string>('minSizeMB', { required: true })
const maxSizeMB = defineModel<string>('maxSizeMB', { required: true })

const emit = defineEmits<{
  close: []
  submit: []
  reset: []
}>()
</script>

<template>
  <form
    v-if="open"
    class="absolute top-[34px] right-0 z-50 max-h-[calc(100vh-140px)] w-72 space-y-3 overflow-y-auto rounded-[5px] border border-[#c6ced9] bg-white p-4 text-[12px] text-[#333f4d] shadow-[0_12px_32px_rgba(0,0,0,0.22)]"
    @submit.prevent="emit('submit')"
  >
    <div class="flex items-center justify-between border-b border-[#e5e9ef] pb-2">
      <span class="font-semibold text-[#1f2937]">고급 검색</span>
      <button
        type="button"
        class="cursor-pointer text-[#7f8c9a] hover:text-[#1f2937]"
        @click="emit('close')"
      >
        <X class="h-3.5 w-3.5" />
      </button>
    </div>

    <div>
      <label class="mb-1 block text-[11.5px] font-medium text-[#5a6776]">키워드</label>
      <input v-model="keyword" type="text" class="dsm-input w-full" placeholder="파일 또는 폴더명" />
    </div>

    <label class="flex cursor-pointer items-center gap-2 text-[11.5px] text-[#333f4d]">
      <input v-model="recursive" type="checkbox" class="h-3.5 w-3.5 accent-[#0086e5]" />
      <span>하위 폴더 모두 포함</span>
    </label>

    <div>
      <label class="mb-1 block text-[11.5px] font-medium text-[#5a6776]">파일 유형</label>
      <select v-model="kind" class="dsm-select w-full">
        <option value="all">모두</option>
        <option value="dir">폴더</option>
        <option value="video">동영상</option>
        <option value="audio">오디오</option>
        <option value="image">이미지</option>
        <option value="code">문서 / 코드</option>
        <option value="archive">압축 파일</option>
      </select>
    </div>

    <div>
      <label class="mb-1 block text-[11.5px] font-medium text-[#5a6776]">수정한 날짜</label>
      <div class="grid grid-cols-2 gap-1.5">
        <input v-model="fromDate" type="date" class="dsm-input w-full !px-1.5 text-[11px]" />
        <input v-model="toDate" type="date" class="dsm-input w-full !px-1.5 text-[11px]" />
      </div>
    </div>

    <div>
      <label class="mb-1 block text-[11.5px] font-medium text-[#5a6776]">크기 (MB)</label>
      <div class="grid grid-cols-2 gap-1.5">
        <input v-model="minSizeMB" type="number" min="0" step="0.1" class="dsm-input w-full" placeholder="최소" />
        <input v-model="maxSizeMB" type="number" min="0" step="0.1" class="dsm-input w-full" placeholder="최대" />
      </div>
    </div>

    <div class="flex items-center justify-end gap-2 pt-1">
      <button type="button" class="dsm-btn" @click="emit('reset')">
        초기화
      </button>
      <button type="submit" class="dsm-btn dsm-btn-primary">
        검색
      </button>
    </div>
  </form>
</template>
