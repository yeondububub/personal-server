<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Bell, Check, Eye, EyeOff, RefreshCw, Save, Send } from 'lucide-vue-next'
import { api } from '../../api/client'
import type { NotificationWebhookConfig, WebhookMinLevel } from '../../types/features'

const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const errorMessage = ref('')
const statusMessage = ref('')

const enabled = ref(false)
const minLevel = ref<WebhookMinLevel>('warning')
const discordEnabled = ref(false)
const discordWebhookUrl = ref('')
const showDiscordSecret = ref(false)
const telegramEnabled = ref(false)
const telegramBotToken = ref('')
const telegramChatId = ref('')
const showTelegramSecret = ref(false)

function buildPayload(): NotificationWebhookConfig {
  return {
    enabled: enabled.value,
    minLevel: minLevel.value,
    discordEnabled: discordEnabled.value,
    discordWebhookUrl: discordWebhookUrl.value.trim(),
    telegramEnabled: telegramEnabled.value,
    telegramBotToken: telegramBotToken.value.trim(),
    telegramChatId: telegramChatId.value.trim(),
  }
}

function applyConfig(cfg: NotificationWebhookConfig): void {
  enabled.value = cfg.enabled
  minLevel.value = cfg.minLevel
  discordEnabled.value = cfg.discordEnabled
  discordWebhookUrl.value = cfg.discordWebhookUrl
  telegramEnabled.value = cfg.telegramEnabled
  telegramBotToken.value = cfg.telegramBotToken
  telegramChatId.value = cfg.telegramChatId
}

async function loadConfig(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    const cfg = await api.fetchNotificationWebhooks()
    applyConfig(cfg)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '푸시 알림 설정을 불러오지 못했습니다.'
  } finally {
    loading.value = false
  }
}

async function handleSave(): Promise<void> {
  if (saving.value) return
  saving.value = true
  errorMessage.value = ''
  statusMessage.value = ''
  try {
    const saved = await api.saveNotificationWebhooks(buildPayload())
    applyConfig(saved)
    statusMessage.value = '외부 푸시 알림 설정이 저장되었습니다.'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '설정 저장에 실패했습니다.'
  } finally {
    saving.value = false
  }
}

async function handleTest(): Promise<void> {
  if (testing.value) return
  testing.value = true
  errorMessage.value = ''
  statusMessage.value = ''
  try {
    await api.testNotificationWebhooks(buildPayload())
    statusMessage.value = '테스트 푸시 알림을 발송했습니다. Discord 또는 Telegram을 확인하세요.'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : '테스트 알림 발송에 실패했습니다.'
  } finally {
    testing.value = false
  }
}

onMounted(() => {
  void loadConfig()
})
</script>

<template>
  <div class="space-y-4">
    <form class="space-y-4" @submit.prevent="handleSave">
      <section class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-dashed border-[#dce2ea] pb-2.5">
          <div class="flex items-center gap-2">
            <Bell class="h-4 w-4 text-[#0086e5]" />
            <h3 class="text-[13.5px] font-semibold text-[#0086e5]">외부 푸시 알림 연동</h3>
          </div>
          <button type="button" class="dsm-btn" :disabled="loading" @click="loadConfig">
            <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': loading }" />
            <span>새로고침</span>
          </button>
        </div>

        <p v-if="errorMessage" class="mt-3 rounded border border-[#fecdd3] bg-[#fff1f2] px-3 py-2 text-[12px] font-medium text-[#be123c]">
          {{ errorMessage }}
        </p>
        <p
          v-if="statusMessage"
          class="mt-3 flex items-center gap-1.5 rounded border border-[#bbf7d0] bg-[#f0fdf4] px-3 py-2 text-[12px] font-medium text-[#15803d]"
        >
          <Check class="h-3.5 w-3.5 shrink-0" />
          <span>{{ statusMessage }}</span>
        </p>

        <div class="mt-3.5 space-y-3 text-[12px]">
          <label class="flex cursor-pointer items-center gap-2.5 font-medium text-[#1e293b]">
            <input v-model="enabled" type="checkbox" class="h-4 w-4 accent-[#0086e5]" />
            <span>외부 푸시 알림 활성화 (로그인 실패 · 디스크 용량 부족 · 스케줄러 실패 실시간 발송)</span>
          </label>

          <div class="max-w-sm">
            <label class="mb-1 block text-[11.5px] font-medium text-[#475569]">발송 최소 알림 등급</label>
            <select v-model="minLevel" class="dsm-input w-full bg-white">
              <option value="warning">경고(Warning) 및 심각(Critical)만 발송 (권장)</option>
              <option value="critical">심각(Critical)만 발송 (90% 초과 · 브루트포스 · 작업 실패)</option>
              <option value="info">모든 알림 발송 (서버 시작 안내 포함)</option>
            </select>
          </div>
        </div>
      </section>

      <!-- Discord Webhook Card -->
      <section class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs space-y-3">
        <div class="flex items-center justify-between border-b border-dashed border-[#dce2ea] pb-2">
          <label class="flex cursor-pointer items-center gap-2 font-semibold text-[#1e293b]">
            <input v-model="discordEnabled" type="checkbox" class="h-4 w-4 accent-[#0086e5]" />
            <span>Discord 웹훅 (Webhook)</span>
          </label>
          <span class="text-[11px] text-[#7f8c9a]">채널 설정 &gt; 연동 &gt; 웹후크</span>
        </div>

        <div>
          <label class="mb-1 block text-[11.5px] font-medium text-[#475569]">Discord 웹훅 URL</label>
          <div class="flex items-center gap-1.5">
            <input
              v-model="discordWebhookUrl"
              :type="showDiscordSecret ? 'text' : 'password'"
              placeholder="https://discord.com/api/webhooks/..."
              class="dsm-input min-w-0 flex-1 font-mono text-[11.5px]"
            />
            <button
              type="button"
              class="dsm-btn !px-2.5"
              :title="showDiscordSecret ? '숨기기' : '표시'"
              @click="showDiscordSecret = !showDiscordSecret"
            >
              <EyeOff v-if="showDiscordSecret" class="h-3.5 w-3.5" />
              <Eye v-else class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      </section>

      <!-- Telegram Bot Card -->
      <section class="rounded-[5px] border border-[#e5e9ef] bg-white p-4 shadow-2xs space-y-3">
        <div class="flex items-center justify-between border-b border-dashed border-[#dce2ea] pb-2">
          <label class="flex cursor-pointer items-center gap-2 font-semibold text-[#1e293b]">
            <input v-model="telegramEnabled" type="checkbox" class="h-4 w-4 accent-[#0086e5]" />
            <span>Telegram 봇 (Bot API)</span>
          </label>
          <span class="text-[11px] text-[#7f8c9a]">@BotFather 토큰 및 채팅방 ID</span>
        </div>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-[11.5px] font-medium text-[#475569]">Bot Token</label>
            <div class="flex items-center gap-1.5">
              <input
                v-model="telegramBotToken"
                :type="showTelegramSecret ? 'text' : 'password'"
                placeholder="123456789:ABCdefGHI..."
                class="dsm-input min-w-0 flex-1 font-mono text-[11.5px]"
              />
              <button
                type="button"
                class="dsm-btn !px-2.5"
                :title="showTelegramSecret ? '숨기기' : '표시'"
                @click="showTelegramSecret = !showTelegramSecret"
              >
                <EyeOff v-if="showTelegramSecret" class="h-3.5 w-3.5" />
                <Eye v-else class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
          <div>
            <label class="mb-1 block text-[11.5px] font-medium text-[#475569]">Chat ID</label>
            <input
              v-model="telegramChatId"
              type="text"
              placeholder="예: 987654321 또는 -100123456789"
              class="dsm-input w-full font-mono text-[11.5px]"
            />
          </div>
        </div>
      </section>

      <div class="flex flex-wrap items-center justify-end gap-2">
        <button
          type="button"
          class="dsm-btn"
          :disabled="testing || (!discordEnabled && !telegramEnabled)"
          @click="handleTest"
        >
          <Send class="h-3.5 w-3.5 text-[#0086e5]" />
          <span>{{ testing ? '발송 중...' : '테스트 알림 발송' }}</span>
        </button>
        <button type="submit" class="dsm-btn dsm-btn-primary" :disabled="saving">
          <Save class="h-3.5 w-3.5" />
          <span>{{ saving ? '저장 중...' : '설정 적용' }}</span>
        </button>
      </div>
    </form>
  </div>
</template>
