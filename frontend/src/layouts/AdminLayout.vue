<template>
  <div class="admin-layout">
    <el-container>
      <el-aside width="220px" class="aside">
        <div class="logo">
          <span class="logo-icon">⚡</span>
          <span>易载管理后台</span>
        </div>
        <el-menu
          :default-active="route.path"
          router
          background-color="#111827"
          text-color="#94a3b8"
          active-text-color="#3b82f6"
        >
          <el-menu-item index="/admin">
            <el-icon><DataAnalysis /></el-icon>
            <span>Dashboard</span>
          </el-menu-item>
          <el-menu-item index="/admin/categories">
            <el-icon><Folder /></el-icon>
            <span>分类管理</span>
          </el-menu-item>
          <el-menu-item index="/admin/tools">
            <el-icon><Box /></el-icon>
            <span>工具管理</span>
          </el-menu-item>
          <el-menu-item index="/admin/admins">
            <el-icon><User /></el-icon>
            <span>管理员</span>
          </el-menu-item>
          <el-menu-item index="/admin/blacklist">
            <el-icon><Lock /></el-icon>
            <span>黑名单</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      <el-container>
        <el-header class="top-header">
          <div class="header-info">
            <span>{{ adminStore.adminInfo?.nickname || adminStore.adminInfo?.username || '管理员' }}</span>
          </div>
          <el-button text @click="handleLogout">退出登录</el-button>
        </el-header>
        <el-main class="main-content">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup>
import { useRoute, useRouter } from 'vue-router'
import { useAdminStore } from '@/store/admin'
import { DataAnalysis, Folder, Box, User, Lock } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const adminStore = useAdminStore()

function handleLogout() {
  adminStore.logout()
  router.push('/admin/login')
}
</script>

<style scoped>
.admin-layout {
  height: 100vh;
  background: #0a0e17;
}
.admin-layout .el-container {
  height: 100%;
}
.aside {
  background: #111827;
  border-right: 1px solid #1e293b;
  overflow-y: auto;
  height: 100vh;
}
.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 16px 20px;
  color: #e0e6ed;
  font-size: 16px;
  font-weight: 700;
  border-bottom: 1px solid #1e293b;
}
.logo-icon {
  font-size: 20px;
}
.top-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #111827;
  border-bottom: 1px solid #1e293b;
  color: #e0e6ed;
}
.main-content {
  background: #0a0e17;
  color: #e0e6ed;
  overflow-y: auto;
  flex: 1;
  padding: 20px;
}
</style>
