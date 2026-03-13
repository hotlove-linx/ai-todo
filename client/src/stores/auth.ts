import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login as apiLogin, logout as apiLogout } from '../api/auth'
import type { User } from '../types'
import router from '../router'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref<User | null>(JSON.parse(localStorage.getItem('user') || 'null'))

  const isLoggedIn = computed(() => !!token.value)
  const username = computed(() => user.value?.username || '')

  async function login(uname: string, password: string, rememberDays: number = 0) {
    const res = await apiLogin(uname, password, rememberDays)
    const data = res.data.data
    token.value = data.token
    user.value = data.user
    localStorage.setItem('token', data.token)
    localStorage.setItem('user', JSON.stringify(data.user))
    localStorage.setItem('expires_at', String(data.expires_at))
    router.push('/')
  }

  async function logout() {
    try {
      await apiLogout()
    } catch {
      // ignore
    }
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    localStorage.removeItem('expires_at')
    router.push('/login')
  }

  return { token, user, isLoggedIn, username, login, logout }
})
