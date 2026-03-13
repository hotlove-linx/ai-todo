<template>
  <div
    class="task-item"
    :class="{ completed: task.status === 'completed', selected: isSelected, overdue: isTaskOverdue }"
    @click="emit('select', task)"
  >
    <label class="checkbox-wrapper" @click.stop>
      <input
        type="checkbox"
        :checked="task.status === 'completed'"
        @change="toggleComplete"
      />
      <span class="checkbox-custom" :class="{ checked: task.status === 'completed' }">
        <Check v-if="task.status === 'completed'" :size="12" />
      </span>
    </label>

    <div class="task-content">
      <div class="task-title">{{ task.title }}</div>
      <div class="task-meta">
        <span v-if="task.category" class="task-category" :style="{ color: task.category.color, background: task.category.color + '1A' }">
          {{ task.category.name }}
        </span>
        <span v-if="task.due_time" class="task-due" :class="{ 'due-overdue': isTaskOverdue, 'due-soon': isTaskDueSoon }">
          <Calendar :size="12" />
          {{ formatDate(task.due_time, 'MM-DD HH:mm') }}
        </span>
        <Bell v-if="task.reminders && task.reminders.length > 0" :size="12" class="task-reminder-icon" />
      </div>
    </div>

    <span
      v-if="!task.is_deleted"
      class="priority-tag"
      :style="{ background: priorityInfo.bg, color: priorityInfo.color }"
    >
      {{ priorityInfo.name }}
    </span>

    <button v-if="task.is_deleted" class="restore-btn" @click.stop="emit('restore', task)" title="恢复">
      <RotateCcw :size="14" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Check, Calendar, Bell, RotateCcw } from 'lucide-vue-next'
import type { Task } from '../types'
import { PRIORITY_MAP } from '../types'
import { formatDate, isOverdue, isDueSoon } from '../utils'

const props = defineProps<{
  task: Task
  isSelected: boolean
}>()

const emit = defineEmits<{
  select: [task: Task]
  complete: [task: Task]
  restore: [task: Task]
}>()

const priorityInfo = computed(() => PRIORITY_MAP[props.task.priority] || PRIORITY_MAP[2])
const isTaskOverdue = computed(() => props.task.status === 'pending' && isOverdue(props.task.due_time))
const isTaskDueSoon = computed(() => props.task.status === 'pending' && isDueSoon(props.task.due_time))

function toggleComplete() {
  emit('complete', props.task)
}
</script>

<style scoped>
.task-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--divider-light);
  cursor: pointer;
  transition: background 0.15s;
  position: relative;
}

.task-item:hover {
  background: var(--bg-light);
}

.task-item.selected {
  background: var(--primary-light);
  border-left: 3px solid var(--primary);
  padding-left: 13px;
}

.task-item.completed {
  opacity: 0.7;
}

.task-item.completed .task-title {
  text-decoration: line-through;
  color: var(--text-placeholder);
}

.checkbox-wrapper {
  display: flex;
  align-items: center;
  cursor: pointer;
  flex-shrink: 0;
}

.checkbox-wrapper input {
  display: none;
}

.checkbox-custom {
  width: 18px;
  height: 18px;
  border: 2px solid var(--border);
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  color: white;
}

.checkbox-wrapper:hover .checkbox-custom {
  border-color: var(--primary);
}

.checkbox-custom.checked {
  background: var(--primary);
  border-color: var(--primary);
  animation: checkBounce 0.3s ease;
}

@keyframes checkBounce {
  0% { transform: scale(0.8); }
  50% { transform: scale(1.2); }
  100% { transform: scale(1); }
}

.task-content {
  flex: 1;
  min-width: 0;
}

.task-title {
  font-size: 14px;
  color: var(--text-title);
  line-height: 20px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
  font-size: 12px;
  color: var(--text-secondary);
}

.task-category {
  padding: 1px 8px;
  border-radius: 4px;
  font-size: 11px;
}

.task-due {
  display: flex;
  align-items: center;
  gap: 3px;
}

.due-overdue {
  color: var(--error) !important;
}

.due-soon {
  color: var(--warning) !important;
}

.task-reminder-icon {
  color: var(--text-placeholder);
}

.priority-tag {
  font-size: 11px;
  font-weight: 500;
  padding: 2px 8px;
  border-radius: 9999px;
  flex-shrink: 0;
  color: white;
}

.restore-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  display: flex;
  align-items: center;
}

.restore-btn:hover {
  color: var(--primary);
  background: var(--primary-light);
}
</style>
