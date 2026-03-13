<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="auth-header">
        <div class="app-logo">
          <CheckSquare :size="48" class="logo-icon" />
        </div>
        <h1 class="app-name">创建账号</h1>
      </div>

      <div v-if="errorMsg" class="error-banner">{{ errorMsg }}</div>

      <div class="form-group">
        <div class="input-wrapper">
          <User :size="16" class="input-icon" />
          <input v-model="username" class="input" placeholder="请输入用户名" />
        </div>
        <span class="hint-text">4-20个字符，支持字母、数字、下划线</span>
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
          />
          <button class="toggle-pwd" @click="showPassword = !showPassword">
            <EyeOff v-if="showPassword" :size="16" />
            <Eye v-else :size="16" />
          </button>
        </div>
        <span class="hint-text">8-32个字符，需包含字母和数字</span>
        <span v-if="errors.password" class="error-text">{{ errors.password }}</span>
        <!-- Password Strength -->
        <div v-if="password" class="strength-bar">
          <div class="strength-fill" :class="strengthClass" :style="{ width: strengthWidth }" />
        </div>
      </div>

      <div class="form-group">
        <div class="input-wrapper">
          <Lock :size="16" class="input-icon" />
          <input
            v-model="confirmPassword"
            type="password"
            class="input"
            placeholder="请再次输入密码"
            @keyup.enter="handleRegister"
          />
        </div>
        <span v-if="errors.confirm" class="error-text">{{ errors.confirm }}</span>
      </div>

      <button class="btn btn-primary" :disabled="loading" @click="handleRegister">
        {{ loading ? '注册中...' : '注册' }}
      </button>

      <p class="auth-link">
        已有账号？<router-link to="/login">返回登录</router-link>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { CheckSquare, User, Lock, Eye, EyeOff } from 'lucide-vue-next'
import { register } from '../api/auth'
import { useNotificationStore } from '../stores/notification'
import router from '../router'

const notify = useNotificationStore()

const username = ref('')
const password = ref('')
const confirmPassword = ref('')
const showPassword = ref(false)
const loading = ref(false)
const errorMsg = ref('')
const errors = reactive({ username: '', password: '', confirm: '' })

const passwordStrength = computed(() => {
  const p = password.value
  if (!p) return 0
  let score = 0
  if (p.length >= 8) score++
  if (/[a-z]/.test(p) && /[A-Z]/.test(p)) score++
  if (/\d/.test(p)) score++
  if (/[^a-zA-Z0-9]/.test(p)) score++
  return score
})

const strengthClass = computed(() => {
  const s = passwordStrength.value
  if (s <= 1) return 'weak'
  if (s <= 2) return 'medium'
  return 'strong'
})

const strengthWidth = computed(() => {
  return (passwordStrength.value / 4 * 100) + '%'
})

async function handleRegister() {
  errors.username = ''
  errors.password = ''
  errors.confirm = ''
  errorMsg.value = ''

  const uname = username.value.trim()
  if (!uname) { errors.username = '请输入用户名'; return }
  if (!/^[a-zA-Z0-9_]{4,20}$/.test(uname)) { errors.username = '用户名格式不正确'; return }
  if (!password.value) { errors.password = '请输入密码'; return }
  if (password.value.length < 8 || password.value.length > 32) { errors.password = '密码长度需为8-32个字符'; return }
  if (!/[a-zA-Z]/.test(password.value) || !/\d/.test(password.value)) { errors.password = '密码需包含字母和数字'; return }
  if (password.value !== confirmPassword.value) { errors.confirm = '两次输入的密码不一致'; return }

  loading.value = true
  try {
    await register(uname, password.value, confirmPassword.value)
    notify.success('注册成功', '请使用新账号登录')
    router.push('/login')
  } catch (e: any) {
    errorMsg.value = e.message || '注册失败'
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

.logo-icon { color: var(--primary); }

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

.form-group { margin-bottom: 16px; }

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
  padding: 0 12px 0 38px;
  font-size: 14px;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.toggle-pwd {
  position: absolute;
  right: 10px;
  background: none;
  border: none;
  color: var(--text-placeholder);
  cursor: pointer;
}

.hint-text {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--text-placeholder);
}

.error-text {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--error);
}

.strength-bar {
  height: 4px;
  background: var(--divider-light);
  border-radius: 2px;
  margin-top: 6px;
  overflow: hidden;
}

.strength-fill {
  height: 100%;
  border-radius: 2px;
  transition: width 0.3s, background 0.3s;
}

.weak { background: var(--error); }
.medium { background: var(--warning); }
.strong { background: var(--success); }

.btn {
  width: 100%;
  height: 44px;
  border: none;
  border-radius: var(--radius-btn);
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
  margin-top: 8px;
}

.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.btn:active:not(:disabled) { transform: scale(0.98); }
.btn-primary { background: var(--primary); color: white; }
.btn-primary:hover:not(:disabled) { background: var(--primary-hover); }

.auth-link {
  text-align: center;
  margin-top: 20px;
  font-size: 12px;
  color: var(--text-secondary);
}

.auth-link a { color: var(--primary); font-weight: 500; }
</style>
