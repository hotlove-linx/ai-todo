<template>
  <div class="settings-layout">
    <Sidebar @view-change="onViewChange" />
    <div class="settings-content">
      <h1 class="page-title">设置</h1>

      <div class="settings-section">
        <h3 class="section-title">修改密码</h3>

        <div v-if="successMsg" class="success-banner">{{ successMsg }}</div>
        <div v-if="errorMsg" class="error-banner">{{ errorMsg }}</div>

        <div class="form-group">
          <label>原密码</label>
          <input
            v-model="oldPassword"
            type="password"
            class="input"
            placeholder="请输入原密码"
          />
        </div>

        <div class="form-group">
          <label>新密码</label>
          <input
            v-model="newPassword"
            type="password"
            class="input"
            placeholder="请输入新密码"
          />
          <span class="hint-text">8-32个字符，需包含字母和数字</span>
        </div>

        <div class="form-group">
          <label>确认新密码</label>
          <input
            v-model="confirmPassword"
            type="password"
            class="input"
            placeholder="请再次输入新密码"
            @keyup.enter="handleChangePassword"
          />
        </div>

        <button class="btn btn-primary" :disabled="loading" @click="handleChangePassword">
          {{ loading ? '提交中...' : '确认修改' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import Sidebar from '../components/Sidebar.vue'
import { changePassword } from '../api/auth'
import { useAuthStore } from '../stores/auth'
import { useNotificationStore } from '../stores/notification'
import { useRouter } from 'vue-router'

const router = useRouter()
const authStore = useAuthStore()
const notify = useNotificationStore()

const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const errorMsg = ref('')
const successMsg = ref('')

function onViewChange(view: string) {
  if (view !== 'settings') router.push('/')
}

async function handleChangePassword() {
  errorMsg.value = ''
  successMsg.value = ''

  if (!oldPassword.value) { errorMsg.value = '请输入原密码'; return }
  if (!newPassword.value) { errorMsg.value = '请输入新密码'; return }
  if (newPassword.value.length < 8 || newPassword.value.length > 32) { errorMsg.value = '密码长度需为8-32个字符'; return }
  if (!/[a-zA-Z]/.test(newPassword.value) || !/\d/.test(newPassword.value)) { errorMsg.value = '密码需包含字母和数字'; return }
  if (newPassword.value !== confirmPassword.value) { errorMsg.value = '两次输入的密码不一致'; return }

  loading.value = true
  try {
    await changePassword(oldPassword.value, newPassword.value, confirmPassword.value)
    notify.success('密码修改成功', '请使用新密码重新登录')
    setTimeout(() => authStore.logout(), 1500)
  } catch (e: any) {
    errorMsg.value = e.message || '修改失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.settings-layout {
  width: 100vw;
  height: 100vh;
  display: flex;
  overflow: hidden;
}

.settings-content {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
  background: var(--bg-light);
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-title);
  margin-bottom: 24px;
}

.settings-section {
  max-width: 480px;
  background: white;
  border-radius: var(--radius-card);
  padding: 24px;
  box-shadow: var(--shadow-sm);
  border: 1px solid var(--border);
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-title);
  margin-bottom: 20px;
}

.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-body);
  margin-bottom: 6px;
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

.input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.hint-text {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: var(--text-placeholder);
}

.success-banner {
  background: var(--success-bg);
  color: var(--success);
  padding: 10px 14px;
  border-radius: var(--radius-btn);
  font-size: 13px;
  margin-bottom: 16px;
}

.error-banner {
  background: var(--error-bg);
  color: var(--error);
  padding: 10px 14px;
  border-radius: var(--radius-btn);
  font-size: 13px;
  margin-bottom: 16px;
}

.btn {
  height: 36px;
  padding: 0 20px;
  border: none;
  border-radius: var(--radius-btn);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s;
}

.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.btn:active:not(:disabled) { transform: scale(0.98); }
.btn-primary { background: var(--primary); color: white; }
.btn-primary:hover:not(:disabled) { background: var(--primary-hover); }
</style>
