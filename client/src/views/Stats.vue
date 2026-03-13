<template>
  <div class="stats-layout">
    <Sidebar @view-change="onViewChange" />
    <div class="stats-content">
      <h1 class="page-title">统计</h1>

      <!-- Summary Cards -->
      <div class="summary-cards">
        <div class="summary-card">
          <div class="card-value">{{ overview.total_tasks }}</div>
          <div class="card-label">总任务</div>
        </div>
        <div class="summary-card">
          <div class="card-value">{{ overview.completed_tasks }}</div>
          <div class="card-label">已完成</div>
        </div>
        <div class="summary-card">
          <div class="card-value rate">{{ overview.completion_rate.toFixed(1) }}%</div>
          <div class="card-label">完成率</div>
        </div>
        <div class="summary-card">
          <div class="card-value">{{ overview.today_completed }}</div>
          <div class="card-label">今日完成</div>
        </div>
      </div>

      <!-- Charts Row -->
      <div class="charts-row">
        <div class="chart-card trend-chart">
          <div class="chart-header">
            <h3>完成趋势</h3>
            <div class="chart-tabs">
              <button :class="{ active: trendDays === 7 }" @click="loadTrend(7)">最近7天</button>
              <button :class="{ active: trendDays === 30 }" @click="loadTrend(30)">最近30天</button>
            </div>
          </div>
          <div ref="trendChartRef" class="chart-body" />
        </div>
        <div class="chart-card category-chart">
          <div class="chart-header">
            <h3>分类统计</h3>
          </div>
          <div ref="categoryChartRef" class="chart-body" />
        </div>
      </div>

      <!-- Priority Chart -->
      <div class="chart-card priority-chart-card">
        <div class="chart-header">
          <h3>优先级分布</h3>
        </div>
        <div ref="priorityChartRef" class="chart-body" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import Sidebar from '../components/Sidebar.vue'
import * as statsApi from '../api/stats'
import { useRouter } from 'vue-router'
import type { StatsOverview } from '../types'

const router = useRouter()

const overview = reactive<StatsOverview>({
  total_tasks: 0,
  completed_tasks: 0,
  pending_tasks: 0,
  overdue_tasks: 0,
  completion_rate: 0,
  today_completed: 0,
  today_created: 0,
  week_completed: 0,
  month_completed: 0,
})

const trendDays = ref(7)
const trendChartRef = ref<HTMLElement>()
const categoryChartRef = ref<HTMLElement>()
const priorityChartRef = ref<HTMLElement>()

let trendChart: echarts.ECharts | null = null
let categoryChart: echarts.ECharts | null = null
let priorityChart: echarts.ECharts | null = null

onMounted(async () => {
  await loadOverview()
  await nextTick()
  initCharts()
  loadTrend(7)
  loadCategoryStats()
  loadPriorityStats()

  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  trendChart?.dispose()
  categoryChart?.dispose()
  priorityChart?.dispose()
  window.removeEventListener('resize', handleResize)
})

function handleResize() {
  trendChart?.resize()
  categoryChart?.resize()
  priorityChart?.resize()
}

function onViewChange(view: string) {
  if (view !== 'stats') router.push('/')
}

async function loadOverview() {
  try {
    const res = await statsApi.getOverview()
    Object.assign(overview, res.data.data)
  } catch { /* ignore */ }
}

function initCharts() {
  if (trendChartRef.value) trendChart = echarts.init(trendChartRef.value)
  if (categoryChartRef.value) categoryChart = echarts.init(categoryChartRef.value)
  if (priorityChartRef.value) priorityChart = echarts.init(priorityChartRef.value)
}

async function loadTrend(days: number) {
  trendDays.value = days
  try {
    const res = await statsApi.getTrend(days)
    const data = res.data.data || []
    trendChart?.setOption({
      tooltip: { trigger: 'axis' },
      grid: { left: 40, right: 20, top: 20, bottom: 30 },
      xAxis: {
        type: 'category',
        data: data.map(d => d.date.slice(5)),
        axisLine: { lineStyle: { color: '#E5E7EB' } },
        axisLabel: { color: '#6B7280', fontSize: 11 },
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        axisLine: { show: false },
        axisLabel: { color: '#6B7280', fontSize: 11 },
        splitLine: { lineStyle: { color: '#F3F4F6' } },
      },
      series: [
        {
          name: '完成数',
          type: 'line',
          smooth: true,
          data: data.map(d => d.completed_count),
          itemStyle: { color: '#4F46E5' },
          areaStyle: { color: 'rgba(79,70,229,0.1)' },
        },
        {
          name: '创建数',
          type: 'line',
          smooth: true,
          data: data.map(d => d.created_count),
          itemStyle: { color: '#10B981' },
          lineStyle: { type: 'dashed' },
        },
      ],
    })
  } catch { /* ignore */ }
}

async function loadCategoryStats() {
  try {
    const res = await statsApi.getCategoryStats()
    const data = res.data.data || []
    categoryChart?.setOption({
      tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
      legend: {
        orient: 'vertical',
        right: 10,
        top: 'center',
        textStyle: { fontSize: 12, color: '#374151' },
      },
      series: [{
        type: 'pie',
        radius: ['40%', '70%'],
        center: ['35%', '50%'],
        avoidLabelOverlap: false,
        label: { show: false },
        data: data.map(d => ({
          name: d.category_name,
          value: d.total_tasks,
          itemStyle: { color: d.category_color },
        })),
      }],
    })
  } catch { /* ignore */ }
}

async function loadPriorityStats() {
  try {
    const res = await statsApi.getPriorityStats()
    const data = res.data.data || []
    const colors = ['#DC2626', '#EA580C', '#2563EB', '#6B7280']
    const names = ['P0 紧急', 'P1 高', 'P2 普通', 'P3 低']
    priorityChart?.setOption({
      tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
      grid: { left: 80, right: 40, top: 10, bottom: 30 },
      xAxis: {
        type: 'value',
        minInterval: 1,
        axisLabel: { color: '#6B7280', fontSize: 11 },
        splitLine: { lineStyle: { color: '#F3F4F6' } },
      },
      yAxis: {
        type: 'category',
        data: data.map((d, i) => names[d.priority] || d.priority_name),
        axisLine: { show: false },
        axisTick: { show: false },
        axisLabel: { color: '#374151', fontSize: 12 },
      },
      series: [{
        type: 'bar',
        barWidth: 20,
        data: data.map((d, i) => ({
          value: d.total_tasks,
          itemStyle: { color: colors[d.priority] || '#6B7280', borderRadius: [0, 4, 4, 0] },
        })),
        label: {
          show: true,
          position: 'right',
          formatter: (p: any) => {
            const item = data[p.dataIndex]
            return `${item.total_tasks} (${item.completion_rate.toFixed(0)}%)`
          },
          color: '#6B7280',
          fontSize: 11,
        },
      }],
    })
  } catch { /* ignore */ }
}
</script>

<style scoped>
.stats-layout {
  width: 100vw;
  height: 100vh;
  display: flex;
  overflow: hidden;
}

.stats-content {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
  background: var(--bg-light);
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-title);
  margin-bottom: 24px;
}

.summary-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 24px;
}

.summary-card {
  background: white;
  border-radius: var(--radius-card);
  padding: 20px;
  box-shadow: var(--shadow-sm);
  border: 1px solid var(--border);
}

.card-value {
  font-size: 28px;
  font-weight: 700;
  color: var(--text-title);
  font-family: var(--font-mono);
}

.card-value.rate {
  color: var(--primary);
}

.card-label {
  font-size: 13px;
  color: var(--text-secondary);
  margin-top: 4px;
}

.charts-row {
  display: flex;
  gap: 16px;
  margin-bottom: 24px;
}

.chart-card {
  background: white;
  border-radius: var(--radius-card);
  padding: 16px;
  box-shadow: var(--shadow-sm);
  border: 1px solid var(--border);
}

.trend-chart {
  flex: 3;
}

.category-chart {
  flex: 2;
}

.priority-chart-card {
  margin-bottom: 24px;
}

.chart-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.chart-header h3 {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-title);
}

.chart-tabs {
  display: flex;
  gap: 4px;
}

.chart-tabs button {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: white;
  font-size: 12px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all 0.15s;
}

.chart-tabs button.active {
  background: var(--primary);
  color: white;
  border-color: var(--primary);
}

.chart-tabs button:hover:not(.active) {
  border-color: var(--primary);
  color: var(--primary);
}

.chart-body {
  height: 280px;
}
</style>
