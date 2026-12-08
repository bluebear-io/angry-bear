import { useCallback, useEffect, useRef, useState } from 'react'
import { REDUCED_MOTION_QUERY } from './consts'
import { reactionFor } from './utils'
import type { Anger } from '@api/apiTypes'
import type { BearMoments, BearReaction } from './types'

export type BearReactionState = {
  reaction: BearReaction | null
  onReactionEnd: () => void
}

// Plays a reaction when a new violation or pass arrives after the first anger the bear sees
// for the current project; a project switch only sets a new baseline. The view ends it on
// animationend; with reduced motion no animation runs to end it, so no
// reaction starts.
export const useBearReaction = (anger: Anger | undefined): BearReactionState => {
  const [reaction, setReaction] = useState<BearReaction | null>(null)
  const seen = useRef<BearMoments | undefined>(undefined)

  const projectRoot = anger?.projectRoot
  const lastViolationAt = anger?.lastViolationAt
  const lastPassAt = anger?.lastPassAt

  useEffect(() => {
    if (projectRoot === undefined) return
    const current = { projectRoot, lastViolationAt, lastPassAt }
    const before = seen.current
    seen.current = current
    if (before === undefined) return
    const next = reactionFor(before, current)
    if (next === null || window.matchMedia(REDUCED_MOTION_QUERY).matches) return
    setReaction(next)
  }, [projectRoot, lastViolationAt, lastPassAt])

  const onReactionEnd = useCallback(() => setReaction(null), [])

  return { reaction, onReactionEnd }
}
