<template>
  <div class="public-layout">
    <el-header class="header">
      <div class="logo" @click="$router.push('/')">
        <span class="logo-icon">⚡</span>
        <span class="logo-text">易载 EasyLoad</span>
      </div>
      <div class="header-right">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索工具..."
          class="search-input"
          @keyup.enter="handleSearch"
          clearable
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button text @click="$router.push('/admin/login')">
          <el-icon><Setting /></el-icon> 管理后台
        </el-button>
      </div>
    </el-header>
    <el-main class="main">
      <router-view />
    </el-main>
    <el-footer class="footer">
      易载 EasyLoad - 企业级高速资源分发平台
    </el-footer>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Setting } from '@element-plus/icons-vue'

const router = useRouter()
const searchKeyword = ref('')

function handleSearch() {
  if (searchKeyword.value.trim()) {
    router.push({ name: 'Search', query: { keyword: searchKeyword.value } })
  }
}
</script>

<style scoped>
.public-layout {
  min-height: 100vh;
  background: #0a0e17;
  color: #e0e6ed;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #111827;
  border-bottom: 1px solid #1e293b;
  padding: 0 24px;
  height: 64px;
}
.logo {
  display: flex;
  align-items: center;
  cursor: pointer;
  gap: 8px;
}
.logo-icon {
  font-size: 24px;
}
.logo-text {
  font-size: 20px;
  font-weight: 700;
  background: linear-gradient(135deg, #3b82f6, #8b5cf6);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}
.search-input {
  width: 300px;
}
.search-input :deep(.el-input__wrapper) {
  background: #1e293b;
  border-color: #334155;
}
.main {
  min-height: calc(100vh - 128px);
  padding: 24px;
}
.footer {
  text-align: center;
  color: #64748b;
  font-size: 13px;
  background: #111827;
  border-top: 1px solid #1e293b;
}
</style>
