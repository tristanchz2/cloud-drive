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
      path: '/drive',
      name: 'drive',
      component: () => import('../drive/index.vue')
    }
  ]
})

export default router