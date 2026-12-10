import type { RunOutcome } from '@components/composite/display/judgeFlow'

export type LatestRunSummary = {
  id: string
  branch: string
  started: string
  checkerCount: number
  rootOnly: boolean
  outcome: RunOutcome
  violationCount: number
  message: string | undefined
}

export type HookStatus = { agent: string; installed: boolean }
