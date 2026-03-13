<template>
  <Modal :visible="visible" title="创建任务" :width="520" :closable="true" @close="emit('close')">
    <div class="form-group">
      <label>任务标题 <span class="required">*</span></label>
      <input v-model="form.title" class="input" placeholder="请输入任务标题" maxlength="100" />
      <span v-if="errors.title" class="error-text">{{ errors.title }}</span>
    </div>

    <div class="form-group">
      <label>任务描述</label>
      <textarea v-model="form.description" class="textarea" placeholder="请输入任务描述" maxlength="500" rows="3" />
    </div>

    <div class="form-row">
      <div class="form-group flex-1">
        <label>分类</label>
        <select v-model="form.category_id" class="input select">
          <option :value="0">不选择</option>
          <option v-for="cat in categoryStore.categories" :key="cat.id" :value="cat.id">
            {{ cat.name }}
          </option>
        </select>
      </div>

      <div class="form-group flex-1">
        <label>优先级</label>
        <select v-model="form.priority" class="input select">
          <option :value="0">P0 紧急</option>
          <option :value="1">P1 高</option>
          <option :value="2">P2 普通</option>
          <option :value="3">P3 低</option>
        </select>
      </div>
    </div>

    <div class="form-group">
      <label>截止时间</label>
      <input v-model="form.due_time" type="datetime-local" class="input" />
      <div class="quick-dates">
        <button class="date-chip" @click="setQuickDate('today')">今天</button>
        <button class="date-chip" @click="setQuickDate('tomorrow')">明天</button>
        <button class="date-chip" @click="setQuickDate('weekend')">本周末</button>
        <button class="date-chip" @click="setQuickDate('nextMonday')">下周一</button>
      </div>
    </div>

    <template #footer>
      <button class="btn btn-secondary" @click="emit('close')">取消</button>
      <button class="btn btn-primary" :disabled="submitting" @click="submit">
        {{ submitting ? '创建中...' : '创建' }}
      </button>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import dayjs from 'dayjs'
import Modal from './Modal.vue'
import { useTaskStore } from '../stores/task'
import { useCategoryStore } from '../stores/category'
import { useNotificationStore } from '../stores/notification'

defineProps<{ visible: boolean }>()
const emit = defineEmits<{ close: []; created: [] }>()

const taskStore = useTaskStore()
const categoryStore = useCategoryStore()
const notify = useNotificationStore()

const form = reactive({
  title: '',
  description: '',
  category_id: 0,
  priority: 2,
  due_time: '',
})

const errors = reactive({ title: '' })
const submitting = ref(false)

function setQuickDate(type: string) {
  let d = dayjs()
  switch (type) {
    case 'today': d = d.endOf('day'); break
    case 'tomorrow': d = d.add(1, 'day').endOf('day'); break
    case 'weekend': d = d.day(6).endOf('day'); break
    case 'nextMonday': d = d.day(8).endOf('day'); break
  }
  form.due_time = d.format('YYYY-MM-DDTHH:mm')
}

async function submit() {
  errors.title = ''
  if (!form.title.trim()) {
    errors.title = '请输入任务标题'
    return
  }

  submitting.value = true
  try {
    const data: any = {
      title: form.title.trim(),
      description: form.description.trim(),
      priority: form.priority,
    }
    if (form.category_id) data.category_id = form.category_id
    if (form.due_time) data.due_time = dayjs(form.due_time).toISOString()

    await taskStore.createTask(data)
    notify.success('任务已创建')
    resetForm()
    emit('created')
  } catch (e: any) {
    notify.error('创建失败', e.message)
  } finally {
    submitting.value = false
  }
}

function resetForm() {
  form.title = ''
  form.description = ''
  form.category_id = 0
  form.priority = 2
  form.due_time = ''
  errors.title = ''
}
</script>

<style scoped>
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

.required {
  color: var(--error);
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
  background: white;
}

.input:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.select {
  cursor: pointer;
}

.textarea {
  width: 100%;
  border: 1px solid var(--border);
  border-radius: var(--radius-input);
  padding: 8px 12px;
  font-size: 14px;
  outline: none;
  resize: vertical;
  max-height: 120px;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.textarea:focus {
  border-color: var(--primary);
  box-shadow: 0 0 0 3px rgba(79, 70, 229, 0.1);
}

.form-row {
  display: flex;
  gap: 12px;
}

.flex-1 {
  flex: 1;
}

.quick-dates {
  display: flex;
  gap: 6px;
  margin-top: 8px;
}

.date-chip {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 9999px;
  background: white;
  font-size: 12px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.15s;
}

.date-chip:hover {
  border-color: var(--primary);
  color: var(--primary);
  background: var(--primary-light);
}

.error-text {
  display: block;
  margin-top: 4px;
  font-size: 12px;
  color: var(--error);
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

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn:active:not(:disabled) {
  transform: scale(0.98);
}

.btn-primary { background: var(--primary); color: white; }
.btn-primary:hover:not(:disabled) { background: var(--primary-hover); }
.btn-secondary { background: white; color: var(--text-body); border: 1px solid var(--border); }
.btn-secondary:hover { background: var(--divider-light); }
</style>
