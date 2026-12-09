import { runOutcome } from '@components/composite/display/judgeFlow'
import type { RunSummary } from '@api/apiTypes'
import type { FlowState } from '@components/composite/display/judgeFlow'

export type RunStatus = { text: string; tone: 'active' | 'refused' | 'passed' | 'warned' }

export const runStatus = (flow: FlowState, summary: RunSummary): RunStatus => {
  const outcome = runOutcome(summary)
  switch (outcome) {
    case 'running':
      if (flow.parent.status === 'running')
        return { text: flow.rootOnly ? 'Judging' : 'Weighing', tone: 'active' }
      if (flow.root.status === 'done') return { text: 'Checking', tone: 'active' }
      return { text: 'Planning', tone: 'active' }
    case 'refused':
      return { text: 'Refused', tone: 'refused' }
    case 'passed':
      return { text: 'Passed', tone: 'passed' }
    case 'warned':
      return { text: 'Passed with warnings', tone: 'warned' }
    case 'error':
      return { text: 'Judge error', tone: 'warned' }
    case 'overridden':
      return { text: 'Overridden', tone: 'warned' }
    default: {
      const exhaustive: never = outcome
      return exhaustive
    }
  }
}

export const formatElapsed = (seconds: number): string =>
  `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`

// The stream appends a running run's events but sends its summary only with the
// verdict, so until then the cost is what its checkers' done events report.
export const runCost = (flow: FlowState, summary: RunSummary): number =>
  summary.status === 'running'
    ? flow.checkers.reduce((sum, checker) => sum + (checker.cost ?? 0), 0)
    : summary.totalCost
