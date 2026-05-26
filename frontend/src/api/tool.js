import request from '@/utils/request'

// ===== 前台API =====
export function getPublicTools(params) {
  return request.get('/public/tools', { params })
}

export function getToolDetail(id) {
  return request.get(`/public/tools/${id}`)
}

export function searchTools(params) {
  return request.get('/public/tools/search', { params })
}

export function getPublicCategoryTree() {
  return request.get('/public/categories/tree')
}

export function getDownloadToken(versionId) {
  return request.get(`/public/download/token/${versionId}`)
}

// ===== 后台API =====
export function getToolList(params) {
  return request.get('/admin/tools', { params })
}

export function createTool(data) {
  return request.post('/admin/tools', data)
}

export function updateTool(id, data) {
  return request.put(`/admin/tools/${id}`, data)
}

export function deleteTool(id) {
  return request.delete(`/admin/tools/${id}`)
}

export function updateToolStatus(id, data) {
  return request.put(`/admin/tools/${id}/status`, data)
}

// 版本管理
export function getVersions(toolId) {
  return request.get(`/admin/tools/${toolId}/versions`)
}

export function deleteVersion(id) {
  return request.delete(`/admin/versions/${id}`)
}

export function updateVersionStatus(id, data) {
  return request.put(`/admin/versions/${id}/status`, data)
}

// 分片上传
export function checkFile(md5) {
  return request.get('/admin/upload/check', { params: { md5 } })
}

export function getUploadedChunks(md5) {
  return request.get('/admin/upload/chunks', { params: { md5 } })
}

export function uploadChunk(formData) {
  return request.post('/admin/upload/chunk', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

export function mergeChunks(data) {
  return request.post('/admin/upload/merge', data)
}
