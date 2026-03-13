import request from './request'
import type { ApiResponse, RepeatRule } from '../types'

export function setRepeatRule(taskId: number, repeat_type: string, repeat_config?: string) {
  return request.post<ApiResponse<RepeatRule>>(`/tasks/${taskId}/repeat`, { repeat_type, repeat_config })
}

export function updateRepeatRule(id: number, data: { repeat_type?: string; repeat_config?: string; is_active?: boolean }) {
  return request.put<ApiResponse<RepeatRule>>(`/repeat-rules/${id}`, data)
}

export function deleteRepeatRule(id: number) {
  return request.delete<ApiResponse>(`/repeat-rules/${id}`)
}
