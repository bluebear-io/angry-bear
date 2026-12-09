import { useGetAngerQuery } from '@api/apiLogic'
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

export const useBearAnger = (): BearAnger => {
  const { filters } = useGlobalFilters()
  const arg = { projects: filters.projects, agents: filters.agents }
  const { data, currentData, isError } = useGetAngerQuery(arg)

  // currentData is undefined until the new selection's anger arrives, so the
  // previous selection's anger is never compared against it.
  const { reaction, onReactionEnd } = useBearReaction(currentData, JSON.stringify(arg))

  return { anger: data, isError, reaction, onReactionEnd }
}
