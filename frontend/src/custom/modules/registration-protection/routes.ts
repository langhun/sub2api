import type { RouteRecordRaw } from 'vue-router'
import RegistrationRiskAdminView from './RegistrationRiskAdminView.vue'

/** Static Overlay route: keep the admin risk page in the main app bundle. */
export const registrationProtectionRoutes: readonly RouteRecordRaw[] = [
  {
    path: '/admin/registration-risk',
    name: 'AdminRegistrationRisk',
    component: RegistrationRiskAdminView,
    meta: {
      requiresAuth: true,
      requiresAdmin: true,
      title: 'Registration Risk',
      titleKey: 'admin.registrationRisk.title',
      descriptionKey: 'admin.registrationRisk.description',
    },
  },
]
