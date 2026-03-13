<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="auth-header">
        <div class="app-logo">
          <CheckSquare :size="48" class="logo-icon" />
        </div>
        <h1 class="app-name">Todo</h1>
      </div>

      <div v-if="errorMsg" class="error-banner">{{ errorMsg }}</div>

      <div class="form-group">
        <div class="input-wrapper">
          <User :size="16" class="input-icon" />
          <input
            v-model="username"
            class="input"
            placeholder="请输入用户名"
            @keyup.enter="handleLogin"
          />
        </div>
        <span v-if="errors.username" class="error-text">{{ errors.username }}</span>
      </div>

      <div class="form-group">
        <div class="input-wrapper">
          <Lock :size="16" class="input-icon" />
          <input
            v-model="password"
            :type="showPassword ? 'text' : 'password'"
            class="input"
            placeholder="请输入密码"
            @keyup.enter="handleLogin"
          />
          <button class="toggle-pwd" @click="showPassword = !showPassword">
            <EyeOff v-if="showPassword" :size="16" />
            <Eye v-else :size="16" />
          </button>
        </div>
        <span v-if="errors.password" class="error-text">{{ errors.password }}</span>
      </div>

      <div class="form-group">
        <select v-model="rememberDays" class="input select">
          <option :value="0">不记住登录</option>
          <option :value="7">7天免登录</option>
          <option :value="14">14天免登录</option>
          <option :value="30">30天免登录</option>
        </select>
      </div>

      <button class="btn btn-primary btn-large" :disabled="loading" @click="handleLogin">
        {{ loading ? '登录中...' : '登录' }}
      </button>

      <p class="auth-link">
        没有账号？<router-link to="/register">立即注册</router-link>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { CheckSquare, User, Lock, Eye, EyeOff } from 'lucide-vue-next'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const rememberDays = ref(0)
const showPassword = ref(false)
const loading = ref(false)
const errorMsg = ref('')
const errors = reactive({ username: '', password: '' })

async function handleLogin() {
  errors.username = ''
  errors.password = ''
  errorMsg.value = ''

  if (!username.value.trim()) {
    errors.username = '请输入用户名'
    return
  }
  if (!password.value) {
    errors.password = '请输入密码'
    return
  }

  loading.value = true
  try {
    await authStore.login(username.value.trim(), password.value, rememberDays.value)
  } catch (e: any) {
    errorMsg.value = e.message || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  width: 100vw;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-light);
}

.auth-card {
  width: 400px;
  background: white;
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-lg);
  padding: 32px;
}

.auth-header {
  text-align: center;
  margin-bottom: 32px;
}

.logo-icon {
  color: var(--primary);
}

.app-name {
  font-size: 24px;
  font-weight: 700;
  color: var(--primary);
  margin-top: 8px;
}

.error-banner {
  background: var(--error-bg);
  color: var(--error);
  padding: 10px 14px;
  border-radius: var(--radius-btn);
  font-size: 13px;
  margin-bottom: 16px;
}

.form-group {
  margin-bottom: 16px;
}

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}

.input-icon {
  position: absolute;
  left: 12px;
  color: var(--text-placeholder);
  pointer-events: none;
}

.input {
  width: 100%;
  height: 40px;
  border: 1px solid var(--border);
  border-radius: var(--radius-input);
  padding: 0 12px;
  font-size: 14px;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.input-wrapper .input {
  padding-left: 38px;
  padding-right: 38px;
}

.input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.select {
  cursor: pointer;
  background: white;
  color: var(--text-body);
}

.toggle-pwd {
  position: absolute;
  right: 10px;
  background: none;
  border: none;
  color: var(--text-placeholder);
  cursor: pointer;
  padding: 2px;
}

.toggle-pwd:hover {
  color: var(--text-secondary);
}

.error-text {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--error);
}

.btn {
  width: 100%;
  height: 44px;
  border: none;
  border-radius: var(--radius-btn);
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn:active:not(:disabled) {
  transform: scale(0.98);
}

.btn-primary {
  background: var(--primary);
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: var(--primary-hover);
}

.btn-large {
  margin-top: 8px;
}

.auth-link {
  text-align: center;
  margin-top: 20px;
  font-size: 12px;
  color: var(--text-secondary);
}

.auth-link a {
  color: var(--primary);
  font-weight: 500;
}
</style>
