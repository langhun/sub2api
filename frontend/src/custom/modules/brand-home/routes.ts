import type { RouteRecordRaw } from 'vue-router'

export const brandHomeRoutes: readonly RouteRecordRaw[] = [
  {
    path: '/Dino',
    name: 'DaiGua',
    component: () => import('@/custom/modules/brand-home/DaiGuaView.vue'),
    meta: {
      requiresAuth: false,
      title: 'DaiGua',
      ownsThemeBackground: true,
    },
  },
  {
    path: '/Pixel',
    name: 'PixelHome',
    component: () => import('@/custom/modules/brand-home/PixelHomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'DaiGua',
      ownsThemeBackground: true,
    },
  },
  {
    path: '/',
    name: 'RootHome',
    component: () => import('@/custom/modules/brand-home/RootHomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Home',
    },
  },
]
