<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted } from 'vue'
import { useAuthStore } from './stores/auth'
import { useSettingsStore } from './stores/settings'
import { useUiStore } from './stores/ui'
import LoginScreen from './components/LoginScreen.vue'

const PublicShareView = defineAsyncComponent(() => import('./components/PublicShareView.vue'))
const PublicRequestView = defineAsyncComponent(() => import('./components/PublicRequestView.vue'))
const DsmDesktop = defineAsyncComponent(() => import('./components/desktop/DsmDesktop.vue'))
const DsmMobileShell = defineAsyncComponent(() => import('./components/mobile/DsmMobileShell.vue'))

const authStore = useAuthStore()
const settingsStore = useSettingsStore()
const uiStore = useUiStore()

const shareToken = computed<string | null>(() => {
  const path = window.location.pathname
  if (!path.startsWith('/s/')) return null
  const token = path.slice(3).split('/')[0] ?? ''
  return token.trim() !== '' ? decodeURIComponent(token) : null
})

const requestToken = computed<string | null>(() => {
  const path = window.location.pathname
  if (!path.startsWith('/r/')) return null
  const token = path.slice(3).split('/')[0] ?? ''
  return token.trim() !== '' ? decodeURIComponent(token) : null
})

onMounted(() => {
  uiStore.initViewportListener()
  void settingsStore.loadPublic()
  if (!shareToken.value && !requestToken.value) {
    void authStore.refreshSession()
  }
})
</script>

<template>
  <PublicShareView v-if="shareToken" :token="shareToken" />
  <PublicRequestView v-else-if="requestToken" :token="requestToken" />
  <div
    v-else-if="authStore.state.kind === 'loading'"
    class="flex h-full w-full items-center justify-center bg-slate-950 text-slate-300"
  >
    <div class="flex flex-col items-center gap-3">
      <div class="h-8 w-8 animate-spin rounded-full border-2 border-sky-400 border-t-transparent" />
      <span class="text-sm text-slate-400">DSM 환경을 불러오는 중...</span>
    </div>
  </div>
  <LoginScreen v-else-if="authStore.state.kind === 'unauthenticated'" />
  <DsmMobileShell v-else-if="uiStore.isMobileLayout" />
  <DsmDesktop v-else />
</template>
