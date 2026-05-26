import request from '@/utils/request'

// 获取验证码
export function getCaptcha() {
  return request.get('/admin/captcha')
}

// 登录
export function login(data) {
  return request.post('/admin/login', data)
}

// 获取管理员信息
export function getAdminInfo() {
  return request.get('/admin/info')
}

// 管理员列表
export function getAdminList(params) {
  return request.get('/admin/admins', { params })
}

// 创建管理员
export function createAdmin(data) {
  return request.post('/admin/admins', data)
}

// 删除管理员
export function deleteAdmin(id) {
  return request.delete(`/admin/admins/${id}`)
}

// 修改密码
export function updatePassword(id, data) {
  return request.put(`/admin/admins/${id}/password`, data)
}
