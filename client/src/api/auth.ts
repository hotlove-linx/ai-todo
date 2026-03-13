import request from './request'
import type { ApiResponse, LoginData, User } from '../types'

export function login(username: string, password: string, remember_days: number = 0) {
  return request.post<ApiResponse<LoginData>>('/auth/login', { username, password, remember_days })
}

export function register(username: string, password: string, confirm_password: string) {
  return request.post<ApiResponse<User>>('/auth/register', { username, password, confirm_password })
}

export function logout() {
  return request.post<ApiResponse>('/auth/logout')
}

export function changePassword(old_password: string, new_password: string, confirm_password: string) {
  return request.put<ApiResponse>('/user/password', { old_password, new_password, confirm_password })
}
