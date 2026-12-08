export const accountBatchTestAdminLocales = {
  zh: {
    accounts: {
      batchTest: {
        action: '批量测试',
        sampleAction: '抽测未分组',
        sampleSize: '抽测账号数量',
        title: '批量连接测试',
        scope: { selected: '测试已勾选的 {count} 个账号', sample: '测试当前筛选下的 {count} 个未分组账号' },
        progress: '已测试 {done} / {total}',
        passed: '通过 {count}',
        failed: '失败 {count}',
        skipped: '未完成 {count}',
        model: '测试模型',
        defaultModel: '平台默认模型',
        loadModels: '查找共同模型',
        noCommonModels: '这些账号没有共同模型，可以直接使用平台默认模型。',
        modelsFailed: '无法读取共同模型，仍可使用平台默认模型。',
        concurrency: '并发数',
        start: '开始测试',
        stop: '停止测试',
        retry: '重试未通过的 {count} 项',
        runAgain: '重新测试全部',
        filter: { all: '全部 {count}', failed: '失败 {count}', '401': '401 未授权 {count}', '429': '429 限流 {count}' },
        status: { pending: '等待中', running: '测试中', success: '通过', failed: '失败', skipped: '已停止' },
        noTargets: '当前筛选下没有可测试的未分组账号。',
        targetsFailed: '无法加载未分组账号，请重试。',
        noResults: '没有符合此筛选的结果。',
        resultPage: '第 {page} / {total} 页',
        previousPage: '上一页',
        nextPage: '下一页',
        missingBody: '服务器没有返回测试结果。',
        incompleteStream: '连接已结束，但没有收到最终测试结果。',
        requestFailed: '连接测试失败，请重试。',
        sessionExpired: '管理员登录已失效，批量测试已停止。请重新登录后再试。',
        timedOut: '连接测试超时。'
      }
    }
  },
  en: {
    accounts: {
      batchTest: {
        action: 'Batch test',
        sampleAction: 'Test ungrouped sample',
        sampleSize: 'Number of accounts to sample',
        title: 'Batch connection test',
        scope: { selected: 'Test {count} selected accounts', sample: 'Test {count} ungrouped accounts matching the current filters' },
        progress: 'Tested {done} / {total}',
        passed: '{count} passed',
        failed: '{count} failed',
        skipped: '{count} unfinished',
        model: 'Test model',
        defaultModel: 'Platform default model',
        loadModels: 'Find common models',
        noCommonModels: 'These accounts share no models. You can still test with the platform defaults.',
        modelsFailed: 'Could not load common models. You can still test with the platform defaults.',
        concurrency: 'Concurrency',
        start: 'Start testing',
        stop: 'Stop testing',
        retry: 'Retry {count} failed or unfinished',
        runAgain: 'Test all again',
        filter: { all: 'All {count}', failed: 'Failed {count}', '401': '401 unauthorized {count}', '429': '429 rate limited {count}' },
        status: { pending: 'Queued', running: 'Testing', success: 'Passed', failed: 'Failed', skipped: 'Stopped' },
        noTargets: 'No ungrouped accounts match the current filters.',
        targetsFailed: 'Could not load ungrouped accounts. Try again.',
        noResults: 'No results match this filter.',
        resultPage: 'Page {page} / {total}',
        previousPage: 'Previous',
        nextPage: 'Next',
        missingBody: 'The server returned no test results.',
        incompleteStream: 'The connection ended before a final test result arrived.',
        requestFailed: 'The connection test failed. Try again.',
        sessionExpired: 'Your admin session expired. Testing stopped. Sign in again and retry.',
        timedOut: 'The connection test timed out.'
      }
    }
  }
} as const
