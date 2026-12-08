export type LatestRunSummary = {
  id: string
  branch: string
  started: string
  checkerCount: number
  // Null until the run writes its verdict event.
  verdict: string | null
  violationCount: number
  message: string | undefined
}

export type HookStatus = { agent: string; installed: boolean }
