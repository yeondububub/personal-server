<script setup lang="ts">
import { ref, watch } from 'vue'
import { Film, X } from 'lucide-vue-next'
import { api } from '../../api/client'
import type { FileStatInfo, MediaInfo } from '../../types/api'
import { formatBytes, formatDateTime, formatDuration } from '../../utils/format'
import { iconBadgeClass, iconForKind } from './fileStationHelpers'

const props = defineProps<{
  readonly open: boolean
  readonly rootId: string
  readonly relPath: string
  readonly readOnly: boolean
}>()

const emit = defineEmits<{
  close: []
  error: [message: string]
  convert: [target: { readonly relPath: string; readonly name: string }]
}>()

const loading = ref(false)
const info = ref<FileStatInfo | null>(null)
const mediaInfo = ref<MediaInfo | null>(null)

watch(
  () => [props.open, props.rootId, props.relPath] as const,
  async ([isOpen, rootId, relPath]) => {
    if (!isOpen || !rootId) return
    loading.value = true
    info.value = null
    mediaInfo.value = null
    try {
      const stat = await api.statFile({ rootId, relPath })
      info.value = stat
      if (!stat.isDir && stat.kind === 'video') {
        try {
          mediaInfo.value = await api.fetchMediaInfo({ rootId, relPath })
        } catch {
          mediaInfo.value = null
        }
      }
    } catch (err) {
      emit('error', err instanceof Error ? err.message : '속성 조회에 실패했습니다.')
      emit('close')
    } finally {
      loading.value = false
    }
  },
)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[1300] flex items-center justify-center bg-black/40 p-4"
      @click.self="emit('close')"
    >
      <div class="flex max-h-[calc(100vh-32px)] w-full max-w-md flex-col overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-xl">
        <div class="flex items-center justify-between border-b border-[#e5e9ef] bg-white px-4 py-3 text-[13px] font-semibold text-[#2b3643]">
          <span>속성</span>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] text-[#7f8c9a] hover:bg-[#eef2f6]"
            @click="emit('close')"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto p-4">
          <div v-if="loading" class="py-8 text-center text-[#7f8c9a]">속성 정보를 계산하는 중...</div>
          <div v-else-if="info" class="space-y-2.5 text-[12px]">
            <div class="flex items-center gap-2.5 border-b border-[#eef2f6] pb-3">
              <component
                :is="iconForKind(info.kind)"
                class="h-6 w-6 shrink-0"
                :class="iconBadgeClass(info.kind, info.name)"
              />
              <div class="min-w-0">
                <div class="truncate text-[13.5px] font-semibold text-[#1f2937]">{{ info.name }}</div>
                <div class="text-[11px] text-[#7f8c9a]">{{ info.isDir ? '폴더' : info.kind.toUpperCase() }}</div>
              </div>
            </div>
            <div class="grid grid-cols-3 gap-y-2">
              <span class="text-[#5a6776]">위치</span>
              <span class="col-span-2 break-all font-mono text-[#1f2937]">
                /{{ info.rootName }}{{ info.relPath ? `/${info.relPath}` : '' }}
              </span>
              <span class="text-[#5a6776]">크기</span>
              <span class="col-span-2 tabular-nums font-medium text-[#1f2937]">
                {{ formatBytes(info.totalBytes) }} ({{ info.totalBytes.toLocaleString() }} 바이트)
              </span>
              <template v-if="info.isDir">
                <span class="text-[#5a6776]">포함 항목</span>
                <span class="col-span-2 tabular-nums text-[#1f2937]">
                  파일 {{ info.fileCount.toLocaleString() }}개 · 폴더 {{ info.dirCount.toLocaleString() }}개
                </span>
              </template>
              <span class="text-[#5a6776]">수정한 날짜</span>
              <span class="col-span-2 tabular-nums text-[#1f2937]">{{ formatDateTime(info.modTime) }}</span>
              <span class="text-[#5a6776]">권한</span>
              <span class="col-span-2 font-mono text-[#1f2937]">
                {{ info.mode }} {{ info.readOnly ? '(읽기 전용)' : '' }}
              </span>
              <template v-if="mediaInfo">
                <span class="col-span-3 mt-1 border-t border-[#eef2f6] pt-2 text-[11px] font-semibold text-[#0086e5]">
                  미디어 정보
                </span>
                <span class="text-[#5a6776]">비디오 코덱</span>
                <span class="col-span-2 font-mono font-medium text-[#1f2937]">
                  {{ mediaInfo.videoCodec ? mediaInfo.videoCodec.toUpperCase() : '-' }}
                </span>
                <span class="text-[#5a6776]">오디오 코덱</span>
                <span class="col-span-2 font-mono font-medium text-[#1f2937]">
                  {{ mediaInfo.audioCodec ? mediaInfo.audioCodec.toUpperCase() : '-' }}
                </span>
                <span class="text-[#5a6776]">재생 시간</span>
                <span class="col-span-2 tabular-nums text-[#1f2937]">
                  {{ mediaInfo.durationSec > 0 ? formatDuration(mediaInfo.durationSec) : '-' }}
                </span>
                <span class="text-[#5a6776]">재생 방식</span>
                <span class="col-span-2 text-[#1f2937]">
                  {{ mediaInfo.playbackMode === 'direct' ? 'Direct Play' : 'HLS 트랜스코딩' }}
                </span>
                <div v-if="!readOnly" class="col-span-3 pt-2">
                  <button
                    type="button"
                    class="dsm-btn dsm-btn-primary w-full justify-center"
                    @click="
                      emit('close');
                      emit('convert', { relPath: info.relPath, name: info.name })
                    "
                  >
                    <Film class="h-3.5 w-3.5" />
                    <span>Direct Play용 MP4 (H.264/AAC)로 변환</span>
                  </button>
                </div>
              </template>
            </div>
          </div>
        </div>

        <div class="flex shrink-0 justify-end border-t border-[#e5e9ef] bg-white px-4 py-2.5">
          <button type="button" class="dsm-btn !rounded-full !px-5" @click="emit('close')">확인</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
