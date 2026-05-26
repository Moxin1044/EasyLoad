<template>
  <div class="tools-page">
    <div class="page-header">
      <h2>工具管理</h2>
      <el-button type="primary" @click="showToolDialog(null)">新增工具</el-button>
    </div>

    <!-- 筛选 -->
    <div class="filter-bar">
      <el-input v-model="keyword" placeholder="搜索工具名称" clearable style="width: 200px" @keyup.enter="loadTools" />
      <el-tree-select v-model="filterCategory" :data="categoryOptions" :props="{ label: 'name', value: 'id' }"
        check-strictly clearable placeholder="选择分类" style="width: 200px" />
      <el-select v-model="filterStatus" clearable placeholder="状态" style="width: 120px">
        <el-option label="上架" :value="1" />
        <el-option label="下架" :value="0" />
      </el-select>
      <el-button @click="loadTools">查询</el-button>
    </div>

    <el-table :data="tools" v-loading="loading" style="width: 100%">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column label="图标" width="60">
        <template #default="{ row }">
          <img v-if="row.icon" :src="row.icon" style="width:32px;height:32px;border-radius:4px" />
          <span v-else>📦</span>
        </template>
      </el-table-column>
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="category.name" label="分类" width="120" />
      <el-table-column prop="download_count" label="下载量" width="80" />
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
            {{ row.status === 1 ? '上架' : '下架' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="280">
        <template #default="{ row }">
          <el-button size="small" @click="showToolDialog(row)">编辑</el-button>
          <el-button size="small" @click="$router.push(`/admin/tools/${row.id}/versions`)">版本</el-button>
          <el-button size="small" :type="row.status === 1 ? 'warning' : 'success'"
            @click="toggleStatus(row)">{{ row.status === 1 ? '下架' : '上架' }}</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pagination">
      <el-pagination v-model:current-page="page" :page-size="size" :total="total"
        layout="prev, pager, next" @current-change="loadTools" />
    </div>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingTool ? '编辑工具' : '新增工具'" width="600px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="分类" required>
          <el-tree-select v-model="form.category_id" :data="categoryOptions" :props="{ label: 'name', value: 'id' }"
            check-strictly placeholder="选择分类" style="width: 100%" />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" placeholder="图标URL" />
        </el-form-item>
        <el-form-item label="简介">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="标签">
          <el-input v-model="form.tags" placeholder="逗号分隔" />
        </el-form-item>
        <el-form-item label="视频URL">
          <el-input v-model="form.video_url" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getToolList, createTool, updateTool, deleteTool, updateToolStatus } from '@/api/tool'
import { getCategoryTree } from '@/api/category'
import { ElMessage, ElMessageBox } from 'element-plus'

const tools = ref([])
const loading = ref(false)
const page = ref(1)
const size = ref(20)
const total = ref(0)
const keyword = ref('')
const filterCategory = ref(null)
const filterStatus = ref(null)
const categoryOptions = ref([])

const dialogVisible = ref(false)
const editingTool = ref(null)
const form = ref({ category_id: null, name: '', icon: '', description: '', tags: '', video_url: '', sort: 0 })

onMounted(async () => {
  await loadCategories()
  await loadTools()
})

async function loadCategories() {
  try {
    const res = await getCategoryTree()
    categoryOptions.value = res.data || []
  } catch {}
}

async function loadTools() {
  loading.value = true
  try {
    const params = { page: page.value, size: size.value }
    if (keyword.value) params.keyword = keyword.value
    if (filterCategory.value) params.category_id = filterCategory.value
    if (filterStatus.value !== null && filterStatus.value !== '') params.status = filterStatus.value
    const res = await getToolList(params)
    tools.value = res.data.list || []
    total.value = res.data.total || 0
  } catch {} finally {
    loading.value = false
  }
}

function showToolDialog(tool) {
  editingTool.value = tool
  if (tool) {
    form.value = {
      category_id: tool.category_id,
      name: tool.name,
      icon: tool.icon || '',
      description: tool.description || '',
      tags: tool.tags || '',
      video_url: tool.video_url || '',
      sort: tool.sort || 0
    }
  } else {
    form.value = { category_id: null, name: '', icon: '', description: '', tags: '', video_url: '', sort: 0 }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.value.name || !form.value.category_id) {
    ElMessage.warning('请填写必填项')
    return
  }
  try {
    if (editingTool.value) {
      await updateTool(editingTool.value.id, form.value)
      ElMessage.success('更新成功')
    } else {
      await createTool(form.value)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    await loadTools()
  } catch {}
}

async function toggleStatus(tool) {
  const newStatus = tool.status === 1 ? 0 : 1
  try {
    await updateToolStatus(tool.id, { status: newStatus })
    ElMessage.success('操作成功')
    await loadTools()
  } catch {}
}

async function handleDelete(tool) {
  try {
    await ElMessageBox.confirm(`确定删除工具"${tool.name}"？`, '提示', { type: 'warning' })
    await deleteTool(tool.id)
    ElMessage.success('删除成功')
    await loadTools()
  } catch {}
}
</script>

<style scoped>
.tools-page {
  min-height: calc(100vh - 120px);
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.page-header h2 { color: #e0e6ed; margin: 0; }
.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}
.pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}
</style>
