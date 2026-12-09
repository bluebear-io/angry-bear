import { skipToken } from '@reduxjs/toolkit/query'
import { useGetAngerQuery, useGetJudgeRunQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { useBearReaction } from './useBearReaction'
import type { Anger } from '@api/apiTypes'
import type { BearReaction } from './types'

export type BearAnger = {
  // Undefined while loading or after a failed load; apiLogic logs the failure.
  anger: Anger | undefined
  isError: boolean
  reaction: BearReaction | null
  onReactionEnd: () => void
}

// With a runId the bear shows that judge run alone; without one, the last 24
// hours of the global selection.
export const useBearAnger = (runId?: string): BearAnger => {
  const { filters } = useGlobalFilters()
  const arg = { projects: filters.projects, agents: filters.agents }
  const selection = useGetAngerQuery(runId === undefined ? arg : skipToken)
  const run = useGetJudgeRunQuery(runId ?? skipToken)
  const anger = runId === undefined ? selection.data : run.data?.anger
  const current = runId === undefined ? selection.currentData : run.currentData?.anger
  const isError = runId === undefined ? selection.isError : run.isError

  // current is undefined until the new scope's anger arrives, so the previous
  // scope's anger is never compared against it.
  const scope = runId === undefined ? JSON.stringify(arg) : `run:${runId}`
  const { reaction, onReactionEnd } = useBearReaction(current, scope)

  return { anger, isError, reaction, onReactionEnd }
}
