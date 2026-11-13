import { describe, expect, it } from 'vitest'
import { sortChannelRows } from '../sortModelRows'

function row(platform: string, model: string, group_id?: number) {
  return { platform, model, group_id, metrics: {} as never, health: {} as never, buckets: [] }
}

describe('sortChannelRows', () => {
  it('keeps models from the same platform adjacent in catalog order', () => {
    const rows = [
      row('anthropic', 'claude-3'),
      row('openai', 'gpt-4'),
      row('openai', 'gpt-3.5'),
      row('anthropic', 'claude-3.5'),
    ]

    expect(sortChannelRows(rows, ['openai', 'anthropic']).map(({ platform, model }) => `${platform}/${model}`))
      .toEqual([
        'openai/gpt-3.5',
        'openai/gpt-4',
        'anthropic/claude-3',
        'anthropic/claude-3.5',
      ])
  })

  it('sorts trend matrix rows by provider, then group and model', () => {
    const rows = [
      row('openai', 'GPT-Pro', 2),
      row('anthropic', 'Claude', 1),
      row('openai', 'GPT-Plus', 1),
    ]

    expect(sortChannelRows(rows, ['openai', 'anthropic']).map(({ platform, group_id, model }) => (
      `${platform}/${group_id}/${model}`
    ))).toEqual([
      'openai/1/GPT-Plus',
      'openai/2/GPT-Pro',
      'anthropic/1/Claude',
    ])
  })
})
