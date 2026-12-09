import { describe, expect, it } from 'vitest'
import { agentBadges } from './utils'

const NOW = Date.parse('2026-12-09T12:00:00Z')

const agent = (name: string, installed: boolean, live: boolean, lastHookAt: string) => ({
  agent: name,
  installed,
  live,
  lastHookAt,
})

describe('agentBadges', () => {
  it('labels live, idle and missing agents', () => {
    expect(
      agentBadges(
        [
          agent('claude', true, true, '2026-12-09T11:58:00Z'),
          agent('cursor', true, false, '2026-12-09T03:00:00Z'),
          agent('codex', false, false, '0001-01-01T00:00:00Z'),
        ],
        NOW
      )
    ).toEqual([
      { agent: 'claude', label: 'Claude live', status: 'live' },
      { agent: 'cursor', label: 'Cursor idle 9h', status: 'idle' },
      { agent: 'codex', label: 'Codex not installed', status: 'missing' },
    ])
  })

  it('counts idle time in minutes, hours or days', () => {
    const idle = (at: string) => agentBadges([agent('cursor', true, false, at)], NOW)[0].label

    expect(idle('2026-12-09T11:40:00Z')).toBe('Cursor idle 20m')
    expect(idle('2026-12-08T13:00:00Z')).toBe('Cursor idle 23h')
    expect(idle('2026-12-06T12:00:00Z')).toBe('Cursor idle 3d')
  })

  it('says idle with no time for an installed agent that never sent a hook', () => {
    expect(agentBadges([agent('cursor', true, false, '0001-01-01T00:00:00Z')], NOW)[0].label).toBe(
      'Cursor idle'
    )
  })
})
