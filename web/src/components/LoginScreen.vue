<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useAuthStore } from '../stores/auth'
import { useSettingsStore } from '../stores/settings'
import DsmWallpaper from './desktop/DsmWallpaper.vue'

const authStore = useAuthStore()
const settingsStore = useSettingsStore()

const username = ref('')
const password = ref('')
const totpCode = ref('')
const totpStep = ref(false)
const totpInputRef = ref<HTMLInputElement | null>(null)
const submitting = ref(false)
const errorMessage = ref('')

async function handleSubmit(): Promise<void> {
  if (!username.value.trim() || !password.value) {
    errorMessage.value = '아이디와 비밀번호를 입력하세요.'
    return
  }
  if (totpStep.value && totpCode.value.trim().length < 6) {
    errorMessage.value = '6자리 2단계 인증 코드를 입력하세요.'
    return
  }
  submitting.value = true
  errorMessage.value = ''
  try {
    const result = await authStore.login({
      username: username.value.trim(),
      password: password.value,
      totpCode: totpStep.value ? totpCode.value.trim() : undefined,
    })
    if (result === 'totp_required') {
      totpStep.value = true
      totpCode.value = ''
      await nextTick()
      totpInputRef.value?.focus()
    }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '로그인에 실패했습니다.'
  } finally {
    submitting.value = false
  }
}

function handleBackToCredentials(): void {
  totpStep.value = false
  totpCode.value = ''
  errorMessage.value = ''
}
</script>

<template>
  <div class="relative flex h-full w-full items-center justify-center overflow-hidden bg-[#071e3d] p-4">
    <DsmWallpaper
      :theme="settingsStore.wallpaperPreset"
      :custom-url="settingsStore.wallpaperMode === 'custom' ? settingsStore.customWallpaperUrl : null"
    />

    <!-- Synology DSM 7 Signature Clean White Login Card -->
    <div
      class="relative z-10 w-[372px] max-w-full rounded-[8px] border border-white/60 bg-white/95 p-8 text-[#1f2937] shadow-[0_24px_64px_rgba(0,0,0,0.38)] backdrop-blur-xl"
    >
      <div class="mb-6">
        <h1 class="text-[21px] leading-tight font-bold tracking-tight text-[#111827]">
          {{ settingsStore.siteTitle }}
        </h1>
        <p class="mt-1 text-[12.5px] text-[#6b7280]">
          {{ totpStep ? '2단계 인증 코드 입력' : '계정에 로그인' }}
        </p>
      </div>

      <form class="space-y-4" @submit.prevent="handleSubmit">
        <template v-if="!totpStep">
          <div>
            <label class="mb-1.5 block text-[12px] font-medium text-[#4b5563]">계정</label>
            <input
              v-model="username"
              type="text"
              autocomplete="username"
              class="dsm-input !h-9.5 w-full !text-[13px]"
              placeholder="사용자 아이디"
            />
          </div>

          <div>
            <label class="mb-1.5 block text-[12px] font-medium text-[#4b5563]">비밀번호</label>
            <input
              v-model="password"
              type="password"
              autocomplete="current-password"
              class="dsm-input !h-9.5 w-full !text-[13px]"
              placeholder="비밀번호"
            />
          </div>
        </template>

        <template v-else>
          <div class="rounded-[5px] border border-[#b6dcfb] bg-[#e8f4fd] px-3 py-2 text-[12px] text-[#005fa8]">
            인증 앱(Google Authenticator 등)에 표시된 6자리 코드를 입력하세요.
          </div>

          <div>
            <label class="mb-1.5 block text-[12px] font-medium text-[#4b5563]">인증 코드 (OTP)</label>
            <input
              ref="totpInputRef"
              v-model="totpCode"
              type="text"
              inputmode="numeric"
              autocomplete="one-time-code"
              maxlength="8"
              class="dsm-input !h-10 w-full text-center font-mono !text-[16px] tracking-[0.25em]"
              placeholder="000000"
            />
          </div>
        </template>

        <div
          v-if="errorMessage"
          class="rounded-[5px] border border-[#f5c2c7] bg-[#fff5f5] px-3 py-2 text-[12px] font-medium text-[#cf223c]"
        >
          {{ errorMessage }}
        </div>

        <button
          type="submit"
          :disabled="submitting"
          class="flex h-9.5 w-full cursor-pointer items-center justify-center gap-2 rounded-[5px] bg-[#0086e5] px-4 text-[13px] font-semibold text-white shadow-[0_2px_8px_rgba(0,134,229,0.28)] transition-colors hover:bg-[#0072c6] disabled:cursor-not-allowed disabled:opacity-55"
        >
          <span>{{ submitting ? '확인 중...' : totpStep ? '인증 완료' : '로그인' }}</span>
          <svg
            v-if="!submitting"
            viewBox="0 0 16 16"
            class="h-3.5 w-3.5 shrink-0"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M3.5 8h9M8.5 4l4 4-4 4" />
          </svg>
        </button>

        <button
          v-if="totpStep"
          type="button"
          class="w-full cursor-pointer text-center text-[12px] text-[#6b7280] hover:text-[#111827]"
          @click="handleBackToCredentials"
        >
          다른 계정으로 로그인
        </button>
      </form>
    </div>

    <div class="pointer-events-none absolute bottom-5 left-6 z-10 select-none text-[12px] text-white/80">
      <div class="font-semibold tracking-tight text-white/92">{{ settingsStore.siteTitle }}</div>
    </div>
  </div>
</template>
