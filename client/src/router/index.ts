import { createRouter, createWebHashHistory } from 'vue-router'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('../views/Login.vue'),
      meta: { requiresAuth: false },
    },
    {
      path: '/register',
      name: 'Register',
      component: () => import('../views/Register.vue'),
      meta: { requiresAuth: false },
    },
    {
      path: '/',
      name: 'Home',
      component: () => import('../views/Home.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/stats',
      name: 'Stats',
      component: () => import('../views/Stats.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/settings',
      name: 'Settings',
      component: () => import('../views/Settings.vue'),
      meta: { requiresAuth: true },
    },
  ],
})

router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  const expiresAt = localStorage.getItem('expires_at')

  const isTokenValid = token && (!expiresAt || Date.now() / 1000 < Number(expiresAt))

  if (to.meta.requiresAuth && !isTokenValid) {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    localStorage.removeItem('expires_at')
    return '/login'
  }

  if ((to.path === '/login' || to.path === '/register') && isTokenValid) {
    return '/'
  }
})

export default router
