import type { Run } from '@api/apiTypes'
import type { RunOutcome } from './types'

export const summarizeRunOutcome = (run: Run): RunOutcome => {
  const verdictEvent = run.events.find((event) => event.type === 'verdict')
  const checkerCost = run.events
    .filter((event) => event.type === 'checker_done')
    .reduce((sum, event) => sum + (event.cost ?? 0), 0)
  return {
    verdict: verdictEvent?.verdict?.verdict ?? null,
    checkerCost,
    durationSeconds: verdictEvent
      ? Math.round((Date.parse(verdictEvent.at) - Date.parse(run.meta.started)) / 1000)
      : null,
  }
}

export const formatDuration = (seconds: number): string =>
  seconds < 60 ? `${seconds} s` : `${Math.floor(seconds / 60)} min ${seconds % 60} s`

export const formatStarted = (iso: string): string => new Date(iso).toLocaleString()
