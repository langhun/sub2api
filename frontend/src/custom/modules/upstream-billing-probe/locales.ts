export const upstreamBillingProbeAdminLocaleMessages = {
  en: {
    settings: {
      upstreamBillingProbe: {
        title: 'Upstream Rate Auto Detection',
        description: 'Periodically retrieve rates declared by upstream Sub2API sites. Account rates change only when the separate sync switch is enabled.',
        enabled: 'Enable global auto detection',
        enabledHint: 'When enabled, scheduled detection runs only for accounts that also enable automatic detection. Disabling stops all scheduled detection; manual detection remains available.',
        intervalMinutes: 'Detection interval (minutes)',
        intervalHint: 'Range: 5–1440 minutes. A successful result remains valid for two detection intervals.',
        saved: 'Upstream rate auto detection settings saved',
        saveFailed: 'Failed to save upstream rate auto detection settings'
      }
    },
    accounts: {
      columns: { upstreamBillingRate: 'Upstream Declared Rate' },
      bulkActions: { probeUpstreamBilling: 'Probe Upstream Rate' },
      upstreamBilling: {
        trustWarning: 'This rate is declared by the upstream site for the current API key. Sub2API cannot verify that it matches actual charges. The upstream site or an intermediary may return forged, stale, or modified data. Verify it against bills, balance changes, and actual usage.',
        autoProbe: 'Automatically probe upstream declared rate', autoProbeHint: 'Refresh the upstream declared rate on the global interval. This switch alone does not change the account rate.',
        syncRate: 'Sync upstream declared rate', syncRateHint: 'Update the account rate after each successful probe, using the base rate excluding peak hours. Failed probes or declarations outside the allowed range leave it unchanged. Enabling this also turns on "Automatically probe upstream declared rate".',
        syncRateManagedHint: 'The current rate is maintained automatically from the upstream declared base rate (excluding peak hours).',
        syncedRateTooltip: 'This account rate is synchronized from the upstream declared base rate (excluding peak hours)',
        manualProbe: 'Probe upstream rate now', stale: 'Stale', unsupported: 'Unsupported', failed: 'Failed', notProbed: 'Not probed',
        groupRate: 'Group default: {value}x', userRate: 'User rate: {value}x', peakRate: 'Peak: {start}-{end}, {value}x ({timezone})', noPeakRate: 'Peak rate: disabled',
        effectiveRate: 'Current rate: {value}x', updatedAt: 'Updated: {value}', nextProbeAt: 'Next probe: {value}', lastDetectedRate: 'Last detected rate: {value}x',
        lastDetectedAt: 'Last detected: {value}', elapsedSince: 'Elapsed: {value}', justNow: 'less than 1 minute', minutesAgo: '{count} minutes', hoursAgo: '{count} hours', daysAgo: '{count} days',
        accountProbeState: 'Automatic detection for this account:', globalProbeState: 'Global probe switch:', enabled: 'On', disabled: 'Off', probeFailed: 'Failed to probe upstream rate',
        noEligibleAccounts: 'Select API key accounts', batchLimit: 'A batch can probe at most 20 accounts', batchCompleted: 'Probed {count} account(s)', batchPartial: 'Probe partially completed: {success} succeeded, {failed} failed'
      },
      bulkEdit: {
        rateSyncWarning: 'Accounts with upstream rate sync enabled cannot be changed in bulk. Disable sync in the account editor first.',
        rateSyncConflict: 'Cannot change account rates: {count} target account(s) have upstream rate sync enabled.'
      }
    }
  },
  zh: {
    settings: {
      upstreamBillingProbe: {
        title: '上游倍率自动探测',
        description: '定期获取 API Key 账号所连接上游 Sub2API 站点声明的计费倍率；只有另行开启“同步上游声明倍率”的账号才会更新账号倍率。',
        enabled: '启用全局自动探测',
        enabledHint: '开启后，仅对账号自身已启用自动检测的账号执行定时探测；关闭后停止所有定时探测，手动探测不受影响。',
        intervalMinutes: '探测周期（分钟）', intervalHint: '范围 5–1440 分钟。成功探测结果的有效期为两个探测周期。',
        saved: '上游倍率自动探测设置已保存', saveFailed: '保存上游倍率自动探测设置失败'
      }
    },
    accounts: {
      columns: { upstreamBillingRate: '上游声明倍率' },
      bulkActions: { probeUpstreamBilling: '探测上游倍率' },
      upstreamBilling: {
        trustWarning: '此倍率由上游站点针对当前 API Key 自行声明。Sub2API 无法验证该值是否与实际扣费一致；上游站点或中间代理可能返回伪造、过期或被篡改的数据。请结合账单、余额变化和实际用量自行核验。',
        autoProbe: '自动探测上游声明倍率', autoProbeHint: '启用后按全局周期刷新上游声明倍率；此开关本身不会修改账号倍率。',
        syncRate: '同步上游声明倍率', syncRateHint: '成功探测后自动更新账号倍率，同步的是不含高峰的基准倍率；探测失败或声明超出允许范围时保持不变。开启本项会同时打开“自动探测上游声明倍率”。',
        syncRateManagedHint: '当前倍率由上游声明的基准倍率（不含高峰）自动维护。', syncedRateTooltip: '该账号倍率由上游声明的基准倍率（不含高峰）自动同步',
        manualProbe: '立即探测上游倍率', stale: '已过期', unsupported: '不支持', failed: '失败', notProbed: '未探测', groupRate: '分组默认：{value}x', userRate: '用户专属倍率：{value}x',
        peakRate: '高峰：{start}-{end}，{value}x（{timezone}）', noPeakRate: '高峰倍率：未启用', effectiveRate: '当前倍率：{value}x', updatedAt: '更新时间：{value}',
        nextProbeAt: '下一次探测：{value}', lastDetectedRate: '上次探测倍率：{value}x', lastDetectedAt: '上次探测时间：{value}', elapsedSince: '已过去：{value}', justNow: '不足 1 分钟',
        minutesAgo: '{count} 分钟', hoursAgo: '{count} 小时', daysAgo: '{count} 天', accountProbeState: '当前账号自动检测：', globalProbeState: '全局探测开关：', enabled: '打开', disabled: '关闭',
        probeFailed: '探测上游倍率失败', noEligibleAccounts: '请选择 API Key 账号', batchLimit: '每次最多探测 20 个账号', batchCompleted: '已探测 {count} 个账号', batchPartial: '部分探测完成：成功 {success} 个，失败 {failed} 个'
      },
      bulkEdit: {
        rateSyncWarning: '已开启上游倍率同步的账号不能批量修改倍率，请先在账号编辑页关闭同步。',
        rateSyncConflict: '无法修改账号倍率：{count} 个目标账号已开启上游倍率同步。'
      }
    }
  }
} as const
