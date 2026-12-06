<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { FolderLock, KeyRound, Plus, RefreshCw, Shield, Trash2, UserPlus, Users } from 'lucide-vue-next'
import { api } from '../../api/client'
import { useAuthStore } from '../../stores/auth'
import { useConfirmStore } from '../../stores/confirm'
import type { ManagedUser, MountPerm, MountRoot, UserRole } from '../../types/api'

const authStore = useAuthStore()
const confirmStore = useConfirmStore()

const loading = ref(false)
const busy = ref(false)
const error = ref('')
const notice = ref('')
const users = ref<readonly ManagedUser[]>([])
const roots = ref<readonly MountRoot[]>([])

// Create user form
const createOpen = ref(false)
const newUsername = ref('')
const newPassword = ref('')
const newRole = ref<UserRole>('user')

// Permissions editor
const editingPermUser = ref<ManagedUser | null>(null)
const permDraft = ref<Record<string, MountPerm>>({})

// Password reset
const resetUser = ref<ManagedUser | null>(null)
const resetPasswordInput = ref('')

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
    const [userList, rootList] = await Promise.all([api.listUsers(), api.fetchRoots()])
    users.value = userList
    roots.value = rootList
  } catch (err) {
    error.value = err instanceof Error ? err.message : '사용자 목록을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleCreateUser(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await api.createUser({
      username: newUsername.value.trim(),
      password: newPassword.value,
      role: newRole.value,
    })
    newUsername.value = ''
    newPassword.value = ''
    newRole.value = 'user'
    createOpen.value = false
    await refresh()
    showNotice('새 사용자가 생성되었습니다.')
  } catch (err) {
    error.value = err instanceof Error ? err.message : '사용자 생성에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleChangeRole(u: ManagedUser, role: UserRole): Promise<void> {
  if (busy.value || u.role === role) return
  busy.value = true
  error.value = ''
  try {
    await api.updateUser(u.id, { role })
    await refresh()
    showNotice(`${u.username} 계정의 역할이 변경되었습니다.`)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '역할 변경에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

function openPermEditor(u: ManagedUser): void {
  editingPermUser.value = u
  const draft: Record<string, MountPerm> = {}
  for (const r of roots.value) {
    draft[r.id] = u.permissions[r.id] ?? 'none'
  }
  permDraft.value = draft
}

async function handleSavePerms(): Promise<void> {
  if (!editingPermUser.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await api.setUserPermissions(editingPermUser.value.id, permDraft.value)
    editingPermUser.value = null
    await refresh()
    showNotice('폴더 접근 권한이 저장되었습니다.')
  } catch (err) {
    error.value = err instanceof Error ? err.message : '권한 저장에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleResetPassword(): Promise<void> {
  if (!resetUser.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await api.updateUser(resetUser.value.id, { password: resetPasswordInput.value })
    const name = resetUser.value.username
    resetUser.value = null
    resetPasswordInput.value = ''
    showNotice(`${name} 계정의 비밀번호가 초기화되었습니다.`)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '비밀번호 초기화에 실패했습니다.'
  } finally {
    busy.value = false
  }
}

async function handleDeleteUser(u: ManagedUser): Promise<void> {
  if (busy.value) return
  const ok = await confirmStore.ask({
    title: '사용자 삭제',
    message: `사용자 '${u.username}' 계정을 삭제하시겠습니까?`,
    confirmText: '삭제',
    danger: true,
  })
  if (!ok) return
  busy.value = true
  error.value = ''
  try {
    await api.deleteUser(u.id)
    await refresh()
    showNotice(`${u.username} 계정이 삭제되었습니다.`)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '사용자 삭제에 실패했습니다.'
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
        <h3 class="text-[16px] font-semibold text-slate-900">사용자 및 권한</h3>
        <p class="mt-0.5 text-[12px] text-slate-500">
          다중 사용자 계정, 관리자/일반 사용자 역할 및 공유 폴더별 읽기·쓰기 권한을 관리합니다.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg bg-[#0070e0] px-3 py-1.5 text-[12px] font-semibold text-white hover:bg-[#005ec0]"
          @click="createOpen = !createOpen"
        >
          <UserPlus class="h-3.5 w-3.5" />
          사용자 추가
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-[12px] font-medium text-slate-700 hover:bg-slate-50"
          :disabled="loading"
          @click="refresh"
        >
          <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
        </button>
      </div>
    </div>

    <div v-if="error" class="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-[12px] text-red-700">
      {{ error }}
    </div>
    <div v-if="notice" class="rounded-lg border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-[12px] text-emerald-700">
      {{ notice }}
    </div>

    <!-- Create User Panel -->
    <div v-if="createOpen" class="rounded-xl border border-sky-200 bg-sky-50/50 p-4">
      <div class="mb-3 flex items-center gap-2 text-[13px] font-semibold text-slate-900">
        <Plus class="h-4 w-4 text-sky-600" />
        새 사용자 생성
      </div>
      <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-4">
        <input
          v-model="newUsername"
          type="text"
          placeholder="아이디 (영문/숫자 2~32자)"
          class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px] text-slate-800"
        />
        <input
          v-model="newPassword"
          type="password"
          placeholder="초기 비밀번호 (8자 이상)"
          class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px] text-slate-800"
        />
        <select
          v-model="newRole"
          class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px] text-slate-800"
        >
          <option value="user">일반 사용자 (User)</option>
          <option value="admin">관리자 (Admin)</option>
        </select>
        <div class="flex gap-2">
          <button
            type="button"
            class="flex-1 rounded-lg bg-[#0070e0] px-3 py-2 text-[12px] font-semibold text-white hover:bg-[#005ec0] disabled:opacity-50"
            :disabled="busy"
            @click="handleCreateUser"
          >
            생성
          </button>
          <button
            type="button"
            class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px] text-slate-600 hover:bg-slate-50"
            @click="createOpen = false"
          >
            취소
          </button>
        </div>
      </div>
    </div>

    <!-- Users Table -->
    <div class="rounded-xl border border-slate-200 bg-white">
      <div class="flex items-center gap-2 border-b border-slate-100 px-4 py-3 text-[13px] font-semibold text-slate-800">
        <Users class="h-4 w-4 text-sky-600" />
        등록된 사용자 ({{ users.length }})
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left text-[12px]">
          <thead class="border-b border-slate-100 bg-slate-50 text-[11px] font-semibold text-slate-500">
            <tr>
              <th class="px-4 py-2.5">아이디</th>
              <th class="px-3 py-2.5">역할</th>
              <th class="px-3 py-2.5">2단계 인증</th>
              <th class="px-3 py-2.5">폴더 권한</th>
              <th class="px-4 py-2.5 text-right">관리</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="u in users" :key="u.id" class="hover:bg-slate-50/70">
              <td class="px-4 py-2.5 font-semibold text-slate-900">
                {{ u.username }}
                <span
                  v-if="u.username === authStore.username"
                  class="ml-1.5 rounded bg-sky-100 px-1.5 py-0.5 text-[10px] font-medium text-sky-700"
                >
                  현재 계정
                </span>
              </td>
              <td class="px-3 py-2.5">
                <select
                  :value="u.role"
                  class="rounded border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-700"
                  :disabled="busy || u.username === authStore.username"
                  @change="handleChangeRole(u, ($event.target as HTMLSelectElement).value as UserRole)"
                >
                  <option value="admin">관리자</option>
                  <option value="user">일반 사용자</option>
                </select>
              </td>
              <td class="px-3 py-2.5">
                <span
                  class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                  :class="u.totpEnabled ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'"
                >
                  {{ u.totpEnabled ? '사용 중' : '미설정' }}
                </span>
              </td>
              <td class="px-3 py-2.5">
                <span v-if="u.role === 'admin'" class="inline-flex items-center gap-1 text-[11px] text-sky-700">
                  <Shield class="h-3.5 w-3.5" />
                  전체 접근 (관리자)
                </span>
                <button
                  v-else
                  type="button"
                  class="inline-flex items-center gap-1 rounded border border-slate-200 bg-white px-2 py-1 text-[11px] font-medium text-slate-700 hover:bg-slate-50"
                  @click="openPermEditor(u)"
                >
                  <FolderLock class="h-3.5 w-3.5 text-amber-600" />
                  폴더 권한 설정
                </button>
              </td>
              <td class="px-4 py-2.5 text-right">
                <div class="inline-flex items-center gap-1">
                  <button
                    type="button"
                    class="rounded p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-800"
                    title="비밀번호 초기화"
                    @click="
                      resetUser = u;
                      resetPasswordInput = ''
                    "
                  >
                    <KeyRound class="h-3.5 w-3.5" />
                  </button>
                  <button
                    type="button"
                    class="rounded p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600 disabled:opacity-30"
                    :disabled="busy || u.username === authStore.username"
                    title="계정 삭제"
                    @click="handleDeleteUser(u)"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Folder Permissions Modal -->
    <div
      v-if="editingPermUser"
      class="rounded-xl border border-amber-200 bg-amber-50/40 p-4"
    >
      <div class="mb-3 flex items-center justify-between">
        <div class="text-[13px] font-semibold text-slate-900">
          {{ editingPermUser.username }} · 공유 폴더 접근 권한
        </div>
        <button
          type="button"
          class="text-[12px] text-slate-500 hover:text-slate-800"
          @click="editingPermUser = null"
        >
          닫기
        </button>
      </div>
      <div class="space-y-2">
        <div
          v-for="r in roots"
          :key="r.id"
          class="flex items-center justify-between rounded-lg border border-slate-200 bg-white px-3.5 py-2"
        >
          <div>
            <div class="text-[12px] font-semibold text-slate-800">{{ r.name }}</div>
            <div class="font-mono text-[11px] text-slate-400">{{ r.id }}</div>
          </div>
          <div class="flex items-center gap-1.5">
            <button
              v-for="opt in [
                { val: 'rw', label: '읽기/쓰기' },
                { val: 'ro', label: '읽기 전용' },
                { val: 'none', label: '접근 금지' },
              ] as const"
              :key="opt.val"
              type="button"
              class="rounded-md px-2.5 py-1 text-[11px] font-medium transition"
              :class="
                permDraft[r.id] === opt.val
                  ? opt.val === 'rw'
                    ? 'bg-emerald-600 text-white'
                    : opt.val === 'ro'
                      ? 'bg-sky-600 text-white'
                      : 'bg-slate-700 text-white'
                  : 'border border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100'
              "
              @click="permDraft[r.id] = opt.val"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>
      </div>
      <div class="mt-3 flex justify-end gap-2">
        <button
          type="button"
          class="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-[12px] text-slate-600"
          @click="editingPermUser = null"
        >
          취소
        </button>
        <button
          type="button"
          class="rounded-lg bg-[#0070e0] px-3.5 py-1.5 text-[12px] font-semibold text-white hover:bg-[#005ec0]"
          :disabled="busy"
          @click="handleSavePerms"
        >
          권한 저장
        </button>
      </div>
    </div>

    <!-- Password Reset Panel -->
    <div v-if="resetUser" class="rounded-xl border border-slate-200 bg-slate-50 p-4">
      <div class="mb-2 text-[13px] font-semibold text-slate-900">
        {{ resetUser.username }} 비밀번호 초기화
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <input
          v-model="resetPasswordInput"
          type="password"
          placeholder="새 비밀번호 (8자 이상)"
          class="min-w-[220px] flex-1 rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px]"
        />
        <button
          type="button"
          class="rounded-lg bg-[#0070e0] px-3.5 py-2 text-[12px] font-semibold text-white hover:bg-[#005ec0]"
          :disabled="busy || resetPasswordInput.length < 8"
          @click="handleResetPassword"
        >
          변경 적용
        </button>
        <button
          type="button"
          class="rounded-lg border border-slate-200 bg-white px-3 py-2 text-[12px] text-slate-600"
          @click="resetUser = null"
        >
          취소
        </button>
      </div>
    </div>
  </div>
</template>
