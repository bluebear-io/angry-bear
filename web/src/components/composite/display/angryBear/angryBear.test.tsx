import { act, fireEvent, render, renderHook, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AngerBarView, AngryBearView, useBearReaction } from '.'
import type { Anger } from '@api/apiTypes'

const CALM: Anger = { score: 0, level: 'calm', next: 1 }

const GRUMPY: Anger = {
  score: 2,
  level: 'grumpy',
  next: 5,
  lastViolationAt: '2026-12-09T10:00:00Z',
  lastPassAt: '2026-12-09T09:00:00Z',
}

const mediaQueryList = (query: string, matches: boolean): MediaQueryList => ({
  matches,
  media: query,
  onchange: null,
  addListener: () => {},
  removeListener: () => {},
  addEventListener: () => {},
  removeEventListener: () => {},
  dispatchEvent: () => false,
})

const renderReaction = (initial: Anger | undefined) =>
  renderHook(({ anger }: { anger: Anger | undefined }) => useBearReaction(anger), {
    initialProps: { anger: initial },
  })

afterEach(() => vi.restoreAllMocks())

describe('useBearReaction', () => {
  it('does not react to the anger it first sees, loaded or arriving after loading', () => {
    const loaded = renderReaction(GRUMPY)
    expect(loaded.result.current.reaction).toBeNull()

    const loading = renderReaction(undefined)
    loading.rerender({ anger: GRUMPY })
    expect(loading.result.current.reaction).toBeNull()
  })

  it('stomps when a new violation arrives, until the reaction ends', () => {
    const { result, rerender } = renderReaction(GRUMPY)

    rerender({ anger: { ...GRUMPY, score: 3, lastViolationAt: '2026-12-09T11:00:00Z' } })
    expect(result.current.reaction).toBe('stomp')

    act(() => result.current.onReactionEnd())
    expect(result.current.reaction).toBeNull()
  })

  it('stomps on the first violation after a calm start', () => {
    const { result, rerender } = renderReaction(CALM)

    rerender({ anger: { ...GRUMPY, score: 1 } })

    expect(result.current.reaction).toBe('stomp')
  })

  it('celebrates when the judge passes a push', () => {
    const { result, rerender } = renderReaction(GRUMPY)

    rerender({ anger: { ...GRUMPY, lastPassAt: '2026-12-09T12:00:00Z' } })

    expect(result.current.reaction).toBe('celebrate')
  })

  it('does not react when violations age out and only the score drops', () => {
    const { result, rerender } = renderReaction(GRUMPY)

    rerender({ anger: { ...GRUMPY, score: 1 } })

    expect(result.current.reaction).toBeNull()
  })

  it('plays no reaction when the user prefers reduced motion', () => {
    vi.spyOn(window, 'matchMedia').mockImplementation((query) => mediaQueryList(query, true))
    const { result, rerender } = renderReaction(GRUMPY)

    rerender({ anger: { ...GRUMPY, score: 3, lastViolationAt: '2026-12-09T11:00:00Z' } })

    expect(result.current.reaction).toBeNull()
  })
})

describe('AngryBearView', () => {
  it('ends the reaction on its own animation, not on a sparkle inside it', () => {
    const onReactionEnd = vi.fn()
    render(
      <AngryBearView level="calm" reaction="celebrate" size="lg" onReactionEnd={onReactionEnd} />
    )
    const bear = screen.getByRole('img', { name: 'The bear is celebrating' })

    const sparkle = bear.querySelector('[data-part="sparkle"]')
    expect(sparkle).not.toBeNull()
    fireEvent.animationEnd(sparkle as Element)
    expect(onReactionEnd).not.toHaveBeenCalled()

    const reaction = bear.closest('[data-reaction]')
    fireEvent.animationEnd(reaction as Element)
    expect(onReactionEnd).toHaveBeenCalledTimes(1)
  })
})

describe('AngerBarView', () => {
  it('fills from the current level toward the next one', () => {
    render(<AngerBarView score={7} level="angry" next={10} />)

    const bar = screen.getByRole('progressbar', { name: 'Anger toward Furious' })
    expect(bar).toHaveAttribute('aria-valuenow', '40')
    expect(screen.getByText('7 violations')).toBeInTheDocument()
    expect(screen.getByText('Angry')).toBeInTheDocument()
  })

  it('is full once the bear is furious', () => {
    render(<AngerBarView score={14} level="furious" next={0} />)

    expect(screen.getByRole('progressbar', { name: 'Anger at its peak' })).toHaveAttribute(
      'aria-valuenow',
      '100'
    )
  })
})
