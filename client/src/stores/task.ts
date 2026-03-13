import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as taskApi from '../api/task'
import type { Task, TaskQuery } from '../types'

export const useTaskStore = defineStore('task', () => {
  const tasks = ref<Task[]>([])
  const total = ref(0)
  const currentTask = ref<Task | null>(null)
  const loading = ref(false)
  const query = ref<TaskQuery>({
    page: 1,
    page_size: 50,
    sort_by: 'created_at',
    sort_order: 'desc',
  })

  async function fetchTasks(q?: Partial<TaskQuery>) {
    if (q) Object.assign(query.value, q)
    loading.value = true
    try {
      const res = await taskApi.getTasks(query.value)
      tasks.value = res.data.data.tasks || []
      total.value = res.data.data.total
    } finally {
      loading.value = false
    }
  }

  async function fetchTask(id: number) {
    const res = await taskApi.getTask(id)
    currentTask.value = res.data.data
    return res.data.data
  }

  async function createTask(data: Partial<Task>) {
    const res = await taskApi.createTask(data)
    await fetchTasks()
    return res.data.data
  }

  async function updateTask(id: number, data: Partial<Task>) {
    const res = await taskApi.updateTask(id, data)
    const updated = res.data.data
    const idx = tasks.value.findIndex((t) => t.id === id)
    if (idx !== -1) tasks.value[idx] = updated
    if (currentTask.value?.id === id) currentTask.value = updated
    return updated
  }

  async function deleteTask(id: number) {
    await taskApi.deleteTask(id)
    tasks.value = tasks.value.filter((t) => t.id !== id)
    if (currentTask.value?.id === id) currentTask.value = null
  }

  async function completeTask(id: number) {
    const res = await taskApi.completeTask(id)
    const updated = res.data.data
    const idx = tasks.value.findIndex((t) => t.id === id)
    if (idx !== -1) tasks.value[idx] = updated
    if (currentTask.value?.id === id) currentTask.value = updated
  }

  async function restoreTask(id: number) {
    const res = await taskApi.restoreTask(id)
    const updated = res.data.data
    const idx = tasks.value.findIndex((t) => t.id === id)
    if (idx !== -1) tasks.value[idx] = updated
    if (currentTask.value?.id === id) currentTask.value = updated
  }

  function selectTask(task: Task | null) {
    currentTask.value = task
  }

  return {
    tasks, total, currentTask, loading, query,
    fetchTasks, fetchTask, createTask, updateTask,
    deleteTask, completeTask, restoreTask, selectTask,
  }
})
