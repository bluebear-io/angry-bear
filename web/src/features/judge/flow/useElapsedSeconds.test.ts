import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useElapsedSeconds } from './useElapsedSeconds'
import type { RunSummary } from '@api/apiTypes'

const started = '2026-12-09T10:50:55Z'
const summary = (overrides: Partial<RunSummary>): RunSummary => ({
  status: 'pass',
  refused: false,
  blocking: 0,
  warnings: 0,
  totalCost: 0,
  ...overrides,
})

describe('useElapsedSeconds', () => {
  it('shows no elapsed time for an overridden push, where no checker ran', () => {
    const { result } = renderHook(() =>
      useElapsedSeconds(started, summary({ status: 'overridden', overridden: 8 }))
    )
    expect(result.current).toBeUndefined()
  })

  it('counts up while the run is being judged', () => {
    const { result } = renderHook(() => useElapsedSeconds(started, summary({ status: 'running' })))
    expect(result.current).toBeGreaterThan(0)
  })

  it('shows the recorded duration of a finished run', () => {
    const { result } = renderHook(() =>
      useElapsedSeconds(started, summary({ status: 'pass', durationSeconds: 12 }))
    )
    expect(result.current).toBe(12)
  })
})
