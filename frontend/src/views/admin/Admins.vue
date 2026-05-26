<template>
  <div class="admins-page">
    <div class="page-header">
      <h2>管理员管理</h2>
      <el-button type="primary" @click="showDialog()">新增管理员</el-button>
    </div>

    <el-table :data="admins" v-loading="loading" style="width: 100%">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="username" label="用户名" />
      <el-table-column prop="nickname" label="昵称" />
      <el-table-column label="创建时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="showPasswordDialog(row)">修改密码</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 新增管理员弹窗 -->
    <el-dialog v-model="dialogVisible" title="新增管理员" width="400px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item label="密码" required>
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">确定</el-button>
      </template>
    </el-dialog>

    <!-- 修改密码弹窗 -->
    <el-dialog v-model="pwdDialogVisible" title="修改密码" width="400px">
      <el-form :model="pwdForm" label-width="80px">
        <el-form-item label="新密码" required>
          <el-input v-model="pwdForm.password" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwdDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdatePassword">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getAdminList, createAdmin, deleteAdmin, updatePassword } from '@/api/admin'
import { ElMessage, ElMessageBox } from 'element-plus'

const admins = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const pwdDialogVisible = ref(false)
const form = ref({ username: '', password: '', nickname: '' })
const pwdForm = ref({ id: null, password: '' })

onMounted(() => loadAdmins())

async function loadAdmins() {
  loading.value = true
  try {
    const res = await getAdminList({ page: 1, size: 100 })
    admins.value = res.data.list || []
  } catch {} finally {
    loading.value = false
  }
}

function showDialog() {
  form.value = { username: '', password: '', nickname: '' }
  dialogVisible.value = true
}

async function handleCreate() {
  if (!form.value.username || !form.value.password) {
    ElMessage.warning('请填写用户名和密码')
    return
  }
  try {
    await createAdmin(form.value)
    ElMessage.success('创建成功')
    dialogVisible.value = false
    await loadAdmins()
  } catch {}
}

function showPasswordDialog(admin) {
  pwdForm.value = { id: admin.id, password: '' }
  pwdDialogVisible.value = true
}

async function handleUpdatePassword() {
  if (!pwdForm.value.password || pwdForm.value.password.length < 6) {
    ElMessage.warning('密码至少6位')
    return
  }
  try {
    await updatePassword(pwdForm.value.id, { password: pwdForm.value.password })
    ElMessage.success('修改成功')
    pwdDialogVisible.value = false
  } catch {}
}

async function handleDelete(admin) {
  try {
    await ElMessageBox.confirm(`确定删除管理员"${admin.username}"？`, '提示', { type: 'warning' })
    await deleteAdmin(admin.id)
    ElMessage.success('删除成功')
    await loadAdmins()
  } catch {}
}

function formatTime(t) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}
</script>

<style scoped>
.admins-page {
  min-height: calc(100vh - 120px);
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.page-header h2 { color: #e0e6ed; margin: 0; }
</style>
