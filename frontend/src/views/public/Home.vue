<template>
  <div class="home">
    <!-- 分类导航 -->
    <div class="category-nav">
      <el-button
        :type="!selectedCategory ? 'primary' : ''"
        @click="selectedCategory = null; loadTools()"
      >全部</el-button>
      <el-button
        v-for="cat in categories"
        :key="cat.id"
        :type="selectedCategory === cat.id ? 'primary' : ''"
        @click="selectedCategory = cat.id; loadTools()"
      >{{ cat.name }}</el-button>
    </div>

    <!-- 工具列表 -->
    <div class="tool-grid" v-loading="loading">
      <div
        v-for="tool in tools"
        :key="tool.id"
        class="tool-card"
        @click="$router.push(`/tool/${tool.id}`)"
      >
        <div class="tool-icon">
          <img v-if="tool.icon" :src="tool.icon" alt="" />
          <span v-else class="default-icon">📦</span>
        </div>
        <div class="tool-info">
          <h3>{{ tool.name }}</h3>
          <p class="tool-desc">{{ tool.description || '暂无简介' }}</p>
          <div class="tool-meta">
            <span v-if="tool.versions && tool.versions.length">v{{ tool.versions[0]?.version }}</span>
            <span>{{ formatSize(tool.versions?.[0]?.file_size) }}</span>
            <span>↓ {{ tool.download_count }}</span>
          </div>
        </div>
      </div>
    </div>

    <el-empty v-if="!loading && tools.length === 0" description="暂无工具" />

    <div class="pagination" v-if="total > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next"
        @current-change="loadTools"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getPublicTools, getPublicCategoryTree } from '@/api/tool'

const tools = ref([])
const categories = ref([])
const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)
const selectedCategory = ref(null)

onMounted(async () => {
  await loadCategories()
  await loadTools()
})

async function loadCategories() {
  try {
    const res = await getPublicCategoryTree()
    categories.value = flattenCategories(res.data || [])
  } catch {}
}

function flattenCategories(tree) {
  let result = []
  for (const cat of tree) {
    result.push(cat)
    if (cat.children && cat.children.length) {
      result = result.concat(flattenCategories(cat.children))
    }
  }
  return result
}

async function loadTools() {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      size: pageSize.value
    }
    if (selectedCategory.value) {
      params.category_id = selectedCategory.value
    }
    const res = await getPublicTools(params)
    tools.value = res.data.list || []
    total.value = res.data.total || 0
  } catch {} finally {
    loading.value = false
  }
}

function formatSize(bytes) {
  if (!bytes) return '-'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0
  let size = bytes
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024
    i++
  }
  return size.toFixed(1) + units[i]
}
</script>

<style scoped>
.home {
  max-width: 1200px;
  margin: 0 auto;
}
.category-nav {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}
.tool-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}
.tool-card {
  background: #111827;
  border: 1px solid #1e293b;
  border-radius: 12px;
  padding: 20px;
  cursor: pointer;
  transition: all 0.3s;
  display: flex;
  gap: 16px;
}
.tool-card:hover {
  border-color: #3b82f6;
  transform: translateY(-2px);
  box-shadow: 0 4px 20px rgba(59, 130, 246, 0.15);
}
.tool-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.tool-icon img {
  width: 48px;
  height: 48px;
  border-radius: 8px;
}
.default-icon {
  font-size: 32px;
}
.tool-info {
  flex: 1;
  min-width: 0;
}
.tool-info h3 {
  margin: 0 0 4px;
  color: #e0e6ed;
  font-size: 15px;
}
.tool-desc {
  color: #64748b;
  font-size: 13px;
  margin: 0 0 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tool-meta {
  display: flex;
  gap: 12px;
  color: #475569;
  font-size: 12px;
}
.pagination {
  display: flex;
  justify-content: center;
  margin-top: 24px;
}
</style>
