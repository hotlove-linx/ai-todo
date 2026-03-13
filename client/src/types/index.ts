// API Response
export interface ApiResponse<T = any> {
  code: number
  message: string
  data: T
}

// User
export interface User {
  id: number
  username: string
}

export interface LoginData {
  token: string
  expires_at: number
  user: User
}

// Category
export interface Category {
  id: number
  user_id: number
  name: string
  color: string
  is_default: boolean
  created_at: string
  updated_at: string
}

// Task
export interface Task {
  id: number
  user_id: number
  title: string
  description: string
  category_id: number
  priority: number
  status: 'pending' | 'completed'
  due_time: string | null
  is_deleted: boolean
  completed_at: string | null
  created_at: string
  updated_at: string
  category?: Category
  reminders?: Reminder[]
  repeat_rule?: RepeatRule
}

export interface TaskListResponse {
  tasks: Task[]
  total: number
  page: number
  page_size: number
}

export interface TaskQuery {
  status?: string
  category_id?: number
  priority?: number
  time_range?: string
  start_date?: string
  end_date?: string
  sort_by?: string
  sort_order?: string
  search?: string
  page?: number
  page_size?: number
}

// Reminder
export interface Reminder {
  id: number
  task_id: number
  remind_time: string
  status: 'pending' | 'fired' | 'ignored'
  created_at: string
}

// Repeat Rule
export interface RepeatRule {
  id: number
  task_id: number
  repeat_type: 'daily' | 'weekly' | 'monthly' | 'custom'
  repeat_config: string
  is_active: boolean
  created_at: string
  updated_at: string
}

// Stats
export interface StatsOverview {
  total_tasks: number
  completed_tasks: number
  pending_tasks: number
  overdue_tasks: number
  completion_rate: number
  today_completed: number
  today_created: number
  week_completed: number
  month_completed: number
}

export interface CategoryStats {
  category_id: number
  category_name: string
  category_color: string
  total_tasks: number
  completed_tasks: number
  completion_rate: number
}

export interface TrendData {
  date: string
  completed_count: number
  created_count: number
}

export interface PriorityStats {
  priority: number
  priority_name: string
  total_tasks: number
  completed_tasks: number
  completion_rate: number
}

// Priority helpers
export const PRIORITY_MAP: Record<number, { name: string; color: string; bg: string }> = {
  0: { name: '紧急', color: '#DC2626', bg: '#FEE2E2' },
  1: { name: '高优先级', color: '#EA580C', bg: '#FFF7ED' },
  2: { name: '普通', color: '#2563EB', bg: '#DBEAFE' },
  3: { name: '低优先级', color: '#6B7280', bg: '#F3F4F6' },
}
