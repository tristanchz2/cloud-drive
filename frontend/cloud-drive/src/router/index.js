import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory('/'),
  routes: [
    {
        path: '/',
        redirect: '/home'
    },
    {
        path: '/drive',
        name: 'drive_home',
        component: () => import('../drive/Home.vue')
    },
    {
        path: '/drive/login',
        name: 'login',
        component: () => import('../drive/Login.vue')
    },
    {
      path: '/home',
      name: 'home',
      component: () => import('../gallery/Home.vue')
    },
    {
      path: '/gallery',
      name: 'gallery',
      component: () => import('../gallery/Gallery.vue')
    },
    {
      path: '/drive/personal',
      name: 'personal_drive',
      component: () => import('../drive/index.vue')
    }
  ]
})

export default router