<template>
  <Transition name="slide-right">
    <div v-if="task" class="detail-panel">
      <!-- Header -->
      <div class="detail-header">
        <div class="detail-title-row">
          <input
            v-if="editingTitle"
            ref="titleInput"
            v-model="titleText"
            class="title-input"
            @blur="saveTitle"
            @keyup.enter="saveTitle"
            @keyup.escape="cancelEditTitle"
          />
          <h3 v-else class="detail-title" @click="startEditTitle">{{ task.title }}</h3>

          <span class="status-tag" :class="statusClass">{{ statusText }}</span>
        </div>
        <button class="close-btn" @click="emit('close')">
          <X :size="18" />
        </button>
      </div>

      <!-- Body -->
      <div class="detail-body">
        <!-- Description -->
        <div class="field-group">
          <label><FileText :size="14" /> 描述</label>
          <textarea
            v-model="descText"
            class="desc-textarea"
            placeholder="添加任务描述..."
            maxlength="500"
            rows="3"
            @input="debouncedSave"
          />
        </div>

        <!-- Category -->
        <div class="field-group">
          <label><Tag :size="14" /> 分类</label>
          <select v-model="categoryId" class="field-select" @change="saveField('category_id', categoryId)">
            <option :value="0">无分类</option>
            <option v-for="cat in categoryStore.categories" :key="cat.id" :value="cat.id">
              {{ cat.name }}
            </option>
          </select>
        </div>

        <!-- Priority -->
        <div class="field-group">
          <label><Flag :size="14" /> 优先级</label>
          <select v-model="priority" class="field-select" @change="saveField('priority', priority)">
            <option :value="0">P0 紧急</option>
            <option :value="1">P1 高优先级</option>
            <option :value="2">P2 普通</option>
            <option :value="3">P3 低优先级</option>
          </select>
        </div>

        <!-- Due Time -->
        <div class="field-group">
          <label><Calendar :size="14" /> 截止时间</label>
          <input
            v-model="dueTime"
            type="datetime-local"
            class="field-input"
            @change="saveDueTime"
          />
        </div>

        <!-- Reminders -->
        <div class="field-group">
          <label><Bell :size="14" /> 提醒</label>
          <div v-for="(r, i) in reminders" :key="r.id || i" class="reminder-row">
            <input
              v-model="r.remind_time"
              type="datetime-local"
              class="field-input reminder-input"
              @change="updateReminder(r)"
            />
            <button class="icon-btn-sm" @click="removeReminder(r)">
              <Trash2 :size="14" />
            </button>
          </div>
          <button
            v-if="reminders.length < 3"
            class="add-reminder-btn"
            @click="addReminder"
          >
            <Plus :size="14" /> 添加提醒
          </button>
        </div>

        <!-- Repeat -->
        <div class="field-group">
          <label><Repeat :size="14" /> 重复</label>
          <select v-model="repeatType" class="field-select" @change="saveRepeat">
            <option value="">不重复</option>
            <option value="daily">每天</option>
            <option value="weekly">每周</option>
            <option value="monthly">每月</option>
            <option value="custom">自定义</option>
          </select>

          <div v-if="repeatType === 'weekly'" class="repeat-config">
            <label class="config-label">选择星期</label>
            <div class="weekday-picker">
              <button
                v-for="(d, i) in ['一','二','三','四','五','六','日']"
                :key="i"
                class="weekday-btn"
                :class="{ active: weekdays.includes(i + 1) }"
                @click="toggleWeekday(i + 1)"
              >
                {{ d }}
              </button>
            </div>
          </div>

          <div v-if="repeatType === 'monthly'" class="repeat-config">
            <label class="config-label">每月第几天</label>
            <input v-model.number="monthDay" type="number" min="1" max="31" class="field-input short" @change="saveRepeat" />
          </div>

          <div v-if="repeatType === 'custom'" class="repeat-config">
            <label class="config-label">间隔</label>
            <div class="custom-repeat">
              <span>每</span>
              <input v-model.number="customInterval" type="number" min="1" class="field-input short" @change="saveRepeat" />
              <select v-model="customUnit" class="field-select short" @change="saveRepeat">
                <option value="day">天</option>
                <option value="week">周</option>
                <option value="month">月</option>
              </select>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="detail-footer">
        <div class="footer-left">
          <button class="ghost-btn danger" @click="confirmDelete">
            <Trash2 :size="14" /> 删除
          </button>
        </div>
        <div class="footer-right">
          <span class="time-text">创建于 {{ formatDate(task.created_at) }}</span>
        </div>
      </div>

      <!-- Delete Confirm -->
      <ConfirmModal
        :visible="showDeleteConfirm"
        title="删除任务"
        message="确定要删除这个任务吗？"
        confirm-text="删除"
        :danger="true"
        @confirm="doDelete"
        @cancel="showDeleteConfirm = false"
      />
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { ref, watch, nextTick, computed } from 'vue'
import dayjs from 'dayjs'
import {
  X, FileText, Tag, Flag, Calendar, Bell, Repeat,
  Trash2, Plus,
} from 'lucide-vue-next'
import { useTaskStore } from '../stores/task'
import { useCategoryStore } from '../stores/category'
import { useNotificationStore } from '../stores/notification'
import { addReminder as apiAddReminder, updateReminder as apiUpdateReminder, deleteReminder as apiDeleteReminder } from '../api/reminder'
import { setRepeatRule, updateRepeatRule, deleteRepeatRule } from '../api/repeat'
import ConfirmModal from './ConfirmModal.vue'
import { formatDate, debounce } from '../utils'
import type { Task, Reminder } from '../types'

const props = defineProps<{ task: Task | null }>()
const emit = defineEmits<{ close: [] }>()

const taskStore = useTaskStore()
const categoryStore = useCategoryStore()
const notify = useNotificationStore()

// Editable fields
const editingTitle = ref(false)
const titleText = ref('')
const titleInput = ref<HTMLInputElement>()
const descText = ref('')
const categoryId = ref(0)
const priority = ref(2)
const dueTime = ref('')
const reminders = ref<Array<{ id?: number; remind_time: string }>>([])
const repeatType = ref('')
const weekdays = ref<number[]>([])
const monthDay = ref(1)
const customInterval = ref(1)
const customUnit = ref('day')
const showDeleteConfirm = ref(false)

const statusClass = computed(() => {
  if (!props.task) return ''
  if (props.task.status === 'completed') return 'status-completed'
  if (props.task.due_time && dayjs(props.task.due_time).isBefore(dayjs())) return 'status-overdue'
  return 'status-pending'
})

const statusText = computed(() => {
  if (!props.task) return ''
  if (props.task.status === 'completed') return '已完成'
  if (props.task.due_time && dayjs(props.task.due_time).isBefore(dayjs())) return '已过期'
  return '待完成'
})

watch(() => props.task, (t) => {
  if (t) {
    titleText.value = t.title
    descText.value = t.description || ''
    categoryId.value = t.category_id || 0
    priority.value = t.priority
    dueTime.value = t.due_time ? dayjs(t.due_time).format('YYYY-MM-DDTHH:mm') : ''
    reminders.value = (t.reminders || []).map(r => ({
      id: r.id,
      remind_time: dayjs(r.remind_time).format('YYYY-MM-DDTHH:mm'),
    }))

    if (t.repeat_rule && t.repeat_rule.is_active) {
      repeatType.value = t.repeat_rule.repeat_type
      try {
        const config = JSON.parse(t.repeat_rule.repeat_config || '{}')
        if (t.repeat_rule.repeat_type === 'weekly') weekdays.value = config.weekdays || []
        if (t.repeat_rule.repeat_type === 'monthly') monthDay.value = config.day_of_month || 1
        if (t.repeat_rule.repeat_type === 'custom') {
          customInterval.value = config.interval || 1
          customUnit.value = config.unit || 'day'
        }
      } catch { /* ignore */ }
    } else {
      repeatType.value = ''
      weekdays.value = []
      monthDay.value = 1
      customInterval.value = 1
      customUnit.value = 'day'
    }
  }
}, { immediate: true })

function startEditTitle() {
  editingTitle.value = true
  nextTick(() => titleInput.value?.focus())
}

function cancelEditTitle() {
  editingTitle.value = false
  titleText.value = props.task?.title || ''
}

async function saveTitle() {
  editingTitle.value = false
  const title = titleText.value.trim()
  if (!title || title === props.task?.title) return
  await saveField('title', title)
}

async function saveField(field: string, value: any) {
  if (!props.task) return
  try {
    await taskStore.updateTask(props.task.id, { [field]: value } as any)
  } catch (e: any) {
    notify.error('保存失败', e.message)
  }
}

const debouncedSave = debounce(() => {
  saveField('description', descText.value)
}, 500)

async function saveDueTime() {
  const v = dueTime.value ? dayjs(dueTime.value).toISOString() : null
  await saveField('due_time', v)
}

async function addReminder() {
  if (!props.task || reminders.value.length >= 3) return
  const defaultTime = dueTime.value
    ? dayjs(dueTime.value).subtract(30, 'minute').format('YYYY-MM-DDTHH:mm')
    : dayjs().add(1, 'hour').format('YYYY-MM-DDTHH:mm')
  try {
    const res = await apiAddReminder(props.task.id, dayjs(defaultTime).toISOString())
    reminders.value.push({
      id: res.data.data.id,
      remind_time: defaultTime,
    })
    notify.success('提醒已添加')
  } catch (e: any) {
    notify.error('添加提醒失败', e.message)
  }
}

async function updateReminder(r: { id?: number; remind_time: string }) {
  if (!r.id) return
  try {
    await apiUpdateReminder(r.id, { remind_time: dayjs(r.remind_time).toISOString() })
  } catch (e: any) {
    notify.error('更新提醒失败', e.message)
  }
}

async function removeReminder(r: { id?: number; remind_time: string }) {
  if (!r.id) return
  try {
    await apiDeleteReminder(r.id)
    reminders.value = reminders.value.filter(x => x.id !== r.id)
    notify.success('提醒已删除')
  } catch (e: any) {
    notify.error('删除提醒失败', e.message)
  }
}

async function saveRepeat() {
  if (!props.task) return
  try {
    if (!repeatType.value) {
      if (props.task.repeat_rule?.id) {
        await deleteRepeatRule(props.task.repeat_rule.id)
      }
      return
    }

    let config = '{}'
    if (repeatType.value === 'weekly') config = JSON.stringify({ weekdays: weekdays.value })
    if (repeatType.value === 'monthly') config = JSON.stringify({ day_of_month: monthDay.value })
    if (repeatType.value === 'custom') config = JSON.stringify({ interval: customInterval.value, unit: customUnit.value })

    if (props.task.repeat_rule?.id) {
      await updateRepeatRule(props.task.repeat_rule.id, {
        repeat_type: repeatType.value,
        repeat_config: config,
        is_active: true,
      })
    } else {
      await setRepeatRule(props.task.id, repeatType.value, config)
    }
    notify.success('重复规则已保存')
  } catch (e: any) {
    notify.error('保存重复规则失败', e.message)
  }
}

function toggleWeekday(day: number) {
  const idx = weekdays.value.indexOf(day)
  if (idx >= 0) weekdays.value.splice(idx, 1)
  else weekdays.value.push(day)
  saveRepeat()
}

function confirmDelete() {
  showDeleteConfirm.value = true
}

async function doDelete() {
  if (!props.task) return
  showDeleteConfirm.value = false
  try {
    await taskStore.deleteTask(props.task.id)
    notify.success('任务已删除')
    emit('close')
  } catch (e: any) {
    notify.error('删除失败', e.message)
  }
}
</script>

<style scoped>
.detail-panel {
  width: 380px;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--bg-white);
  flex-shrink: 0;
}

.detail-header {
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.detail-title-row {
  flex: 1;
  min-width: 0;
}

.detail-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-title);
  cursor: pointer;
  line-height: 24px;
  word-break: break-all;
}

.detail-title:hover {
  color: var(--primary);
}

.title-input {
  width: 100%;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-title);
  border: 1px solid var(--primary);
  border-radius: 4px;
  padding: 2px 6px;
  outline: none;
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.status-tag {
  display: inline-block;
  font-size: 11px;
  font-weight: 500;
  padding: 2px 8px;
  border-radius: 9999px;
  margin-top: 6px;
}

.status-pending { background: var(--p2-bg); color: var(--p2); }
.status-completed { background: var(--success-bg); color: var(--success); }
.status-overdue { background: var(--error-bg); color: var(--error); }

.close-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  flex-shrink: 0;
}

.close-btn:hover {
  background: var(--divider-light);
}

.detail-body {
  flex: 1;
  overflow-y: auto;
  padding: 16px 20px;
}

.field-group {
  margin-bottom: 16px;
}

.field-group label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 6px;
}

.desc-textarea {
  width: 100%;
  border: 1px solid var(--border);
  border-radius: var(--radius-input);
  padding: 8px 12px;
  font-size: 14px;
  outline: none;
  resize: vertical;
  max-height: 120px;
  transition: border-color 0.15s;
}

.desc-textarea:focus {
  border-color: var(--primary);
}

.field-select,
.field-input {
  width: 100%;
  height: 36px;
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 0 10px;
  font-size: 13px;
  outline: none;
  background: white;
  transition: border-color 0.15s;
}

.field-select:focus,
.field-input:focus {
  border-color: var(--primary);
}

.field-select.short,
.field-input.short {
  width: 80px;
}

.reminder-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 6px;
}

.reminder-input {
  flex: 1;
}

.icon-btn-sm {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 4px;
  border-radius: 4px;
  display: flex;
  align-items: center;
}

.icon-btn-sm:hover {
  color: var(--error);
  background: var(--error-bg);
}

.add-reminder-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  background: none;
  border: 1px dashed var(--border);
  border-radius: 6px;
  padding: 6px 12px;
  font-size: 12px;
  color: var(--text-secondary);
  cursor: pointer;
  width: 100%;
  justify-content: center;
  transition: all 0.15s;
}

.add-reminder-btn:hover {
  border-color: var(--primary);
  color: var(--primary);
}

.repeat-config {
  margin-top: 8px;
}

.config-label {
  font-size: 12px !important;
  color: var(--text-secondary) !important;
  margin-bottom: 4px;
}

.weekday-picker {
  display: flex;
  gap: 4px;
}

.weekday-btn {
  width: 32px;
  height: 32px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: white;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.15s;
  color: var(--text-body);
}

.weekday-btn:hover {
  border-color: var(--primary);
}

.weekday-btn.active {
  background: var(--primary);
  color: white;
  border-color: var(--primary);
}

.custom-repeat {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--text-body);
}

.detail-footer {
  padding: 12px 20px;
  border-top: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.footer-left {
  display: flex;
  gap: 8px;
}

.ghost-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  background: none;
  border: none;
  font-size: 13px;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 6px 10px;
  border-radius: 6px;
  transition: all 0.15s;
}

.ghost-btn:hover {
  background: var(--divider-light);
}

.ghost-btn.danger:hover {
  background: var(--error-bg);
  color: var(--error);
}

.time-text {
  font-size: 11px;
  color: var(--text-placeholder);
}
</style>
