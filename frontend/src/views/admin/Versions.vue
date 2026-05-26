<template>
  <div class="versions-page">
    <div class="page-header">
      <h2>版本管理 - {{ toolName }}</h2>
      <div>
        <el-button @click="$router.back()">返回</el-button>
        <el-button type="primary" @click="showUploadDialog">上传新版本</el-button>
      </div>
    </div>

    <el-table :data="versions" v-loading="loading" style="width: 100%">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="version" label="版本号" width="120" />
      <el-table-column label="文件大小" width="120">
        <template #default="{ row }">{{ formatSize(row.file_size) }}</template>
      </el-table-column>
      <el-table-column prop="md5" label="MD5" width="240" show-overflow-tooltip />
      <el-table-column prop="download_count" label="下载量" width="80" />
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
            {{ row.status === 1 ? '上架' : '下架' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="上传时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" :type="row.status === 1 ? 'warning' : 'success'"
            @click="toggleVersionStatus(row)">{{ row.status === 1 ? '下架' : '上架' }}</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 上传弹窗 -->
    <el-dialog v-model="uploadVisible" title="上传新版本" width="500px" :close-on-click-modal="false">
      <el-form :model="uploadForm" label-width="80px">
        <el-form-item label="版本号" required>
          <el-input v-model="uploadForm.version" placeholder="例如: 1.0.0" />
        </el-form-item>
        <el-form-item label="选择文件" required>
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :limit="1"
            :on-change="onFileChange"
            drag
          >
            <el-icon style="font-size: 40px; color: #64748b"><UploadFilled /></el-icon>
            <div>拖拽文件到此处，或点击上传</div>
          </el-upload>
        </el-form-item>
      </el-form>
      <el-progress v-if="uploading" :percentage="uploadPercent" :format="() => `${uploadPercent}%`" />
      <template #footer>
        <el-button @click="uploadVisible = false" :disabled="uploading">取消</el-button>
        <el-button type="primary" @click="handleUpload" :loading="uploading">开始上传</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getVersions, deleteVersion, updateVersionStatus, checkFile, getUploadedChunks, uploadChunk, mergeChunks } from '@/api/tool'
import { getToolDetail } from '@/api/tool'
import { ElMessage, ElMessageBox } from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import SparkMD5 from 'spark-md5'

const route = useRoute()
const toolId = Number(route.params.id)
const toolName = ref('')
const versions = ref([])
const loading = ref(false)
const uploadVisible = ref(false)
const uploading = ref(false)
const uploadPercent = ref(0)
const uploadRef = ref(null)
const selectedFile = ref(null)
const uploadForm = ref({ version: '' })

onMounted(async () => {
  await loadToolInfo()
  await loadVersions()
})

async function loadToolInfo() {
  try {
    const res = await getToolDetail(toolId)
    toolName.value = res.data.name
  } catch {}
}

async function loadVersions() {
  loading.value = true
  try {
    const res = await getVersions(toolId)
    versions.value = res.data || []
  } catch {} finally {
    loading.value = false
  }
}

function showUploadDialog() {
  uploadForm.value = { version: '' }
  selectedFile.value = null
  uploadPercent.value = 0
  uploadVisible.value = true
}

function onFileChange(file) {
  selectedFile.value = file.raw
}

// 计算文件MD5
function computeFileMD5(file) {
  return new Promise((resolve) => {
    const chunkSize = 2 * 1024 * 1024 // 2MB分片
    const chunks = Math.ceil(file.size / chunkSize)
    const spark = new SparkMD5.ArrayBuffer()
    const reader = new FileReader()
    let currentChunk = 0

    reader.onload = (e) => {
      spark.append(e.target.result)
      currentChunk++
      if (currentChunk < chunks) {
        loadNext()
      } else {
        resolve(spark.end())
      }
    }

    function loadNext() {
      const start = currentChunk * chunkSize
      const end = Math.min(start + chunkSize, file.size)
      reader.readAsArrayBuffer(file.slice(start, end))
    }

    loadNext()
  })
}

async function handleUpload() {
  if (!uploadForm.value.version || !selectedFile.value) {
    ElMessage.warning('请填写版本号并选择文件')
    return
  }

  uploading.value = true
  uploadPercent.value = 0

  try {
    const file = selectedFile.value
    const fileMD5 = await computeFileMD5(file)

    // 秒传检查
    const checkRes = await checkFile(fileMD5)
    if (checkRes.data.exists) {
      ElMessage.success('文件已存在，秒传成功')
      uploadVisible.value = false
      await loadVersions()
      return
    }

    // 分片上传
    const chunkSize = 2 * 1024 * 1024
    const totalChunks = Math.ceil(file.size / chunkSize)

    // 获取已上传分片
    const chunksRes = await getUploadedChunks(fileMD5)
    const uploadedIndices = new Set(chunksRes.data.uploaded_indices || [])

    for (let i = 0; i < totalChunks; i++) {
      if (uploadedIndices.has(i)) {
        uploadPercent.value = Math.round(((i + 1) / totalChunks) * 90)
        continue
      }

      const start = i * chunkSize
      const end = Math.min(start + chunkSize, file.size)
      const chunkBlob = file.slice(start, end)

      const formData = new FormData()
      formData.append('file', chunkBlob)
      formData.append('file_md5', fileMD5)
      formData.append('chunk_index', i)
      formData.append('total_chunks', totalChunks)
      formData.append('chunk_md5', '')
      formData.append('file_name', file.name)
      formData.append('file_size', file.size)

      await uploadChunk(formData)
      uploadPercent.value = Math.round(((i + 1) / totalChunks) * 90)
    }

    // 合并分片
    uploadPercent.value = 95
    await mergeChunks({
      tool_id: toolId,
      version: uploadForm.value.version,
      file_md5: fileMD5,
      file_name: file.name,
      file_size: file.size
    })

    uploadPercent.value = 100
    ElMessage.success('上传成功')
    uploadVisible.value = false
    await loadVersions()
  } catch (err) {
    ElMessage.error('上传失败')
  } finally {
    uploading.value = false
  }
}

async function toggleVersionStatus(v) {
  const newStatus = v.status === 1 ? 0 : 1
  try {
    await updateVersionStatus(v.id, { status: newStatus })
    ElMessage.success('操作成功')
    await loadVersions()
  } catch {}
}

async function handleDelete(v) {
  try {
    await ElMessageBox.confirm(`确定删除版本 v${v.version}？`, '提示', { type: 'warning' })
    await deleteVersion(v.id)
    ElMessage.success('删除成功')
    await loadVersions()
  } catch {}
}

function formatSize(bytes) {
  if (!bytes) return '-'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0, size = bytes
  while (size >= 1024 && i < units.length - 1) { size /= 1024; i++ }
  return size.toFixed(1) + units[i]
}

function formatTime(t) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}
</script>

<style scoped>
.versions-page {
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
