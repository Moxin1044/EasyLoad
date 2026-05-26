import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  // ===== 前台路由 =====
  {
    path: '/',
    component: () => import('@/layouts/PublicLayout.vue'),
    children: [
      { path: '', name: 'Home', component: () => import('@/views/public/Home.vue') },
      { path: 'tool/:id', name: 'ToolDetail', component: () => import('@/views/public/ToolDetail.vue') },
      { path: 'search', name: 'Search', component: () => import('@/views/public/Search.vue') },
    ]
  },
  // ===== 后台路由 =====
  {
    path: '/admin/login',
    name: 'AdminLogin',
    component: () => import('@/views/admin/Login.vue')
  },
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', name: 'Dashboard', component: () => import('@/views/admin/Dashboard.vue') },
      { path: 'categories', name: 'Categories', component: () => import('@/views/admin/Categories.vue') },
      { path: 'tools', name: 'Tools', component: () => import('@/views/admin/Tools.vue') },
      { path: 'tools/:id/versions', name: 'Versions', component: () => import('@/views/admin/Versions.vue') },
      { path: 'admins', name: 'Admins', component: () => import('@/views/admin/Admins.vue') },
      { path: 'blacklist', name: 'Blacklist', component: () => import('@/views/admin/Blacklist.vue') },
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  if (to.meta.requiresAuth) {
    const token = localStorage.getItem('token')
    if (!token) {
      next('/admin/login')
    } else {
      next()
    }
  } else {
    next()
  }
})

export default router
