<template>
  <div class="search-page">
    <h2>搜索结果: "{{ keyword }}"</h2>
    <div class="tool-grid" v-loading="loading">
      <div
        v-for="tool in tools"
        :key="tool.id"
        class="tool-card"
        @click="$router.push(`/tool/${tool.id}`)"
      >
        <div class="tool-icon">
          <img v-if="tool.icon" :src="tool.icon" alt="" />
          <span v-else>📦</span>
        </div>
        <div class="tool-info">
          <h3>{{ tool.name }}</h3>
          <p>{{ tool.description || '暂无简介' }}</p>
        </div>
      </div>
    </div>
    <el-empty v-if="!loading && tools.length === 0" description="未找到相关工具" />
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { searchTools } from '@/api/tool'

const route = useRoute()
const tools = ref([])
const loading = ref(false)
const keyword = ref('')

onMounted(() => {
  keyword.value = route.query.keyword || ''
  doSearch()
})

watch(() => route.query.keyword, (val) => {
  keyword.value = val || ''
  doSearch()
})

async function doSearch() {
  if (!keyword.value) return
  loading.value = true
  try {
    const res = await searchTools({ keyword: keyword.value, page: 1, size: 50 })
    tools.value = res.data.list || []
  } catch {} finally {
    loading.value = false
  }
}
</script>

<style scoped>
.search-page {
  max-width: 1200px;
  margin: 0 auto;
}
.search-page h2 {
  color: #e0e6ed;
  margin-bottom: 24px;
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
.tool-info h3 {
  margin: 0 0 4px;
  color: #e0e6ed;
}
.tool-info p {
  color: #64748b;
  font-size: 13px;
  margin: 0;
}
</style>
