<template>
  <div class="task-list-panel">
    <!-- Search Bar -->
    <div class="toolbar">
      <div class="search-bar">
        <Search :size="16" class="search-icon" />
        <input
          v-model="searchText"
          class="search-input"
          placeholder="搜索任务..."
          @input="onSearch"
        />
        <button v-if="searchText" class="clear-btn" @click="clearSearch">
          <X :size="14" />
        </button>
      </div>

      <div class="filter-bar">
        <span class="view-title">{{ viewTitle }}</span>
        <div class="filter-actions">
          <!-- Status Filter -->
          <select v-model="statusFilter" class="filter-select" @change="applyFilters">
            <option value="">全部状态</option>
            <option value="pending">待完成</option>
            <option value="completed">已完成</option>
          </select>

          <!-- Priority Filter -->
          <select v-model="priorityFilter" class="filter-select" @change="applyFilters">
            <option value="">全部优先级</option>
            <option value="0">P0 紧急</option>
            <option value="1">P1 高</option>
            <option value="2">P2 普通</option>
            <option value="3">P3 低</option>
          </select>

          <!-- Sort -->
          <select v-model="sortBy" class="filter-select" @change="applyFilters">
            <option value="created_at">创建时间</option>
            <option value="due_time">截止时间</option>
            <option value="priority">优先级</option>
          </select>
        </div>
      </div>
    </div>

    <!-- Task List -->
    <div class="task-scroll" ref="listRef">
      <div v-if="taskStore.loading" class="loading-state">
        <div class="spinner" />
        <span>加载中...</span>
      </div>
      <div v-else-if="taskStore.tasks.length === 0" class="empty-state">
        <ListTodo :size="48" class="empty-icon" />
        <p>暂无任务</p>
        <button class="btn btn-primary" @click="showCreateModal = true">创建第一个任务</button>
      </div>
      <template v-else>
        <TaskItem
          v-for="task in taskStore.tasks"
          :key="task.id"
          :task="task"
          :is-selected="taskStore.currentTask?.id === task.id"
          @select="selectTask"
          @complete="toggleComplete"
          @restore="restoreTask"
        />
      </template>
    </div>

    <!-- Add Task Footer -->
    <div class="add-task-bar">
      <div v-if="!quickAdding" class="add-task-trigger" @click="startQuickAdd">
        <Plus :size="18" />
        <span>添加新任务</span>
      </div>
      <div v-else class="quick-add-form">
        <input
          ref="quickInput"
          v-model="quickTitle"
          class="quick-add-input"
          placeholder="输入任务标题，按 Enter 创建"
          @keyup.enter="quickCreate"
          @keyup.escape="cancelQuickAdd"
        />
        <button class="icon-btn" @click="showCreateModal = true" title="展开详情">
          <Maximize2 :size="16" />
        </button>
      </div>
    </div>

    <!-- Create Task Modal -->
    <TaskForm
      :visible="showCreateModal"
      @close="showCreateModal = false"
      @created="onTaskCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, watch } from 'vue'
import { Search, X, Plus, Maximize2, ListTodo } from 'lucide-vue-next'
import { useTaskStore } from '../stores/task'
import { useNotificationStore } from '../stores/notification'
import TaskItem from './TaskItem.vue'
import TaskForm from './TaskForm.vue'
import type { Task } from '../types'
import { debounce } from '../utils'

const props = defineProps<{
  viewTitle: string
}>()

const taskStore = useTaskStore()
const notify = useNotificationStore()

const searchText = ref('')
const statusFilter = ref('')
const priorityFilter = ref('')
const sortBy = ref('created_at')
const showCreateModal = ref(false)
const quickAdding = ref(false)
const quickTitle = ref('')
const quickInput = ref<HTMLInputElement>()

const debouncedSearch = debounce(() => {
  taskStore.fetchTasks({ search: searchText.value || undefined, page: 1 })
}, 300)

function onSearch() {
  debouncedSearch()
}

function clearSearch() {
  searchText.value = ''
  taskStore.fetchTasks({ search: undefined, page: 1 })
}

function applyFilters() {
  taskStore.fetchTasks({
    status: statusFilter.value || undefined,
    priority: priorityFilter.value ? Number(priorityFilter.value) : undefined,
    sort_by: sortBy.value,
    page: 1,
  })
}

function selectTask(task: Task) {
  taskStore.selectTask(task)
}

async function toggleComplete(task: Task) {
  try {
    if (task.status === 'pending') {
      await taskStore.completeTask(task.id)
      notify.success('任务已完成')
    } else {
      await taskStore.restoreTask(task.id)
      notify.success('任务已恢复')
    }
  } catch (e: any) {
    notify.error('操作失败', e.message)
  }
}

async function restoreTask(task: Task) {
  try {
    await taskStore.restoreTask(task.id)
    notify.success('任务已恢复')
    await taskStore.fetchTasks()
  } catch (e: any) {
    notify.error('恢复失败', e.message)
  }
}

async function startQuickAdd() {
  quickAdding.value = true
  await nextTick()
  quickInput.value?.focus()
}

function cancelQuickAdd() {
  quickAdding.value = false
  quickTitle.value = ''
}

async function quickCreate() {
  const title = quickTitle.value.trim()
  if (!title) return
  try {
    await taskStore.createTask({ title })
    notify.success('任务已创建')
    quickTitle.value = ''
    quickInput.value?.focus()
  } catch (e: any) {
    notify.error('创建失败', e.message)
  }
}

function onTaskCreated() {
  showCreateModal.value = false
}
</script>

<style scoped>
.task-list-panel {
  flex: 1;
  min-width: 360px;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border);
  background: var(--bg-white);
}

.toolbar {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}

.search-bar {
  position: relative;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 10px;
  color: var(--text-placeholder);
  pointer-events: none;
}

.search-input {
  width: 100%;
  height: 36px;
  border: 1px solid var(--border);
  border-radius: var(--radius-input);
  padding: 0 32px 0 34px;
  font-size: 14px;
  outline: none;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.search-input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.clear-btn {
  position: absolute;
  right: 8px;
  background: none;
  border: none;
  color: var(--text-placeholder);
  cursor: pointer;
  padding: 2px;
  border-radius: 4px;
}

.clear-btn:hover {
  color: var(--text-body);
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 8px;
}

.view-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-title);
}

.filter-actions {
  display: flex;
  gap: 6px;
}

.filter-select {
  height: 28px;
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 0 6px;
  font-size: 12px;
  color: var(--text-body);
  background: white;
  outline: none;
  cursor: pointer;
}

.filter-select:focus {
  border-color: var(--primary);
}

.task-scroll {
  flex: 1;
  overflow-y: auto;
}

.loading-state,
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: 12px;
  color: var(--text-secondary);
}

.spinner {
  width: 24px;
  height: 24px;
  border: 3px solid var(--border);
  border-top-color: var(--primary);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.empty-icon {
  color: var(--text-placeholder);
}

.add-task-bar {
  border-top: 1px solid var(--border);
  padding: 8px 16px;
}

.add-task-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 12px;
  border-radius: var(--radius-btn);
  cursor: pointer;
  color: var(--text-secondary);
  transition: all 0.15s;
}

.add-task-trigger:hover {
  background: var(--primary-light);
  color: var(--primary);
}

.quick-add-form {
  display: flex;
  align-items: center;
  gap: 8px;
}

.quick-add-input {
  flex: 1;
  height: 40px;
  border: 1px solid var(--primary);
  border-radius: var(--radius-input);
  padding: 0 12px;
  font-size: 14px;
  outline: none;
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.icon-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 8px;
  border-radius: var(--radius-btn);
  display: flex;
  align-items: center;
}

.icon-btn:hover {
  background: var(--divider-light);
  color: var(--primary);
}

.btn {
  height: 36px;
  padding: 0 16px;
  border-radius: var(--radius-btn);
  font-size: 14px;
  font-weight: 500;
  border: none;
  cursor: pointer;
}

.btn-primary {
  background: var(--primary);
  color: white;
}

.btn-primary:hover {
  background: var(--primary-hover);
}
</style>
