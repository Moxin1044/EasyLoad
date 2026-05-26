import request from '@/utils/request'

export function getDashboardStats() {
  return request.get('/admin/dashboard/stats')
}

export function getTrafficStats(params) {
  return request.get('/admin/dashboard/traffic', { params })
}

export function getDownloadTop() {
  return request.get('/admin/dashboard/download-top')
}

export function getRecentTools() {
  return request.get('/admin/dashboard/recent-tools')
}

export function getRecentLogs() {
  return request.get('/admin/dashboard/recent-logs')
}

export function getSystemInfo() {
  return request.get('/admin/dashboard/system')
}

export function getBlacklist() {
  return request.get('/admin/blacklist')
}

export function addBlacklist(data) {
  return request.post('/admin/blacklist', data)
}

export function removeBlacklist(ip) {
  return request.delete(`/admin/blacklist/${ip}`)
}

export function getHighFrequencyIPs() {
  return request.get('/admin/high-frequency-ips')
}
