<template>
  <Modal :visible="visible" :title="title" :width="400" :closable="false" @close="emit('cancel')">
    <p class="confirm-message">{{ message }}</p>
    <template #footer>
      <button class="btn btn-secondary" @click="emit('cancel')">取消</button>
      <button class="btn" :class="danger ? 'btn-danger' : 'btn-primary'" @click="emit('confirm')">
        {{ confirmText }}
      </button>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import Modal from './Modal.vue'

defineProps<{
  visible: boolean
  title: string
  message: string
  confirmText?: string
  danger?: boolean
}>()

const emit = defineEmits<{
  confirm: []
  cancel: []
}>()
</script>

<style scoped>
.confirm-message {
  font-size: 14px;
  color: var(--text-body);
  line-height: 22px;
}

.btn {
  height: 36px;
  padding: 0 16px;
  border-radius: var(--radius-btn);
  font-size: 14px;
  font-weight: 500;
  border: none;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn:active {
  transform: scale(0.98);
}

.btn-primary {
  background: var(--primary);
  color: white;
}

.btn-primary:hover {
  background: var(--primary-hover);
}

.btn-secondary {
  background: white;
  color: var(--text-body);
  border: 1px solid var(--border);
}

.btn-secondary:hover {
  background: var(--divider-light);
}

.btn-danger {
  background: var(--error);
  color: white;
}

.btn-danger:hover {
  background: #B91C1C;
}
</style>
