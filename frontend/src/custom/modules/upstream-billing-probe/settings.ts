import type { CustomSettingsPanel } from '@/custom/registry'
import SettingsPanel from './SettingsPanel.vue'

export const upstreamBillingProbeSettingsPanels: readonly CustomSettingsPanel[] = [
  {
    id: 'upstream-billing-probe',
    placement: 'features',
    order: 90,
    component: SettingsPanel,
    settingKeys: [],
    createForm: () => ({}),
    fromSettings: () => ({}),
    toPayload: () => ({}),
    validate: () => ''
  }
]
