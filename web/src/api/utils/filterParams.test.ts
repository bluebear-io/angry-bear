import { describe, expect, it } from 'vitest'
import { withFilter } from '@api/utils/filterParams'

describe('withFilter', () => {
  it('leaves the path alone when nothing is selected', () => {
    expect(withFilter('/skills', { projects: [], agents: [] })).toBe('/skills')
  })

  it('repeats project and agent and adds the range', () => {
    expect(
      withFilter('/events', { projects: ['acme', 'tools'], agents: ['claude'], range: '7d' })
    ).toBe('/events?project=acme&project=tools&agent=claude&range=7d')
  })

  it('encodes keys that hold slashes and spaces', () => {
    expect(withFilter('/settings', { projects: ['github.com/acme/a b'] })).toBe(
      '/settings?project=github.com%2Facme%2Fa+b'
    )
  })
})
