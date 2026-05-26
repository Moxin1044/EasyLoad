<template>
  <div class="categories-page">
    <div class="page-header">
      <h2>分类管理</h2>
      <el-button type="primary" @click="showDialog(null)">新增分类</el-button>
    </div>

    <el-table :data="treeData" row-key="id" :tree-props="{ children: 'children' }" style="width: 100%"
      class="dark-table">
      <el-table-column prop="name" label="分类名称" />
      <el-table-column prop="icon" label="图标" width="80">
        <template #default="{ row }">
          <img v-if="row.icon" :src="row.icon" style="width:24px;height:24px" />
          <span v-else>-</span>
        </template>
      </el-table-column>
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="showDialog(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingCat ? '编辑分类' : '新增分类'" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="父级分类">
          <el-tree-select v-model="form.parent_id" :data="parentOptions" :props="{ label: 'name', value: 'id' }"
            check-strictly clearable placeholder="无（顶级分类）" style="width: 100%" />
        </el-form-item>
        <el-form-item label="分类名称" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" placeholder="图标URL" />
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
import { ref, computed, onMounted } from 'vue'
import { getCategoryTree, createCategory, updateCategory, deleteCategory } from '@/api/category'
import { ElMessage, ElMessageBox } from 'element-plus'

const treeData = ref([])
const dialogVisible = ref(false)
const editingCat = ref(null)
const form = ref({ parent_id: 0, name: '', icon: '', sort: 0 })

const parentOptions = computed(() => {
  return [{ id: 0, name: '无（顶级分类）', children: treeData.value }]
})

onMounted(() => loadTree())

async function loadTree() {
  try {
    const res = await getCategoryTree()
    treeData.value = res.data || []
  } catch {}
}

function showDialog(cat) {
  editingCat.value = cat
  if (cat) {
    form.value = { parent_id: cat.parent_id, name: cat.name, icon: cat.icon || '', sort: cat.sort || 0 }
  } else {
    form.value = { parent_id: 0, name: '', icon: '', sort: 0 }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.value.name) {
    ElMessage.warning('请输入分类名称')
    return
  }
  try {
    if (editingCat.value) {
      await updateCategory(editingCat.value.id, form.value)
      ElMessage.success('更新成功')
    } else {
      await createCategory(form.value)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    await loadTree()
  } catch {}
}

async function handleDelete(cat) {
  try {
    await ElMessageBox.confirm(`确定删除分类"${cat.name}"？`, '提示', { type: 'warning' })
    await deleteCategory(cat.id)
    ElMessage.success('删除成功')
    await loadTree()
  } catch {}
}
</script>

<style scoped>
.categories-page {
  min-height: calc(100vh - 120px);
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.page-header h2 {
  color: #e0e6ed;
  margin: 0;
}
</style>
