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
    },
  },
  {
    path: '/Editorial',
    name: 'EditorialHome',
    component: () => import('@/custom/modules/brand-home/EditorialHomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Home',
    },
  },
  {
    path: '/Portal',
    name: 'PortalHome',
    component: () => import('@/custom/modules/brand-home/PortalHomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Home',
    },
  },
  {
    path: '/Gateway',
    name: 'GatewayHome',
    component: () => import('@/custom/modules/brand-home/GatewayHomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Home',
    },
  },
  {
    path: '/Showcase',
    name: 'ShowcaseHome',
    component: () => import('@/custom/modules/brand-home/ShowcaseHomeView.vue'),
    meta: {
      requiresAuth: false,
      title: 'Home',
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
