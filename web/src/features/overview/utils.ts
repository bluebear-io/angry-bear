import { runOutcome } from '@components/composite/display/judgeFlow'
import type { AgentHealth, AngerEvent, RunListItem } from '@api/apiTypes'
import type { HookStatus, LatestRunSummary } from './types'

export const hookStatuses = (agents: AgentHealth[]): HookStatus[] =>
  agents
    .map(({ agent, installed }) => ({ agent, installed }))
    .sort((a, b) => a.agent.localeCompare(b.agent))

// The server sends events newest first.
export const recentEvents = (events: AngerEvent[], count: number): AngerEvent[] =>
  events.slice(0, count)

export const summarizeRun = (run: RunListItem): LatestRunSummary => ({
  id: run.id,
  branch: run.branch,
  started: run.started,
  checkerCount: run.checkers?.length ?? 0,
  rootOnly: run.rootOnly ?? false,
  outcome: runOutcome(run.summary),
  violationCount: run.summary.blocking + run.summary.warnings + (run.summary.overridden ?? 0),
  message: run.summary.message,
})
