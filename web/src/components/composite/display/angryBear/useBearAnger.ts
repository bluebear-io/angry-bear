import { useGetAngerQuery } from '@api/apiLogic'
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
  const { data, isError } = useGetAngerQuery()

  const { reaction, onReactionEnd } = useBearReaction(data)

  return { anger: data, isError, reaction, onReactionEnd }
}
