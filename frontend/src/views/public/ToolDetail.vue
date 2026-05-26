<template>
  <div class="tool-detail" v-loading="loading">
    <div v-if="tool" class="detail-content">
      <div class="detail-header">
        <div class="tool-icon">
          <img v-if="tool.icon" :src="tool.icon" alt="" />
          <span v-else class="default-icon">📦</span>
        </div>
        <div class="tool-main">
          <h1>{{ tool.name }}</h1>
          <div class="tool-tags">
            <el-tag v-for="tag in parseTags(tool.tags)" :key="tag" size="small" type="info">{{ tag }}</el-tag>
          </div>
          <p class="tool-desc">{{ tool.description || '暂无简介' }}</p>
        </div>
      </div>

      <!-- 最新版本下载 -->
      <div class="download-section" v-if="latestVersion">
        <h3>最新版本</h3>
        <div class="version-card current">
          <div class="version-info">
            <span class="version-name">v{{ latestVersion.version }}</span>
            <span class="version-size">{{ formatSize(latestVersion.file_size) }}</span>
            <span class="version-date">{{ formatDate(latestVersion.created_at) }}</span>
          </div>
          <div class="version-hash">
            <span>MD5: {{ latestVersion.md5 }}</span>
          </div>
          <el-button type="primary" @click="handleDownload(latestVersion.id)">
            高速下载
          </el-button>
        </div>
      </div>

      <!-- 历史版本 -->
      <div class="history-section" v-if="tool.versions && tool.versions.length > 1">
        <h3>历史版本</h3>
        <div class="version-list">
          <div v-for="v in tool.versions" :key="v.id" class="version-card">
            <div class="version-info">
              <span class="version-name">v{{ v.version }}</span>
              <span class="version-size">{{ formatSize(v.file_size) }}</span>
              <span class="version-date">{{ formatDate(v.created_at) }}</span>
              <span class="version-downloads">↓ {{ v.download_count }}</span>
            </div>
            <el-button size="small" @click="handleDownload(v.id)">下载</el-button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getToolDetail, getDownloadToken } from '@/api/tool'

const route = useRoute()
const tool = ref(null)
const loading = ref(false)

const latestVersion = computed(() => {
  if (tool.value?.versions?.length) {
    return tool.value.versions[0]
  }
  return null
})

onMounted(async () => {
  await loadTool()
})

async function loadTool() {
  loading.value = true
  try {
    const res = await getToolDetail(route.params.id)
    tool.value = res.data
  } catch {} finally {
    loading.value = false
  }
}

async function handleDownload(versionId) {
  try {
    const res = await getDownloadToken(versionId)
    const token = res.data.token
    window.open(`/api/public/download/file?token=${token}`, '_blank')
  } catch {}
}

function parseTags(tags) {
  if (!tags) return []
  try {
    return JSON.parse(tags)
  } catch {
    return tags.split(',').filter(Boolean)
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

function formatDate(dateStr) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleDateString('zh-CN')
}
</script>

<style scoped>
.tool-detail {
  max-width: 900px;
  margin: 0 auto;
}
.detail-header {
  display: flex;
  gap: 24px;
  background: #111827;
  border: 1px solid #1e293b;
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}
.tool-icon {
  width: 80px;
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.tool-icon img {
  width: 80px;
  height: 80px;
  border-radius: 12px;
}
.default-icon {
  font-size: 48px;
}
.tool-main h1 {
  margin: 0 0 8px;
  color: #e0e6ed;
}
.tool-tags {
  display: flex;
  gap: 6px;
  margin-bottom: 12px;
}
.tool-desc {
  color: #94a3b8;
  font-size: 14px;
}
.download-section, .history-section {
  background: #111827;
  border: 1px solid #1e293b;
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}
.download-section h3, .history-section h3 {
  margin: 0 0 16px;
  color: #e0e6ed;
}
.version-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border: 1px solid #1e293b;
  border-radius: 8px;
  margin-bottom: 8px;
}
.version-card.current {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.05);
}
.version-info {
  display: flex;
  gap: 16px;
  align-items: center;
  color: #94a3b8;
  font-size: 14px;
}
.version-name {
  color: #e0e6ed;
  font-weight: 600;
}
.version-hash {
  color: #475569;
  font-size: 12px;
  margin: 8px 0;
}
</style>
