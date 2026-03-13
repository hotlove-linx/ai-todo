<template>
  <Teleport to="body">
    <Transition name="fade">
      <div v-if="visible" class="modal-overlay" @click.self="closable && emit('close')">
        <Transition name="modal-scale">
          <div v-if="visible" class="modal-container" :style="{ width: width + 'px' }">
            <div class="modal-header">
              <h3 class="modal-title">{{ title }}</h3>
              <button class="modal-close-btn" @click="emit('close')">
                <X :size="18" />
              </button>
            </div>
            <div class="modal-body">
              <slot />
            </div>
            <div v-if="$slots.footer" class="modal-footer">
              <slot name="footer" />
            </div>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { X } from 'lucide-vue-next'

defineProps<{
  visible: boolean
  title: string
  width?: number
  closable?: boolean
}>()

const emit = defineEmits<{
  close: []
}>()
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 5000;
}

.modal-container {
  background: var(--bg-white);
  border-radius: var(--radius-modal);
  box-shadow: var(--shadow-xl);
  max-height: 80vh;
  display: flex;
  flex-direction: column;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 24px 0;
}

.modal-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-title);
}

.modal-close-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  display: flex;
  align-items: center;
}

.modal-close-btn:hover {
  background: var(--divider-light);
}

.modal-body {
  padding: 20px 24px;
  overflow-y: auto;
  flex: 1;
}

.modal-footer {
  padding: 0 24px 20px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.modal-scale-enter-active {
  transition: transform 0.2s ease-out, opacity 0.2s ease-out;
}

.modal-scale-leave-active {
  transition: transform 0.15s ease-in, opacity 0.15s ease-in;
}

.modal-scale-enter-from {
  transform: scale(0.95);
  opacity: 0;
}

.modal-scale-leave-to {
  transform: scale(0.95);
  opacity: 0;
}
</style>
