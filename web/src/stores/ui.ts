import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

export type ViewModeOverride = 'auto' | 'mobile' | 'desktop'

const STORAGE_KEY = 'ps_view_mode_override'
const MOBILE_BREAKPOINT = 768

function readInitialOverride(): ViewModeOverride {
  if (typeof window === 'undefined') return 'auto'
  try {
    const raw = window.sessionStorage.getItem(STORAGE_KEY)
    if (raw === 'mobile' || raw === 'desktop') return raw
  } catch {
    // ignore storage errors
  }
  return 'auto'
}

export const useUiStore = defineStore('ui', () => {
  const viewportWidth = ref(typeof window === 'undefined' ? 1280 : window.innerWidth)
  const override = ref<ViewModeOverride>(readInitialOverride())
  let initialized = false

  function handleResize(): void {
    viewportWidth.value = window.innerWidth
  }

  function initViewportListener(): void {
    if (initialized || typeof window === 'undefined') return
    initialized = true
    viewportWidth.value = window.innerWidth
    window.addEventListener('resize', handleResize)
  }

  const isMobileViewport = computed(() => viewportWidth.value < MOBILE_BREAKPOINT)

  const isMobileLayout = computed(() => {
    if (override.value === 'mobile') return true
    if (override.value === 'desktop') return false
    return isMobileViewport.value
  })

  function setOverride(next: ViewModeOverride): void {
    override.value = next
    try {
      if (next === 'auto') {
        window.sessionStorage.removeItem(STORAGE_KEY)
      } else {
        window.sessionStorage.setItem(STORAGE_KEY, next)
      }
    } catch {
      // ignore
    }
  }

  return {
    viewportWidth,
    override,
    isMobileViewport,
    isMobileLayout,
    initViewportListener,
    setOverride,
  }
})
