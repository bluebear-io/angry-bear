import { afterEach, describe, expect, it } from 'vitest'
import { consumeLaunchToken } from './launchToken'

describe('consumeLaunchToken', () => {
  afterEach(() => {
    window.history.replaceState(null, '', '/')
    window.sessionStorage.clear()
  })

  it('returns the token and strips only it from the URL', () => {
    window.history.replaceState(null, '', '/rules?token=abc123&tab=x#top')

    expect(consumeLaunchToken()).toBe('abc123')
    expect(window.location.pathname + window.location.search + window.location.hash).toBe(
      '/rules?tab=x#top'
    )
  })

  it('keeps the token across a reload that no longer has it in the URL', () => {
    window.history.replaceState(null, '', '/?token=abc123')
    consumeLaunchToken()
    window.history.replaceState(null, '', '/')

    expect(consumeLaunchToken()).toBe('abc123')
  })

  it('prefers a token in the URL over a stored one', () => {
    window.sessionStorage.setItem('angry-bear-token', 'old')
    window.history.replaceState(null, '', '/?token=new')

    expect(consumeLaunchToken()).toBe('new')
    window.history.replaceState(null, '', '/')
    expect(consumeLaunchToken()).toBe('new')
  })

  it('returns null when neither the URL nor storage has a token', () => {
    window.history.replaceState(null, '', '/rules?tab=x')

    expect(consumeLaunchToken()).toBeNull()
    expect(window.location.search).toBe('?tab=x')
  })
})
