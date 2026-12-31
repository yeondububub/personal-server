<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, Folder, FolderInput, X } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useTasksStore } from '../../stores/tasks'
import type { FileEntry, MountRoot } from '../../types/api'
import { emitDsmFilesChanged } from '../../utils/fileDrag'

const props = defineProps<{
  readonly open: boolean
  readonly items: readonly FileEntry[]
  readonly sourceRootId: string
  readonly sourceRelPath: string
  readonly roots: readonly MountRoot[]
  readonly showHiddenFiles: boolean
}>()

const emit = defineEmits<{
  close: []
  moved: []
}>()

const tasksStore = useTasksStore()

const destRootId = ref('')
const destRelPath = ref('')
const destFolders = ref<readonly FileEntry[]>([])
const destLoading = ref(false)
const submitting = ref(false)
const moveError = ref('')

const writableRoots = computed(() => props.roots.filter((r) => !r.readOnly))

const destBreadcrumbs = computed(() => {
  if (!destRelPath.value) return []
  const parts = destRelPath.value.split('/').filter(Boolean)
  return parts.map((name, idx) => ({
    name,
    relPath: parts.slice(0, idx + 1).join('/'),
  }))
})

const destRootName = computed(
  () => props.roots.find((r) => r.id === destRootId.value)?.name ?? destRootId.value,
)

async function loadDestFolders(rootId: string, relPath: string): Promise<void> {
  destRootId.value = rootId
  destRelPath.value = relPath
  destLoading.value = true
  moveError.value = ''
  try {
    const res = await api.listFiles({ rootId, relPath })
    const movingDirSet = new Set(
      props.items
        .filter((item) => item.isDir)
        .map((item) => `${props.sourceRootId}:${item.relPath}`),
    )
    destFolders.value = res.entries.filter(
      (e) =>
        e.isDir &&
        e.name !== '#recycle' &&
        (props.showHiddenFiles || !e.name.startsWith('.')) &&
        !movingDirSet.has(`${rootId}:${e.relPath}`),
    )
  } catch (err) {
    destFolders.value = []
    moveError.value = err instanceof Error ? err.message : '폴더 목록을 불러오지 못했습니다.'
  } finally {
    destLoading.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    moveError.value = ''
    const initialRoot =
      writableRoots.value.find((r) => r.id === props.sourceRootId)?.id ??
      writableRoots.value[0]?.id ??
      props.sourceRootId
    const initialPath = initialRoot === props.sourceRootId ? props.sourceRelPath : ''
    void loadDestFolders(initialRoot, initialPath)
  },
)

function goUpDest(): void {
  if (!destRelPath.value) return
  const idx = destRelPath.value.lastIndexOf('/')
  const parent = idx > 0 ? destRelPath.value.slice(0, idx) : ''
  void loadDestFolders(destRootId.value, parent)
}

async function submitMove(): Promise<void> {
  if (submitting.value || props.items.length === 0 || !destRootId.value) return
  const fromRootId = props.sourceRootId
  const toRootId = destRootId.value
  const toDirRel = destRelPath.value

  const itemsToMove = props.items.filter((item) => {
    if (fromRootId !== toRootId) return true
    const idx = item.relPath.lastIndexOf('/')
    const itemParent = idx > 0 ? item.relPath.slice(0, idx) : ''
    return itemParent !== toDirRel
  })
  if (itemsToMove.length === 0) {
    moveError.value = '선택한 항목이 이미 해당 폴더에 있습니다. 다른 대상 폴더를 선택하세요.'
    return
  }

  submitting.value = true
  moveError.value = ''
  const title =
    itemsToMove.length === 1
      ? `이동 (${itemsToMove[0]?.name ?? ''})`
      : `${itemsToMove.length}개 항목 이동`
  const taskId = tasksStore.startTask({
    kind: 'move',
    title,
    detail: `→ ${destRootName.value}${toDirRel ? '/' + toDirRel : ''}`,
    progress: 0,
  })

  try {
    for (let i = 0; i < itemsToMove.length; i += 1) {
      const item = itemsToMove[i]
      if (!item) continue
      await api.moveEntry({
        fromRootId,
        fromRel: item.relPath,
        toRootId,
        toDirRel,
      })
      tasksStore.updateTask(taskId, {
        progress: Math.round(((i + 1) / itemsToMove.length) * 100),
      })
    }
    tasksStore.finishTask(taskId, `${itemsToMove.length}개 이동 완료`)
    emit('moved')
    emit('close')
    const changed = fromRootId === toRootId ? [fromRootId] : [fromRootId, toRootId]
    emitDsmFilesChanged(changed)
  } catch (err) {
    const msg = err instanceof Error ? err.message : '항목 이동에 실패했습니다.'
    moveError.value = msg
    tasksStore.failTask(taskId, msg)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-[1300] flex items-center justify-center bg-black/40 p-4"
      @click.self="emit('close')"
    >
      <div class="flex max-h-[calc(100vh-32px)] w-full max-w-lg flex-col overflow-hidden rounded-[5px] border border-[#c6ced9] bg-white text-[#333f4d] shadow-xl">
        <div class="flex shrink-0 items-center justify-between border-b border-[#e5e9ef] bg-white px-4 py-3 text-[13px] font-semibold text-[#2b3643]">
          <div class="flex items-center gap-2">
            <FolderInput class="h-4 w-4 text-[#0086e5]" />
            <span>
              {{ items.length > 1 ? `${items.length}개 항목 이동` : `'${items[0]?.name ?? ''}' 이동` }}
            </span>
          </div>
          <button
            type="button"
            class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-[4px] text-[#7f8c9a] hover:bg-[#eef2f6]"
            @click="emit('close')"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>

        <div class="flex min-h-0 flex-1 flex-col gap-3 p-4 text-[12px]">
          <div v-if="moveError" class="rounded-[4px] border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[#be123c]">
            {{ moveError }}
          </div>

          <div>
            <div class="mb-1 text-[11px] font-semibold text-[#5a6776]">공유 폴더</div>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="r in writableRoots"
                :key="r.id"
                type="button"
                class="cursor-pointer rounded-[4px] border px-2.5 py-1 text-[11.5px] transition-colors"
                :class="
                  destRootId === r.id
                    ? 'border-[#0086e5] bg-[#e7f3ff] font-semibold text-[#005fa8]'
                    : 'border-[#dce2ea] bg-[#f8fafc] text-[#333f4d] hover:bg-[#eef2f6]'
                "
                @click="loadDestFolders(r.id, '')"
              >
                {{ r.name }}
              </button>
            </div>
          </div>

          <div class="flex items-center gap-1 overflow-x-auto rounded-[4px] border border-[#dce2ea] bg-[#f8fafc] px-2.5 py-1.5 text-[11.5px]">
            <button
              type="button"
              class="shrink-0 cursor-pointer font-medium text-[#0070e0] hover:underline"
              @click="loadDestFolders(destRootId, '')"
            >
              {{ destRootName }}
            </button>
            <template v-for="crumb in destBreadcrumbs" :key="crumb.relPath">
              <ChevronRight class="h-3 w-3 shrink-0 text-[#94a3b8]" />
              <button
                type="button"
                class="shrink-0 cursor-pointer text-[#333f4d] hover:text-[#0070e0] hover:underline"
                @click="loadDestFolders(destRootId, crumb.relPath)"
              >
                {{ crumb.name }}
              </button>
            </template>
          </div>

          <div class="min-h-[180px] flex-1 overflow-y-auto rounded-[4px] border border-[#dce2ea] bg-white">
            <button
              v-if="destRelPath"
              type="button"
              class="flex w-full cursor-pointer items-center gap-2 border-b border-[#f1f5f9] px-3 py-2 text-left text-[#5a6776] hover:bg-[#f4f7fa]"
              @click="goUpDest"
            >
              <ChevronLeft class="h-3.5 w-3.5" />
              <span>상위 폴더로 (..)</span>
            </button>

            <div v-if="destLoading" class="py-10 text-center text-[#7f8c9a]">
              폴더 목록을 불러오는 중...
            </div>
            <div v-else-if="destFolders.length === 0" class="py-10 text-center text-[#7f8c9a]">
              하위 폴더가 없습니다. 이 위치로 이동할 수 있습니다.
            </div>
            <div v-else class="divide-y divide-[#f1f5f9]">
              <button
                v-for="folder in destFolders"
                :key="folder.relPath"
                type="button"
                class="flex w-full cursor-pointer items-center justify-between gap-2 px-3 py-2 text-left hover:bg-[#e7f3ff]"
                @click="loadDestFolders(destRootId, folder.relPath)"
              >
                <span class="flex min-w-0 items-center gap-2">
                  <Folder class="h-4 w-4 shrink-0 text-[#f5a623]" />
                  <span class="truncate text-[#1f2937]">{{ folder.name }}</span>
                </span>
                <ChevronRight class="h-3.5 w-3.5 shrink-0 text-[#94a3b8]" />
              </button>
            </div>
          </div>
        </div>

        <div class="flex shrink-0 items-center justify-between gap-2 border-t border-[#e5e9ef] bg-white px-4 py-2.5">
          <span class="truncate text-[11px] text-[#5a6776]">
            대상: {{ destRootName }}{{ destRelPath ? '/' + destRelPath : '' }}
          </span>
          <div class="flex shrink-0 items-center gap-2">
            <button type="button" class="dsm-btn !rounded-full !px-4" @click="emit('close')">
              취소
            </button>
            <button
              type="button"
              class="dsm-btn dsm-btn-primary !rounded-full !px-5"
              :disabled="submitting || destLoading || !destRootId"
              @click="submitMove"
            >
              {{ submitting ? '이동 중...' : '여기로 이동' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>
