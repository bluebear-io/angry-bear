import { useEffect, useState } from 'react'
import { ELAPSED_TICK_MS } from './consts'

// Seconds since started: the run's recorded duration once it is done, else a
// wall clock that ticks while the run is being judged.
export const useElapsedSeconds = (
  started: string | undefined,
  durationSeconds: number | undefined
): number | undefined => {
  const [now, setNow] = useState(() => Date.now())
  const ticking = started !== undefined && durationSeconds === undefined

  useEffect(() => {
    if (!ticking) return
    const timer = setInterval(() => setNow(Date.now()), ELAPSED_TICK_MS)
    return () => clearInterval(timer)
  }, [ticking])

  if (started === undefined) return undefined
  if (durationSeconds !== undefined) return durationSeconds
  return Math.max(0, Math.floor((now - Date.parse(started)) / 1000))
}
