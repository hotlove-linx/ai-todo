import request from './request'
import type { ApiResponse, Task, TaskListResponse, TaskQuery } from '../types'

export function getTasks(query: TaskQuery = {}) {
  return request.get<ApiResponse<TaskListResponse>>('/tasks', { params: query })
}

export function getTask(id: number) {
  return request.get<ApiResponse<Task>>(`/tasks/${id}`)
}

export function createTask(data: Partial<Task>) {
  return request.post<ApiResponse<Task>>('/tasks', data)
}

export function updateTask(id: number, data: Partial<Task>) {
  return request.put<ApiResponse<Task>>(`/tasks/${id}`, data)
}

export function deleteTask(id: number) {
  return request.delete<ApiResponse>(`/tasks/${id}`)
}

export function completeTask(id: number) {
  return request.put<ApiResponse<Task>>(`/tasks/${id}/complete`)
}

export function restoreTask(id: number) {
  return request.put<ApiResponse<Task>>(`/tasks/${id}/restore`)
}
