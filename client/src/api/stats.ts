import request from './request'
import type { ApiResponse, StatsOverview, CategoryStats, TrendData, PriorityStats } from '../types'

export function getOverview() {
  return request.get<ApiResponse<StatsOverview>>('/stats/overview')
}

export function getCategoryStats() {
  return request.get<ApiResponse<CategoryStats[]>>('/stats/category')
}

export function getTrend(days: number = 7) {
  return request.get<ApiResponse<TrendData[]>>('/stats/trend', { params: { days } })
}

export function getPriorityStats() {
  return request.get<ApiResponse<PriorityStats[]>>('/stats/priority')
}
