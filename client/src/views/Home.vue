<template>
  <div class="home-layout">
    <Sidebar @view-change="onViewChange" />
    <TaskList :view-title="viewTitle" />
    <TaskDetail :task="taskStore.currentTask" @close="taskStore.selectTask(null)" />
    <div v-if="!taskStore.currentTask" class="empty-detail">
      <FileText :size="48" class="empty-icon" />
      <p>选择一个任务查看详情</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { FileText } from 'lucide-vue-next'
import Sidebar from '../components/Sidebar.vue'
import TaskList from '../components/TaskList.vue'
import TaskDetail from '../components/TaskDetail.vue'
import { useTaskStore } from '../stores/task'
import { useCategoryStore } from '../stores/category'
import { useNotificationStore } from '../stores/notification'
import { getPendingReminders } from '../api/reminder'

const taskStore = useTaskStore()
const categoryStore = useCategoryStore()
const notify = useNotificationStore()

const viewTitle = ref('全部任务')
let reminderInterval: ReturnType<typeof setInterval>

onMounted(() => {
  taskStore.fetchTasks()
  categoryStore.fetchCategories()
  startReminderPolling()
})

onUnmounted(() => {
  if (reminderInterval) clearInterval(reminderInterval)
})

function onViewChange(view: string, categoryId?: number) {
  const queryMap: Record<string, any> = {
    all: { status: undefined, time_range: undefined, category_id: undefined },
    today: { time_range: 'today', status: undefined, category_id: undefined },
    week: { time_range: 'week', status: undefined, category_id: undefined },
    deleted: { status: 'deleted', time_range: undefined, category_id: undefined },
    category: { category_id: categoryId, status: undefined, time_range: undefined },
  }

  const titleMap: Record<string, string> = {
    all: '全部任务',
    today: '今天',
    week: '本周',
    deleted: '已删除',
  }

  if (view === 'category') {
    const cat = categoryStore.categories.find(c => c.id === categoryId)
    viewTitle.value = cat?.name || '分类'
  } else {
    viewTitle.value = titleMap[view] || '全部任务'
  }

  taskStore.selectTask(null)
  taskStore.fetchTasks({ ...queryMap[view], page: 1 })
}

function startReminderPolling() {
  checkReminders()
  reminderInterval = setInterval(checkReminders, 60000) // every minute
}

async function checkReminders() {
  try {
    const res = await getPendingReminders()
    const pending = res.data.data || []
    for (const r of pending) {
      // Show system notification
      if ('Notification' in window && Notification.permission === 'granted') {
        new Notification('任务提醒', {
          body: `任务提醒时间已到`,
          icon: '/favicon.ico',
        })
      }
      notify.info('任务提醒', '您有待处理的提醒')
    }
  } catch {
    // ignore polling errors
  }
}
</script>

<style scoped>
.home-layout {
  width: 100vw;
  height: 100vh;
  display: flex;
  overflow: hidden;
}

.empty-detail {
  width: 380px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--text-placeholder);
  flex-shrink: 0;
  background: var(--bg-white);
}

.empty-icon {
  opacity: 0.4;
}

.empty-detail p {
  font-size: 14px;
}
</style>
