export const upstreamFinanceLocaleMessages = {
  en: {
    admin: {
      accounts: {
        columns: { upstreamBalance: 'Upstream balance' },
        upstreamFinance: {
          refresh: 'Refresh upstream balance', loading: 'Loading…', notLoaded: 'Not loaded',
          updatedAt: 'Last read: {time}', refreshFailed: 'Refresh failed. Showing the last balance.',
          stale: 'Outdated', lastGood: 'Previous value', staleHint: 'Over 5 minutes old. Refresh to check the latest value.',
          subscription: 'Plan remaining {amount}', unlimitedPlan: 'Plan unlimited', planOnly: 'Subscription',
          denied: 'Access denied. Check the key and its permissions.', limited: 'Rate limited. Try later.',
          unsupported: 'Balance endpoint unavailable', invalid: 'Invalid upstream response',
          priceAt: 'Public price read {time}', publicRate: 'Public {value}x', publicExpired: 'Old price {value}x',
          historical: 'Historical', publicWarning: 'Public rate for the last billed group only. Key discounts may differ.',
          unavailable: 'Unavailable', failed: 'Read failed', source: 'Source', multiplier: 'Multiplier',
          wallet: 'Upstream wallet balance', walletUnavailable: 'Wallet balance unavailable',
          walletPermission: 'If supported, enable Allow querying user quota in the upstream key settings.',
          keyQuota: 'Key quota {amount}', keyUnlimited: 'Key unlimited', quotaUnits: 'quota units',
          multiplierUnavailable: 'Not exposed by upstream',
          refreshRate: 'Refresh NewAPI billing observation', rateUnknown: 'Cannot confirm',
          rateObserved: 'Last billed', rateHistoricalWarning: 'Historical group multiplier only; the current rate cannot be confirmed. Account cost settings are not changed.',
          rateSource: 'Source', rateGroup: 'Billed group', rateModel: 'Model', rateObservedAt: 'Consumption time',
          ratePublicComparison: 'Public group price reference: {value}x', ratePublicUnavailable: 'No matching public group price was exposed.',
          rateNoConsumption: 'No consumption records for this Key; the rate cannot be confirmed.',
          rateNotExposed: 'The upstream did not expose a group multiplier for this Key.',
          rateAccessDenied: 'The upstream did not authorize token log access.',
          rateLimited: 'The upstream rate limited this query; retry later.',
          rateEndpointUnavailable: 'The upstream token log endpoint is unavailable.',
          rateInvalidResponse: 'The upstream response cannot confirm a billing multiplier.',
          rateRequestFailed: 'Unable to read the upstream rate; retry later.'
        }
      }
    }
  },
  zh: {
    admin: {
      accounts: {
        columns: { upstreamBalance: '上游余额' },
        upstreamFinance: {
          refresh: '刷新上游余额', loading: '读取中…', notLoaded: '未读取',
          updatedAt: '上次读取时间：{time}', refreshFailed: '刷新失败，当前显示上次读取的余额。',
          stale: '已过期', lastGood: '上次有效值', staleHint: '读取已超过 5 分钟，请手动刷新确认最新数值。',
          subscription: '订阅剩余 {amount}', unlimitedPlan: '订阅不限额', planOnly: '订阅套餐',
          denied: '上游拒绝访问，请检查 Key 和权限。', limited: '上游限流，请稍后刷新。',
          unsupported: '上游未开放余额接口', invalid: '上游响应无效',
          priceAt: '公开价读取于 {time}', publicRate: '公开 {value}x', publicExpired: '旧报价 {value}x',
          historical: '历史实扣', publicWarning: '仅对照上次消费分组的公开倍率，当前 Key 可能有专属折扣或已切换分组。',
          unavailable: '无法读取', failed: '读取失败', source: '余额来源', multiplier: '上游倍率',
          wallet: '上游钱包余额', walletUnavailable: '未能读取上游钱包余额',
          walletPermission: '若上游版本支持，请在上游 Key 设置中开启「允许查询用户额度」。',
          keyQuota: 'Key 额度 {amount}', keyUnlimited: 'Key 不限额', quotaUnits: '额度单位',
          multiplierUnavailable: '上游未提供 Key 级倍率',
          refreshRate: '刷新 NewAPI 实扣倍率记录', rateUnknown: '无法确认',
          rateObserved: '最近实扣', rateHistoricalWarning: '仅为历史消费的分组倍率，不能确认当前倍率，不会修改账号成本设置。',
          rateSource: '数据来源', rateGroup: '实扣分组', rateModel: '模型', rateObservedAt: '消费时间',
          ratePublicComparison: '公开分组倍率参考：{value}x', ratePublicUnavailable: '未取得同名分组的公开倍率。',
          rateNoConsumption: '这个 Key 尚无消费记录，无法确认倍率。',
          rateNotExposed: '上游未提供这个 Key 的分组倍率。',
          rateAccessDenied: '上游未授权读取这个 Key 的消费记录。',
          rateLimited: '上游限制查询频率，请稍后刷新。',
          rateEndpointUnavailable: '上游未开放 Key 消费记录接口。',
          rateInvalidResponse: '上游返回的数据无法确认消费倍率。',
          rateRequestFailed: '读取上游倍率失败，请稍后刷新。'
        }
      }
    }
  }
} as const
