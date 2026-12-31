<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { X } from 'lucide-vue-next'
import type { DialogState } from './fileStationHelpers'

const props = defineProps<{
  readonly dialog: DialogState
  readonly untitledFolderPlaceholder: string
  readonly isInRecycleBin: boolean
}>()

const permanentDelete = defineModel<boolean>('permanentDelete', { required: true })

const emit = defineEmits<{
  close: []
  submit: []
  'update:value': [value: string]
}>()

const inputRef = ref<HTMLInputElement | null>(null)

watch(
  () => props.dialog.kind,
  (kind) => {
    if (kind !== 'mkdir' && kind !== 'new-file' && kind !== 'rename') return
    void nextTick(() => {
      const el = inputRef.value
      if (!el) return
      el.focus()
      if (kind === 'rename') {
        const val = el.value
        const dot = val.lastIndexOf('.')
        if (dot > 0) {
          el.setSelectionRange(0, dot)
        } else {
          el.select()
        }
      }
    })
  },
)

function onInput(ev: Event): void {
  if (ev.target instanceof HTMLInputElement) {
    emit('update:value', ev.target.value)
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="dialog.kind !== 'none'"
      class="fixed inset-0 z-[1300] flex items-center justify-center bg-black/40 p-4"
      @click.self="emit('close')"
    >
      <form
        class="w-full max-w-sm overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-xl"
        @submit.prevent="emit('submit')"
      >
        <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-white px-4 py-3 text-[13px] font-semibold text-[#2b3643]">
          <span>
            <template v-if="dialog.kind === 'mkdir'">새 폴더 생성</template>
            <template v-else-if="dialog.kind === 'new-file'">새 텍스트 파일 생성</template>
            <template v-else-if="dialog.kind === 'rename'">이름 변경</template>
            <template v-else>삭제 확인</template>
          </span>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] text-[#7f8c9a] hover:bg-[#eef2f6] hover:text-[#2b3643]"
            @click="emit('close')"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="p-4">
          <template v-if="dialog.kind === 'mkdir' || dialog.kind === 'new-file' || dialog.kind === 'rename'">
            <label class="mb-1.5 block text-[12px] font-medium text-[#5a6776]">이름</label>
            <input
              ref="inputRef"
              :value="dialog.value"
              type="text"
              class="dsm-input w-full"
              :placeholder="
                dialog.kind === 'mkdir'
                  ? untitledFolderPlaceholder
                  : dialog.kind === 'new-file'
                    ? 'example.yaml'
                    : '이름 입력'
              "
              @input="onInput"
            />
          </template>
          <div v-else class="space-y-3 text-[12.5px] leading-relaxed text-[#333f4d]">
            <p>
              <template v-if="dialog.entries.length === 1">
                선택한 <strong class="font-semibold text-[#1f2937]">{{ dialog.entries[0]?.name }}</strong> 항목을
                {{ permanentDelete || isInRecycleBin ? '영구 삭제하시겠습니까?' : '휴지통(#recycle)으로 이동하시겠습니까?' }}
              </template>
              <template v-else>
                선택한 <strong class="font-semibold text-[#1f2937]">{{ dialog.entries.length }}개 항목</strong>을
                {{ permanentDelete || isInRecycleBin ? '영구 삭제하시겠습니까?' : '휴지통(#recycle)으로 이동하시겠습니까?' }}
              </template>
            </p>
            <label v-if="!isInRecycleBin" class="flex cursor-pointer items-center gap-2 text-[11.5px] text-[#5a6776]">
              <input v-model="permanentDelete" type="checkbox" class="h-3.5 w-3.5 accent-[#e0314b]" />
              <span>휴지통을 거치지 않고 즉시 영구 삭제</span>
            </label>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 border-t border-[#e5e9ef] bg-white px-4 py-3">
          <button type="button" class="dsm-btn !rounded-full !px-4" @click="emit('close')">
            취소
          </button>
          <button
            type="submit"
            :class="dialog.kind === 'delete' ? 'dsm-btn dsm-btn-danger-solid !rounded-full !px-5' : 'dsm-btn dsm-btn-primary !rounded-full !px-5'"
          >
            {{ dialog.kind === 'delete' ? '삭제' : '확인' }}
          </button>
        </div>
      </form>
    </div>
  </Teleport>
</template>
