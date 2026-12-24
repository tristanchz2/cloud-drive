import { createRouter, createWebHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import { request } from '@/api'

const router = createRouter({
  history: createWebHistory('/'),
  routes: [
    {
      path: '/',
      redirect: '/home',
    },
    {
      path: '/drive',
      name: 'drive_home',
      component: () => import('../drive/Home.vue'),
    },
    {
      path: '/drive/login',
      name: 'login',
      component: () => import('../drive/Login.vue'),
    },
    {
      path: '/drive/index',
      name: 'personal_drive',
      meta: { requiresAuth: true },
      component: () => import('../drive/personal_drive.vue'),
    },
    {
      path: '/drive/index/folders/:folderId',
      name: 'personal_drive_folder',
      meta: { requiresAuth: true },
      component: () => import('../drive/personal_drive.vue'),
    },
    {
      path: '/drive/gallery',
      name: 'gallery_drive',
      meta: { requiresAuth: true },
      component: () => import('../drive/gallery_drive.vue'),
    },
    {
      path: '/drive/gallery/folders/:folderId',
      name: 'gallery_drive_folder',
      meta: { requiresAuth: true },
      component: () => import('../drive/gallery_drive.vue'),
    },
    {
      path: '/drive/music',
      name: 'music_drive',
      meta: { requiresAuth: true },
      component: () => import('../drive/music_drive.vue'),
    },
    {
      path: '/drive/review',
      name: 'gallery_review',
      meta: { requiresAuth: true },
      component: () => import('../drive/gallery_review.vue'),
    },
    {
      path: '/home',
      name: 'home',
      component: () => import('../gallery/Home.vue'),
    },
    {
      path: '/gallery',
      name: 'gallery',
      component: () => import('../gallery/Gallery.vue'),
    },
  ],
})

router.beforeEach(async (to) => {
  if (!to.meta.requiresAuth) return true

  const token = localStorage.getItem('token')
  if (!token) {
    ElMessage.warning('Please sign in first')
    return { name: 'login' }
  }

  try {
    await request('/api/me')
    return true
  } catch {
    localStorage.removeItem('token')
    ElMessage.warning('Session expired, please sign in again')
    return { name: 'login' }
  }
})

export default router
