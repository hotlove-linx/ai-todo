import request from './request'
import type { ApiResponse, Category } from '../types'

export function getCategories() {
  return request.get<ApiResponse<Category[]>>('/categories')
}

export function createCategory(name: string, color: string) {
  return request.post<ApiResponse<Category>>('/categories', { name, color })
}

export function updateCategory(id: number, data: { name?: string; color?: string }) {
  return request.put<ApiResponse<Category>>(`/categories/${id}`, data)
}

export function deleteCategory(id: number) {
  return request.delete<ApiResponse>(`/categories/${id}`)
}
