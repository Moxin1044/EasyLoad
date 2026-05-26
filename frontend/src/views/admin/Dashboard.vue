<template>
  <div class="dashboard">
    <!-- 统计卡片 -->
    <el-row :gutter="16" class="stat-row">
      <el-col :span="4" v-for="item in statCards" :key="item.label">
        <div class="stat-card">
          <div class="stat-value">{{ item.value }}</div>
          <div class="stat-label">{{ item.label }}</div>
        </div>
      </el-col>
    </el-row>

    <!-- 流量图表 -->
    <div class="chart-section">
      <div class="section-header">
        <h3>网络吞吐量监控</h3>
        <el-radio-group v-model="trafficRange" size="small" @change="loadTraffic">
          <el-radio-button label="1h">1小时</el-radio-button>
          <el-radio-button label="24h">24小时</el-radio-button>
          <el-radio-button label="7d">7天</el-radio-button>
          <el-radio-button label="30d">30天</el-radio-button>
        </el-radio-group>
      </div>
      <div ref="trafficChart" class="chart-container"></div>
    </div>

    <el-row :gutter="16">
      <!-- 下载排行 -->
      <el-col :span="12">
        <div class="panel">
          <h3>下载排行 TOP10</h3>
          <div class="rank-list">
            <div v-for="(tool, idx) in topTools" :key="tool.id" class="rank-item">
              <span class="rank-index" :class="{ top: idx < 3 }">{{ idx + 1 }}</span>
              <span class="rank-name">{{ tool.name }}</span>
              <span class="rank-count">↓ {{ tool.download_count }}</span>
            </div>
          </div>
        </div>
      </el-col>

      <!-- 实时日志 -->
      <el-col :span="12">
        <div class="panel">
          <h3>最近操作日志</h3>
          <div class="log-list">
            <div v-for="log in recentLogs" :key="log.created_at" class="log-item">
              <span class="log-time">{{ formatTime(log.created_at) }}</span>
              <span class="log-action">{{ log.admin_name }} {{ formatOperation(log.operation) }} {{ log.target_name }}</span>
            </div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 系统监控 -->
    <div class="panel" style="margin-top: 16px">
      <h3>系统状态</h3>
      <el-row :gutter="16">
        <el-col :span="4" v-for="(value, key) in systemInfo" :key="key">
          <div class="sys-item">
            <span class="sys-label">{{ formatSysLabel(key) }}</span>
            <span class="sys-value" :class="{ ok: value === 'running', err: value === 'error' }">
              {{ value === 'running' ? '● 正常' : value === 'error' ? '● 异常' : value }}
            </span>
          </div>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getDashboardStats, getTrafficStats, getDownloadTop, getRecentLogs, getSystemInfo } from '@/api/dashboard'

const statCards = ref([
  { label: '分类数量', value: 0 },
  { label: '工具数量', value: 0 },
  { label: '版本数量', value: 0 },
  { label: '总下载次数', value: 0 },
  { label: '存储空间', value: '-' },
  { label: '在线下载', value: 0 },
])

const trafficRange = ref('24h')
const trafficChart = ref(null)
let chartInstance = null
const topTools = ref([])
const recentLogs = ref([])
const systemInfo = ref({})

let timer = null

onMounted(async () => {
  await loadStats()
  await loadTraffic()
  await loadTopTools()
  await loadLogs()
  await loadSystem()

  // 5秒自动刷新
  timer = setInterval(() => {
    loadStats()
    loadTraffic()
  }, 5000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
  if (chartInstance) chartInstance.dispose()
})

async function loadStats() {
  try {
    const res = await getDashboardStats()
    const d = res.data
    statCards.value[0].value = d.category_count || 0
    statCards.value[1].value = d.tool_count || 0
    statCards.value[2].value = d.version_count || 0
    statCards.value[3].value = d.total_downloads || 0
    statCards.value[4].value = formatSize(d.storage_size || 0)
    statCards.value[5].value = d.online_downloads || 0
  } catch {}
}

async function loadTraffic() {
  try {
    const res = await getTrafficStats({ range: trafficRange.value })
    await nextTick()
    renderChart(res.data || [])
  } catch {}
}

function renderChart(data) {
  if (!trafficChart.value) return
  if (!chartInstance) {
    chartInstance = echarts.init(trafficChart.value, 'dark')
  }
  const times = data.map(d => d.time)
  const downloads = data.map(d => d.download)
  const uploads = data.map(d => d.upload)

  chartInstance.setOption({
    backgroundColor: 'transparent',
    tooltip: { trigger: 'axis' },
    legend: { data: ['下载流量', '上传流量'], textStyle: { color: '#94a3b8' }, top: 0 },
    grid: { left: 60, right: 20, top: 40, bottom: 30 },
    xAxis: { type: 'category', data: times, axisLabel: { color: '#64748b' } },
    yAxis: { type: 'value', axisLabel: { color: '#64748b', formatter: formatSize } },
    series: [
      {
        name: '下载流量', type: 'line', smooth: true, data: downloads,
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(59,130,246,0.3)' },
          { offset: 1, color: 'rgba(59,130,246,0.01)' }
        ])},
        lineStyle: { color: '#3b82f6' },
        itemStyle: { color: '#3b82f6' }
      },
      {
        name: '上传流量', type: 'line', smooth: true, data: uploads,
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(139,92,246,0.3)' },
          { offset: 1, color: 'rgba(139,92,246,0.01)' }
        ])},
        lineStyle: { color: '#8b5cf6' },
        itemStyle: { color: '#8b5cf6' }
      }
    ]
  })
}

async function loadTopTools() {
  try {
    const res = await getDownloadTop()
    topTools.value = res.data || []
  } catch {}
}

async function loadLogs() {
  try {
    const res = await getRecentLogs()
    recentLogs.value = res.data || []
  } catch {}
}

async function loadSystem() {
  try {
    const res = await getSystemInfo()
    systemInfo.value = res.data || {}
  } catch {}
}

function formatSize(bytes) {
  if (!bytes) return '0B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let size = bytes
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024
    i++
  }
  return size.toFixed(1) + units[i]
}

function formatTime(t) {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN')
}

function formatOperation(op) {
  const map = {
    CREATE_TOOL: '上传了工具', DELETE_TOOL: '删除了工具', UPDATE_TOOL: '更新了工具',
    UPLOAD_VERSION: '上传了版本', DELETE_VERSION: '删除了版本',
    CREATE_CATEGORY: '创建了分类', DELETE_CATEGORY: '删除了分类',
    CREATE_ADMIN: '创建了管理员', DELETE_ADMIN: '删除了管理员', UPDATE_PASSWORD: '修改了密码',
    ON_TOOL: '上架了工具', OFF_TOOL: '下架了工具',
  }
  return map[op] || op
}

function formatSysLabel(key) {
  const map = {
    cpu_count: 'CPU核心', mem_alloc: '内存使用', mem_total: '总内存', goroutine_count: '协程数',
    redis_status: 'Redis', mysql_status: 'MySQL', mongo_status: 'MongoDB',
  }
  return map[key] || key
}
</script>

<style scoped>
.dashboard {
  padding: 0;
  min-height: calc(100vh - 120px);
}
.stat-row {
  margin-bottom: 16px;
}
.stat-card {
  background: #111827;
  border: 1px solid #1e293b;
  border-radius: 8px;
  padding: 16px;
  text-align: center;
}
.stat-value {
  font-size: 24px;
  font-weight: 700;
  color: #3b82f6;
}
.stat-label {
  color: #64748b;
  font-size: 13px;
  margin-top: 4px;
}
.chart-section {
  background: #111827;
  border: 1px solid #1e293b;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 16px;
}
.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.section-header h3 {
  color: #e0e6ed;
  margin: 0;
}
.chart-container {
  height: 300px;
}
.panel {
  background: #111827;
  border: 1px solid #1e293b;
  border-radius: 8px;
  padding: 20px;
}
.panel h3 {
  color: #e0e6ed;
  margin: 0 0 16px;
}
.rank-item {
  display: flex;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #1e293b;
}
.rank-index {
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  background: #1e293b;
  color: #64748b;
  font-size: 12px;
  margin-right: 12px;
}
.rank-index.top {
  background: #3b82f6;
  color: #fff;
}
.rank-name {
  flex: 1;
  color: #e0e6ed;
}
.rank-count {
  color: #64748b;
}
.log-item {
  padding: 6px 0;
  border-bottom: 1px solid #1e293b;
  font-size: 13px;
}
.log-time {
  color: #475569;
  margin-right: 12px;
}
.log-action {
  color: #94a3b8;
}
.sys-item {
  text-align: center;
  padding: 12px;
}
.sys-label {
  display: block;
  color: #64748b;
  font-size: 13px;
  margin-bottom: 4px;
}
.sys-value {
  font-size: 14px;
  font-weight: 600;
}
.sys-value.ok {
  color: #22c55e;
}
.sys-value.err {
  color: #ef4444;
}
</style>
