import { runOutcome } from '@components/composite/display/judgeFlow'
import type { AgentHealth, AngerEvent, RunListItem } from '@api/apiTypes'
import type { HookStatus, LatestRunSummary } from './types'

export const hookStatuses = (agents: AgentHealth[]): HookStatus[] =>
  agents
    .map(({ agent, installed }) => ({ agent, installed }))
    .sort((a, b) => a.agent.localeCompare(b.agent))

// The event cache is oldest first; the overview shows the newest first.
export const recentEvents = (events: AngerEvent[], count: number): AngerEvent[] =>
  events.slice(-count).reverse()

export const summarizeRun = (run: RunListItem): LatestRunSummary => ({
  id: run.id,
  branch: run.branch,
  started: run.started,
  checkerCount: run.checkers?.length ?? 0,
  outcome: runOutcome(run.summary),
  violationCount: run.summary.blocking + run.summary.warnings,
  message: run.summary.message,
})
