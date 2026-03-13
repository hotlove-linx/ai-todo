import request from './request'
import type { ApiResponse, Reminder } from '../types'

export function getReminders(taskId: number) {
  return request.get<ApiResponse<Reminder[]>>(`/tasks/${taskId}/reminders`)
}

export function addReminder(taskId: number, remind_time: string) {
  return request.post<ApiResponse<Reminder>>(`/tasks/${taskId}/reminders`, { remind_time })
}

export function updateReminder(id: number, data: { remind_time?: string; status?: string }) {
  return request.put<ApiResponse<Reminder>>(`/reminders/${id}`, data)
}

export function deleteReminder(id: number) {
  return request.delete<ApiResponse>(`/reminders/${id}`)
}

export function getPendingReminders() {
  return request.get<ApiResponse<Reminder[]>>('/reminders/pending')
}
