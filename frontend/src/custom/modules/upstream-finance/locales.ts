export const upstreamFinanceLocaleMessages = {
  en: {
    admin: {
      accounts: {
        columns: { upstreamBalance: 'Upstream balance' },
        upstreamFinance: {
          refresh: 'Refresh upstream balance', loading: 'Loading…', notLoaded: 'Not loaded',
          unavailable: 'Unavailable', failed: 'Read failed', source: 'Source', multiplier: 'Multiplier',
          multiplierUnavailable: 'Not exposed by upstream'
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
          unavailable: '无法读取', failed: '读取失败', source: '余额来源', multiplier: '上游倍率',
          multiplierUnavailable: '上游未提供 Key 级倍率'
        }
      }
    }
  }
} as const
