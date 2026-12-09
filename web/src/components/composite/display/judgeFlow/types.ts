import type { RunEvent } from '@api/apiTypes'

export type Verdict = NonNullable<RunEvent['verdict']>
export type Violation = NonNullable<Verdict['violations']>[number]

export type FlowStatus = 'waiting' | 'running' | 'done' | 'failed'

// How a bubble, feed line or tag is colored: a finding's severity, a passing
// checker, or plain talk.
export type Tone = 'neutral' | 'block' | 'ask' | 'warn' | 'pass' | 'failed'

export type Bubble = {
  text: string
  tone: Tone
  // The index of the event that said it, so each new bubble mounts (and pops) anew.
  seq: number
}

export type Finding = {
  file: string
  line?: number
  severity?: string
  summary: string
  // The parent judge's verdict has no violation for it.
  dropped?: boolean
}

export type CheckerState = {
  // The checker's index in the run's checkers; names can repeat.
  index: number
  // The aspect's name; equal to the skill when the checker holds all of it.
  name: string
  skill: string
  files: string[]
  status: FlowStatus
  bubble?: Bubble
  findings: Finding[]
  cost?: number
  seconds?: number
  // Why the checker gave no readable verdict, when it failed.
  failure?: string
}

export type RootState = {
  status: FlowStatus
  // What the root judge did with the push, from the run's plan.
  says: string
}

export type ParentState = {
  status: FlowStatus
  startedAt?: string
  bubble?: Bubble
  // What the parent judge's own session cost: the run's total less the checkers'.
  cost?: number
  seconds?: number
}

export type FeedItem = {
  seq: number
  at: string
  who: string
  text: string
  tone: Tone
}

// What a run's summary means for the push: a fail refuses only with a blocking violation.
export type RunOutcome = 'running' | 'passed' | 'warned' | 'refused' | 'error' | 'overridden'

export type FlowState = {
  root: RootState
  checkers: CheckerState[]
  parent: ParentState
  verdict?: Verdict
  // Every event of the run, oldest first.
  feed: FeedItem[]
  fileCount: number
  skillCount: number
  // No files are mapped to skills: the run has no checkers, and the parent
  // judges the push against the instruction files alone.
  rootOnly: boolean
}
