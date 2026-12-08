import type { AngerEvent, HookHealth, Run, RunMeta } from '@api/apiTypes'
import type { HookStatus, LatestRunSummary } from './types'

export const hookStatuses = (health: HookHealth): HookStatus[] =>
  Object.entries(health)
    .map(([agent, installed]) => ({ agent, installed }))
    .sort((a, b) => a.agent.localeCompare(b.agent))

// The event cache is oldest first; the overview shows the newest first.
export const recentEvents = (events: AngerEvent[], count: number): AngerEvent[] =>
  events.slice(-count).reverse()

export const summarizeRun = (meta: RunMeta, run: Run): LatestRunSummary => {
  const verdictEvent = run.events.find((event) => event.type === 'verdict')
  return {
    id: meta.id,
    branch: meta.branch,
    started: meta.started,
    checkerCount: meta.checkers?.length ?? 0,
    verdict: verdictEvent?.verdict?.verdict ?? null,
    violationCount: verdictEvent?.verdict?.violations?.length ?? 0,
    message: verdictEvent?.verdict?.message,
  }
}
