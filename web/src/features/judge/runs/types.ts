import type { Verdict } from '@components/composite/display/judgeFlow'

export type RunOutcome = {
  // Null while the run has no verdict yet.
  verdict: Verdict['verdict'] | null
  // Only the checkers' cost: the judge records no cost for the parent session.
  checkerCost: number
  durationSeconds: number | null
}

export type RunOutcomeStat = 'verdict' | 'cost' | 'duration'
