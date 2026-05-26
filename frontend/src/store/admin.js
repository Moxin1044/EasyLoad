import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as loginApi, getAdminInfo } from '@/api/admin'

export const useAdminStore = defineStore('admin', () => {
  const token = ref(localStorage.getItem('token') || '')
  const adminInfo = ref(null)

  async function login(username, password, captchaKey, captchaCode) {
    const res = await loginApi({ username, password, captcha_key: captchaKey, captcha_code: captchaCode })
    token.value = res.data.token
    localStorage.setItem('token', res.data.token)
    adminInfo.value = {
      id: res.data.admin_id,
      username: res.data.username,
      nickname: res.data.nickname
    }
    return res
  }

  async function fetchInfo() {
    const res = await getAdminInfo()
    adminInfo.value = res.data
    return res
  }

  function logout() {
    token.value = ''
    adminInfo.value = null
    localStorage.removeItem('token')
  }

  return { token, adminInfo, login, fetchInfo, logout }
})
