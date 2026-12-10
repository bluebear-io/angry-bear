import { useEffect, useState } from 'react'
import { ELAPSED_TICK_MS } from './consts'
import type { RunSummary } from '@api/apiTypes'

// Seconds since started: a wall clock that ticks while the run is being
// judged, else the run's recorded duration. An overridden push ran no checker
// and records none.
export const useElapsedSeconds = (
  started: string | undefined,
  summary: RunSummary | undefined
): number | undefined => {
  const [now, setNow] = useState(() => Date.now())
  const ticking = started !== undefined && summary?.status === 'running'

  useEffect(() => {
    if (!ticking) return
    const timer = setInterval(() => setNow(Date.now()), ELAPSED_TICK_MS)
    return () => clearInterval(timer)
  }, [ticking])

  if (started === undefined || summary === undefined) return undefined
  if (ticking) return Math.max(0, Math.floor((now - Date.parse(started)) / 1000))
  return summary.durationSeconds
}
