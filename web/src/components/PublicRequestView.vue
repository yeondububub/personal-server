<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { AlertCircle, CheckCircle2, Lock, Upload } from 'lucide-vue-next'
import { api } from '../api/client'
import type { PublicRequestState } from '../types/features'
import { formatBytes, formatDateTime } from '../utils/format'
import DsmAppIcon from './desktop/DsmAppIcon.vue'
import DsmWallpaper from './desktop/DsmWallpaper.vue'

const props = defineProps<{
  readonly token: string
}>()

type ViewState =
  | { readonly kind: 'loading' }
  | { readonly kind: 'error'; readonly message: string }
  | { readonly kind: 'ready'; readonly req: PublicRequestState }

const view = ref<ViewState>({ kind: 'loading' })
const passwordInput = ref('')
const unlockError = ref('')
const unlocking = ref(false)

const fileInputRef = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const uploadError = ref('')
const uploadedNames = ref<readonly string[]>([])
const dragOver = ref(false)

async function loadRequest(): Promise<void> {
  view.value = { kind: 'loading' }
  try {
    const req = await api.fetchPublicRequest(props.token)
    view.value = { kind: 'ready', req }
  } catch (err) {
    view.value = {
      kind: 'error',
      message: err instanceof Error ? err.message : '파일 요청 링크를 불러올 수 없습니다.',
    }
  }
}

async function handleUnlock(): Promise<void> {
  if (!passwordInput.value) {
    unlockError.value = '비밀번호를 입력하세요.'
    return
  }
  unlocking.value = true
  unlockError.value = ''
  try {
    await api.unlockPublicRequest({ token: props.token, password: passwordInput.value })
    passwordInput.value = ''
    await loadRequest()
  } catch (err) {
    unlockError.value = err instanceof Error ? err.message : '비밀번호가 일치하지 않습니다.'
  } finally {
    unlocking.value = false
  }
}

async function doUpload(fileList: FileList | readonly File[]): Promise<void> {
  const arr = Array.from(fileList)
  if (arr.length === 0 || uploading.value) return
  uploading.value = true
  uploadError.value = ''
  try {
    const names = await api.uploadToPublicRequest({ token: props.token, files: arr })
    uploadedNames.value = [...names, ...uploadedNames.value]
  } catch (err) {
    uploadError.value = err instanceof Error ? err.message : '파일 업로드에 실패했습니다.'
  } finally {
    uploading.value = false
  }
}

function handleFileChange(ev: Event): void {
  if (ev.target instanceof HTMLInputElement && ev.target.files) {
    void doUpload(ev.target.files)
    ev.target.value = ''
  }
}

function handleDrop(ev: DragEvent): void {
  ev.preventDefault()
  dragOver.value = false
  if (ev.dataTransfer?.files && ev.dataTransfer.files.length > 0) {
    void doUpload(ev.dataTransfer.files)
  }
}

onMounted(() => {
  void loadRequest()
})
</script>

<template>
  <div class="relative flex min-h-full w-full items-center justify-center overflow-y-auto bg-[#0b3b6e] p-4 sm:p-6">
    <DsmWallpaper theme="ocean" />

    <div
      v-if="view.kind === 'loading'"
      class="relative z-10 rounded-[8px] border border-slate-200/80 bg-white px-6 py-4 text-[13px] text-slate-600 shadow-2xl"
    >
      파일 요청 링크를 확인하는 중...
    </div>

    <div
      v-else-if="view.kind === 'error'"
      class="relative z-10 flex w-full max-w-md flex-col items-center gap-2.5 rounded-[8px] border border-slate-200/80 bg-white p-8 text-center text-slate-800 shadow-2xl"
    >
      <AlertCircle class="h-9 w-9 text-[#d92d4b]" />
      <h2 class="text-[15px] font-semibold text-[#1e293b]">링크에 접근할 수 없습니다</h2>
      <p class="text-[12px] text-[#64748b]">{{ view.message }}</p>
    </div>

    <div
      v-else-if="view.req.kind === 'locked'"
      class="relative z-10 w-full max-w-sm rounded-[8px] border border-slate-200/80 bg-white p-6 text-slate-800 shadow-2xl"
    >
      <div class="mb-5 flex items-center gap-3">
        <div class="relative shrink-0">
          <DsmAppIcon app-id="file-station" size="md" />
          <span class="absolute -right-1 -bottom-1 flex h-4.5 w-4.5 items-center justify-center rounded-full border border-white bg-[#1e293b] text-white">
            <Lock class="h-2.5 w-2.5" />
          </span>
        </div>
        <div class="min-w-0">
          <h2 class="truncate text-[14px] font-semibold text-[#1e293b]">{{ view.req.title }}</h2>
          <p class="mt-0.5 text-[11.5px] text-[#64748b]">비밀번호 보호 · 만료 {{ formatDateTime(view.req.expiresAt) }}</p>
        </div>
      </div>

      <form class="space-y-3" @submit.prevent="handleUnlock">
        <input
          v-model="passwordInput"
          type="password"
          placeholder="비밀번호 입력"
          class="dsm-input !h-9 w-full !text-[13px]"
        />
        <p v-if="unlockError" class="text-[12px] font-medium text-[#c81e3a]">{{ unlockError }}</p>
        <button type="submit" :disabled="unlocking" class="dsm-btn dsm-btn-primary !h-9 w-full !text-[13px]">
          {{ unlocking ? '확인 중...' : '잠금 해제' }}
        </button>
      </form>
    </div>

    <div
      v-else
      class="relative z-10 w-full max-w-xl rounded-[8px] border border-slate-200/80 bg-white p-6 text-slate-800 shadow-2xl"
    >
      <div class="mb-4 flex items-center gap-3 border-b border-[#dce2ea] pb-4">
        <DsmAppIcon app-id="file-station" size="md" />
        <div class="min-w-0">
          <h1 class="truncate text-[15px] font-semibold text-[#1e293b]">{{ view.req.title }}</h1>
          <p class="mt-0.5 text-[12px] text-[#64748b]">
            파일당 최대 {{ view.req.maxBytes > 0 ? formatBytes(view.req.maxBytes) : '2 GB' }}
            · 만료 {{ formatDateTime(view.req.expiresAt) }}
          </p>
        </div>
      </div>

      <input ref="fileInputRef" type="file" multiple class="hidden" @change="handleFileChange" />

      <div
        class="flex cursor-pointer flex-col items-center justify-center rounded-[8px] border-2 border-dashed px-6 py-10 text-center transition-colors"
        :class="
          dragOver
            ? 'border-[#0086e5] bg-[#e7f3ff]'
            : 'border-[#cbd5e1] bg-[#f8fafc] hover:border-[#0086e5] hover:bg-[#f0f7ff]'
        "
        @click="fileInputRef?.click()"
        @dragover.prevent="dragOver = true"
        @dragleave="dragOver = false"
        @drop="handleDrop"
      >
        <Upload class="mb-2.5 h-8 w-8 text-[#0086e5]" />
        <p class="text-[13.5px] font-semibold text-[#1e293b]">
          {{ uploading ? '파일을 업로드하는 중...' : '여기를 클릭하거나 파일을 끌어다 놓으세요' }}
        </p>
        <p class="mt-1 text-[12px] text-[#64748b]">여러 개의 파일을 한 번에 업로드할 수 있습니다.</p>
      </div>

      <p v-if="uploadError" class="mt-3 rounded bg-[#fff1f2] px-3 py-2 text-[12px] font-medium text-[#be123c]">
        {{ uploadError }}
      </p>

      <div v-if="uploadedNames.length > 0" class="mt-4 space-y-1.5">
        <div class="text-[12px] font-semibold text-[#15803d]">업로드 완료 ({{ uploadedNames.length }}개)</div>
        <ul class="max-h-40 space-y-1 overflow-y-auto rounded-[5px] border border-[#bbf7d0] bg-[#f0fdf4] p-2.5 text-[12px] text-[#166534]">
          <li v-for="(name, idx) in uploadedNames" :key="`${name}-${idx}`" class="flex items-center gap-1.5 truncate">
            <CheckCircle2 class="h-3.5 w-3.5 shrink-0 text-[#16a34a]" />
            <span class="truncate">{{ name }}</span>
          </li>
        </ul>
      </div>
    </div>

    <div class="pointer-events-none absolute bottom-4 left-6 z-10 select-none text-[11.5px] text-white/75">
      File Request · Personal NAS
    </div>
  </div>
</template>
