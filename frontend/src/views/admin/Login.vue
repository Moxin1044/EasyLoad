<template>
  <div class="login-wrapper">
    <!-- 科技背景粒子 -->
    <canvas ref="canvasRef" class="tech-canvas"></canvas>

    <!-- 背景装饰 -->
    <div class="bg-orb bg-orb-1"></div>
    <div class="bg-orb bg-orb-2"></div>

    <!-- 主体卡片 -->
    <div class="login-card">
      <!-- 左侧品牌区 -->
      <div class="brand-panel">
        <div class="brand-glow brand-glow-1"></div>
        <div class="brand-glow brand-glow-2"></div>

        <div class="brand-inner">
          <div class="brand-logo">
            <span class="logo-icon">⚡</span>
          </div>

          <h1 class="brand-name">易载 EasyLoad</h1>
          <p class="brand-tagline">ENTERPRISE DISTRIBUTION</p>

          <div class="brand-features">
            <div class="feature-item">
              <div class="feature-dot"></div>
              <span>高速多线程下载</span>
            </div>
            <div class="feature-item">
              <div class="feature-dot"></div>
              <span>分片上传 · 断点续传</span>
            </div>
            <div class="feature-item">
              <div class="feature-dot"></div>
              <span>企业级安全防护</span>
            </div>
          </div>
        </div>

        <div class="brand-footer-text">
          <span>&copy; {{ new Date().getFullYear() }} EasyLoad · All Rights Reserved</span>
        </div>
      </div>

      <!-- 右侧表单区 -->
      <div class="form-panel">
        <div class="form-header">
          <h2>管理员登录</h2>
          <p>登录管理后台以继续操作</p>
        </div>

        <el-form :model="form" @submit.prevent="handleLogin" class="login-form">
          <el-form-item>
            <el-input
              v-model="form.username"
              placeholder="用户名"
              size="large"
              :prefix-icon="User"
            />
          </el-form-item>

          <el-form-item>
            <el-input
              v-model="form.password"
              type="password"
              placeholder="密码"
              size="large"
              :prefix-icon="Lock"
              show-password
            />
          </el-form-item>

          <el-form-item>
            <div class="captcha-row">
              <el-input
                v-model="form.captcha_code"
                placeholder="验证码"
                size="large"
                :prefix-icon="Key"
                class="captcha-input"
                @keyup.enter="handleLogin"
              />
              <div class="captcha-img-wrap" @click="fetchCaptcha" title="点击刷新验证码">
                <img v-if="captchaImage" :src="captchaImage" class="captcha-img" />
                <div v-else class="captcha-loading">
                  <el-icon class="is-loading"><Loading /></el-icon>
                </div>
              </div>
            </div>
          </el-form-item>

          <el-button
            type="primary"
            size="large"
            :loading="loading"
            @click="handleLogin"
            class="submit-btn"
          >
            <span>登 录</span>
            <svg class="btn-arrow" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M5 12h14M12 5l7 7-7 7" />
            </svg>
          </el-button>
        </el-form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '@/store/admin'
import { getCaptcha } from '@/api/admin'
import { ElMessage } from 'element-plus'
import { User, Lock, Key, Loading } from '@element-plus/icons-vue'

const router = useRouter()
const adminStore = useAdminStore()
const loading = ref(false)
const canvasRef = ref(null)
const captchaKey = ref('')
const captchaImage = ref('')

const form = ref({
  username: '',
  password: '',
  captcha_code: ''
})

async function fetchCaptcha() {
  try {
    const res = await getCaptcha()
    captchaKey.value = res.data.captcha_key
    captchaImage.value = res.data.captcha_image
  } catch {
    ElMessage.error('验证码加载失败')
  }
}

async function handleLogin() {
  if (!form.value.username || !form.value.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  if (!form.value.captcha_code) {
    ElMessage.warning('请输入验证码')
    return
  }
  loading.value = true
  try {
    await adminStore.login(form.value.username, form.value.password, captchaKey.value, form.value.captcha_code)
    ElMessage.success('登录成功')
    router.push('/admin')
  } catch {
    fetchCaptcha()
    form.value.captcha_code = ''
  } finally {
    loading.value = false
  }
}

// ===== 科技粒子背景动画 =====
let animId = 0

onMounted(() => {
  fetchCaptcha()
  initCanvas()
})

onUnmounted(() => {
  cancelAnimationFrame(animId)
})

function initCanvas() {
  const canvas = canvasRef.value
  if (!canvas) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const resize = () => {
    canvas.width = window.innerWidth
    canvas.height = window.innerHeight
  }
  resize()
  window.addEventListener('resize', resize)

  const particles = []
  const count = 80

  for (let i = 0; i < count; i++) {
    particles.push({
      x: Math.random() * canvas.width,
      y: Math.random() * canvas.height,
      vx: (Math.random() - 0.5) * 0.6,
      vy: (Math.random() - 0.5) * 0.6,
      r: Math.random() * 2 + 0.5,
      alpha: Math.random() * 0.5 + 0.15
    })
  }

  const draw = () => {
    const w = canvas.width
    const h = canvas.height
    ctx.clearRect(0, 0, w, h)

    for (const p of particles) {
      p.x += p.vx
      p.y += p.vy
      if (p.x < 0) p.x = w
      if (p.x > w) p.x = 0
      if (p.y < 0) p.y = h
      if (p.y > h) p.y = 0

      ctx.beginPath()
      ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2)
      ctx.fillStyle = `rgba(0, 212, 255, ${p.alpha})`
      ctx.fill()
    }

    for (let i = 0; i < particles.length; i++) {
      for (let j = i + 1; j < particles.length; j++) {
        const dx = particles[i].x - particles[j].x
        const dy = particles[i].y - particles[j].y
        const dist = Math.sqrt(dx * dx + dy * dy)
        if (dist < 140) {
          ctx.beginPath()
          ctx.moveTo(particles[i].x, particles[i].y)
          ctx.lineTo(particles[j].x, particles[j].y)
          ctx.strokeStyle = `rgba(0, 180, 255, ${0.08 * (1 - dist / 140)})`
          ctx.lineWidth = 0.5
          ctx.stroke()
        }
      }
    }

    animId = requestAnimationFrame(draw)
  }

  draw()
}
</script>

<style scoped>
.login-wrapper {
  height: 100vh;
  width: 100vw;
  display: flex;
  align-items: center;
  justify-content: center;
  background: radial-gradient(ellipse at 30% 50%, #0a1628 0%, #060e1a 50%, #020810 100%);
  overflow: hidden;
  position: relative;
}

.tech-canvas {
  position: absolute;
  inset: 0;
  z-index: 0;
  pointer-events: none;
}

/* 主卡片 */
.login-card {
  position: relative;
  z-index: 1;
  display: flex;
  width: 920px;
  height: 540px;
  border-radius: 20px;
  overflow: hidden;
  box-shadow:
    0 0 0 1px rgba(255, 255, 255, 0.06),
    0 40px 80px rgba(0, 0, 0, 0.5),
    0 0 120px rgba(0, 180, 255, 0.08);
  backdrop-filter: blur(4px);
}

/* 背景装饰圆形 */
.bg-orb {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
  z-index: 0;
  filter: blur(60px);
  opacity: 0.18;
}

.bg-orb-1 {
  width: 500px;
  height: 500px;
  top: -15%;
  left: -8%;
  background: radial-gradient(circle, #00d4ff 0%, #0066ff 40%, transparent 70%);
  animation: orbFloat1 12s ease-in-out infinite;
}

.bg-orb-2 {
  width: 400px;
  height: 400px;
  bottom: -12%;
  right: -5%;
  background: radial-gradient(circle, #7b61ff 0%, #a855f7 40%, transparent 70%);
  animation: orbFloat2 14s ease-in-out infinite;
}

@keyframes orbFloat1 {
  0%   { transform: translate(0, 0) scale(1) rotate(0deg); }
  25%  { transform: translate(60px, -40px) scale(1.25) rotate(90deg); }
  50%  { transform: translate(-30px, 30px) scale(0.9) rotate(180deg); }
  75%  { transform: translate(-50px, -20px) scale(1.15) rotate(270deg); }
  100% { transform: translate(0, 0) scale(1) rotate(360deg); }
}

@keyframes orbFloat2 {
  0%   { transform: translate(0, 0) scale(1) rotate(0deg); }
  25%  { transform: translate(-50px, 30px) scale(1.3) rotate(-90deg); }
  50%  { transform: translate(40px, -20px) scale(0.85) rotate(-180deg); }
  75%  { transform: translate(20px, -40px) scale(1.2) rotate(-270deg); }
  100% { transform: translate(0, 0) scale(1) rotate(-360deg); }
}

/* 左侧品牌面板 */
.brand-panel {
  flex: 1;
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 48px 40px;
  background: linear-gradient(160deg, rgba(10, 25, 55, 0.95) 0%, rgba(13, 38, 80, 0.95) 50%, rgba(8, 20, 45, 0.95) 100%);
  overflow: hidden;
}

.brand-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.25;
  pointer-events: none;
}

.brand-glow-1 {
  width: 300px;
  height: 300px;
  top: -80px;
  right: -60px;
  background: radial-gradient(circle, #00d4ff 0%, transparent 70%);
  animation: glowPulse 6s ease-in-out infinite;
}

.brand-glow-2 {
  width: 250px;
  height: 250px;
  bottom: -60px;
  left: -40px;
  background: radial-gradient(circle, #7b61ff 0%, transparent 70%);
  animation: glowPulse 6s ease-in-out infinite reverse;
}

@keyframes glowPulse {
  0%, 100% { opacity: 0.2; transform: scale(1); }
  50% { opacity: 0.35; transform: scale(1.15); }
}

.brand-inner {
  position: relative;
  z-index: 1;
  text-align: center;
}

.brand-logo {
  margin-bottom: 20px;
}

.brand-logo .logo-icon {
  font-size: 56px;
  display: inline-block;
  filter: drop-shadow(0 0 12px rgba(0, 212, 255, 0.6));
}

.brand-name {
  font-size: 26px;
  font-weight: 800;
  color: #fff;
  margin: 0 0 4px;
  letter-spacing: 2px;
  background: linear-gradient(135deg, #fff 0%, #a0d2ff 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.brand-tagline {
  font-size: 11px;
  color: rgba(255, 255, 255, 0.35);
  letter-spacing: 4px;
  margin: 0 0 36px;
  font-weight: 500;
}

.brand-features {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 0 10px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: rgba(255, 255, 255, 0.55);
}

.feature-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #00d4ff;
  flex-shrink: 0;
  box-shadow: 0 0 6px rgba(0, 212, 255, 0.5);
  animation: dotBlink 2s ease-in-out infinite;
}

.feature-item:nth-child(2) .feature-dot { animation-delay: 0.6s; }
.feature-item:nth-child(3) .feature-dot { animation-delay: 0.9s; }

@keyframes dotBlink {
  0%, 100% { opacity: 0.4; }
  50% { opacity: 1; }
}

.brand-footer-text {
  position: absolute;
  bottom: 20px;
  font-size: 11px;
  color: rgba(255, 255, 255, 0.18);
  text-align: center;
}

/* 右侧表单面板 */
.form-panel {
  width: 420px;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  justify-content: center;
  padding: 48px 48px;
  background: rgba(14, 23, 41, 0.92);
  backdrop-filter: blur(20px);
  border-left: 1px solid rgba(255, 255, 255, 0.06);
}

.form-header {
  text-align: center;
  margin-bottom: 32px;
}

.form-header h2 {
  font-size: 22px;
  font-weight: 700;
  color: #fff;
  margin: 0 0 4px;
}

.form-header p {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.35);
  margin: 0;
}

/* 表单样式覆盖 */
.login-form :deep(.el-form-item) {
  margin-bottom: 20px;
}

.login-form :deep(.el-input__wrapper) {
  background: rgba(255, 255, 255, 0.04) !important;
  border-color: rgba(255, 255, 255, 0.1) !important;
  border-radius: 8px !important;
  box-shadow: none !important;
  transition: all 0.3s ease;
}

.login-form :deep(.el-input__wrapper:hover) {
  border-color: rgba(0, 212, 255, 0.35) !important;
  background: rgba(255, 255, 255, 0.06) !important;
}

.login-form :deep(.el-input__wrapper.is-focus) {
  border-color: #00d4ff !important;
  box-shadow: 0 0 0 2px rgba(0, 212, 255, 0.12) !important;
  background: rgba(255, 255, 255, 0.06) !important;
}

.login-form :deep(.el-input__inner) {
  color: #fff !important;
  caret-color: #00d4ff;
}

.login-form :deep(.el-input__inner::placeholder) {
  color: rgba(255, 255, 255, 0.2) !important;
}

.login-form :deep(.el-input__prefix .el-icon) {
  color: rgba(255, 255, 255, 0.3);
}

.login-form :deep(.el-input__suffix .el-icon) {
  color: rgba(255, 255, 255, 0.2);
}

/* 验证码行 */
.captcha-row {
  display: flex;
  gap: 10px;
  width: 100%;
}

.captcha-input {
  flex: 1;
  min-width: 0;
}

.captcha-img-wrap {
  width: 120px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 8px;
  cursor: pointer;
  border: 1px solid rgba(255, 255, 255, 0.1);
  overflow: hidden;
  transition: all 0.3s ease;
  background: rgba(255, 255, 255, 0.03);
  display: flex;
  align-items: center;
  justify-content: center;
}

.captcha-img-wrap:hover {
  border-color: rgba(0, 212, 255, 0.4);
  box-shadow: 0 0 12px rgba(0, 212, 255, 0.1);
}

.captcha-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.captcha-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgba(255, 255, 255, 0.3);
  font-size: 18px;
}

/* 提交按钮 */
.submit-btn {
  width: 100%;
  height: 46px;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 1px;
  margin-top: 4px;
  position: relative;
  overflow: hidden;
  background: linear-gradient(135deg, #00a8ff, #0066ff) !important;
  border: none !important;
  transition: all 0.3s ease;
}

.submit-btn .btn-arrow {
  width: 18px;
  height: 18px;
  margin-left: 8px;
  transition: transform 0.3s ease;
}

.submit-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 6px 25px rgba(0, 150, 255, 0.4);
  background: linear-gradient(135deg, #00b8ff, #0070ff) !important;
}

.submit-btn:hover .btn-arrow {
  transform: translateX(3px);
}

.submit-btn:active {
  transform: translateY(0);
}

.submit-btn::after {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.15), transparent);
  transition: left 0.6s;
}

.submit-btn:hover::after {
  left: 100%;
}

/* 响应式 */
@media (max-width: 1000px) {
  .login-card {
    width: 94vw;
    height: auto;
    min-height: 520px;
    flex-direction: column;
  }

  .brand-panel {
    padding: 36px 28px;
  }

  .brand-features {
    display: none;
  }

  .brand-tagline {
    margin-bottom: 24px;
  }

  .brand-footer-text {
    display: none;
  }

  .form-panel {
    width: 100%;
    padding: 36px 32px;
    border-left: none;
    border-top: 1px solid rgba(255, 255, 255, 0.06);
  }
}

@media (max-width: 560px) {
  .login-card {
    border-radius: 12px;
  }

  .brand-panel {
    padding: 28px 20px;
  }

  .form-panel {
    padding: 28px 20px;
  }

  .brand-name {
    font-size: 22px;
  }
}
</style>
