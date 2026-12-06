import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface ConfirmOptions {
  readonly title: string
  readonly message: string
  readonly confirmText?: string
  readonly cancelText?: string
  readonly danger?: boolean
}

interface PendingConfirm {
  readonly title: string
  readonly message: string
  readonly confirmText: string
  readonly cancelText: string
  readonly danger: boolean
  readonly resolve: (accepted: boolean) => void
}

export const useConfirmStore = defineStore('confirm', () => {
  const current = ref<PendingConfirm | null>(null)

  function ask(options: ConfirmOptions): Promise<boolean> {
    if (current.value) {
      current.value.resolve(false)
      current.value = null
    }
    return new Promise<boolean>((resolve) => {
      current.value = {
        title: options.title,
        message: options.message,
        confirmText: options.confirmText ?? '확인',
        cancelText: options.cancelText ?? '취소',
        danger: options.danger ?? false,
        resolve,
      }
    })
  }

  function accept(): void {
    const pending = current.value
    current.value = null
    pending?.resolve(true)
  }

  function cancel(): void {
    const pending = current.value
    current.value = null
    pending?.resolve(false)
  }

  return {
    current,
    ask,
    accept,
    cancel,
  }
})
