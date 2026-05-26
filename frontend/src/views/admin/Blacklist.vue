<template>
  <div class="blacklist-page">
    <div class="page-header">
      <h2>IP黑名单</h2>
      <el-button type="primary" @click="showAddDialog">添加黑名单</el-button>
    </div>

    <!-- 高频下载IP -->
    <div class="panel" style="margin-bottom: 16px">
      <h3>高频下载IP（24小时内）</h3>
      <el-table :data="highFreqIPs" size="small">
        <el-table-column prop="ip" label="IP地址" />
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="handleBlock(row.ip)">封禁</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 黑名单列表 -->
    <div class="panel">
      <h3>黑名单列表</h3>
      <el-table :data="blacklist" v-loading="loading">
        <el-table-column prop="ip" label="IP地址" />
        <el-table-column prop="reason" label="原因" />
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.auto_block ? 'danger' : 'warning'" size="small">
              {{ row.auto_block ? '自动封禁' : '手动封禁' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="封禁时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button size="small" type="danger" @click="handleUnblock(row.ip)">解封</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 添加弹窗 -->
    <el-dialog v-model="addDialogVisible" title="添加IP到黑名单" width="400px">
      <el-form :model="addForm" label-width="60px">
        <el-form-item label="IP" required>
          <el-input v-model="addForm.ip" placeholder="例如: 1.2.3.4" />
        </el-form-item>
        <el-form-item label="原因">
          <el-input v-model="addForm.reason" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdd">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getBlacklist, addBlacklist, removeBlacklist, getHighFrequencyIPs } from '@/api/dashboard'
import { ElMessage, ElMessageBox } from 'element-plus'

const blacklist = ref([])
const highFreqIPs = ref([])
const loading = ref(false)
const addDialogVisible = ref(false)
const addForm = ref({ ip: '', reason: '' })

onMounted(async () => {
  await loadBlacklist()
  await loadHighFreq()
})

async function loadBlacklist() {
  loading.value = true
  try {
    const res = await getBlacklist()
    blacklist.value = res.data || []
  } catch {} finally {
    loading.value = false
  }
}

async function loadHighFreq() {
  try {
    const res = await getHighFrequencyIPs()
    highFreqIPs.value = res.data || []
  } catch {}
}

function showAddDialog() {
  addForm.value = { ip: '', reason: '' }
  addDialogVisible.value = true
}

async function handleAdd() {
  if (!addForm.value.ip) {
    ElMessage.warning('请输入IP地址')
    return
  }
  try {
    await addBlacklist(addForm.value)
    ElMessage.success('添加成功')
    addDialogVisible.value = false
    await loadBlacklist()
  } catch {}
}

async function handleBlock(ip) {
  try {
    await addBlacklist({ ip, reason: '高频下载自动封禁' })
    ElMessage.success('封禁成功')
    await loadBlacklist()
    await loadHighFreq()
  } catch {}
}

async function handleUnblock(ip) {
  try {
    await ElMessageBox.confirm(`确定解封IP ${ip}？`, '提示', { type: 'warning' })
    await removeBlacklist(ip)
    ElMessage.success('解封成功')
    await loadBlacklist()
  } catch {}
}

function formatTime(t) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}
</script>

<style scoped>
.blacklist-page {
  min-height: calc(100vh - 120px);
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.page-header h2 { color: #e0e6ed; margin: 0; }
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
</style>
