import type { RunEvent } from '@api/apiTypes'

export type Verdict = NonNullable<RunEvent['verdict']>
export type Violation = NonNullable<Verdict['violations']>[number]

export type FlowStatus = 'waiting' | 'running' | 'done' | 'failed'

export type Bubble = {
  kind: 'tool' | 'finding' | 'text'
  text: string
  severity?: string
  at: string
}

export type NodeState = { label: string; detail: string; status: FlowStatus; bubbles: Bubble[] }

export type CheckerState = {
  // The checker's index in the run's checkers; names can repeat.
  index: number
  name: string
  skill: string
  files: number
  status: FlowStatus
  bubbles: Bubble[]
  cost?: number
  seconds?: number
  // Why the checker gave no readable verdict, when it failed.
  failure?: string
}

// What a run's summary means for the push: a fail refuses only with a blocking violation.
export type RunOutcome = 'running' | 'passed' | 'warned' | 'refused' | 'error'

export type FlowState = {
  root: NodeState
  checkers: CheckerState[]
  parent: NodeState
  verdict?: Verdict
}
