import { afterEach, describe, expect, it } from 'vitest'
import { consumeLaunchToken } from './launchToken'

describe('consumeLaunchToken', () => {
  afterEach(() => window.history.replaceState(null, '', '/'))

  it('returns the token and strips only it from the URL', () => {
    window.history.replaceState(null, '', '/rules?token=abc123&tab=x#top')

    expect(consumeLaunchToken()).toBe('abc123')
    expect(window.location.pathname + window.location.search + window.location.hash).toBe(
      '/rules?tab=x#top'
    )
  })

  it('returns null when the URL carries no token', () => {
    window.history.replaceState(null, '', '/rules?tab=x')

    expect(consumeLaunchToken()).toBeNull()
    expect(window.location.search).toBe('?tab=x')
  })
})
