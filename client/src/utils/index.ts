import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

export function formatDate(date: string | null | undefined, format: string = 'YYYY-MM-DD HH:mm'): string {
  if (!date) return ''
  return dayjs(date).format(format)
}

export function formatRelative(date: string | null | undefined): string {
  if (!date) return ''
  return dayjs(date).fromNow()
}

export function isOverdue(dueTime: string | null | undefined): boolean {
  if (!dueTime) return false
  return dayjs(dueTime).isBefore(dayjs())
}

export function isDueSoon(dueTime: string | null | undefined): boolean {
  if (!dueTime) return false
  const due = dayjs(dueTime)
  return due.isAfter(dayjs()) && due.diff(dayjs(), 'hour') < 24
}

export function debounce<T extends (...args: any[]) => any>(fn: T, delay: number): T {
  let timer: ReturnType<typeof setTimeout>
  return ((...args: any[]) => {
    clearTimeout(timer)
    timer = setTimeout(() => fn(...args), delay)
  }) as unknown as T
}

export function getInitials(name: string): string {
  return name.charAt(0).toUpperCase()
}

export const PRESET_COLORS = [
  '#4F46E5', '#2563EB', '#0891B2', '#059669',
  '#65A30D', '#CA8A04', '#EA580C', '#DC2626',
  '#DB2777', '#9333EA', '#6B7280', '#78716C',
]
