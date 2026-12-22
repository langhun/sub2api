import overview from './overview'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import audit from './audit'
import promptAudit from './promptAudit'
import { mergeCustomAdminLocale } from '@/custom/locales'
import plugins from './plugins'
import giftStatistics from './giftStatistics'

const base = {
  ...overview,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...audit,
  ...promptAudit,
  ...plugins,
  giftStatistics,
}

export default mergeCustomAdminLocale(base, 'zh')
