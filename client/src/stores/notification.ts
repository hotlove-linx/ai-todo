import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface ToastItem {
  id: number
  type: 'success' | 'error' | 'warning' | 'info'
  title: string
  message?: string
  duration?: number
}

let toastId = 0

export const useNotificationStore = defineStore('notification', () => {
  const toasts = ref<ToastItem[]>([])

  function addToast(toast: Omit<ToastItem, 'id'>) {
    const id = ++toastId
    const duration = toast.duration ?? (toast.type === 'error' ? 5000 : 3000)
    toasts.value.push({ ...toast, id })
    setTimeout(() => removeToast(id), duration)
  }

  function removeToast(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  function success(title: string, message?: string) {
    addToast({ type: 'success', title, message })
  }

  function error(title: string, message?: string) {
    addToast({ type: 'error', title, message })
  }

  function warning(title: string, message?: string) {
    addToast({ type: 'warning', title, message })
  }

  function info(title: string, message?: string) {
    addToast({ type: 'info', title, message })
  }

  return { toasts, addToast, removeToast, success, error, warning, info }
})
