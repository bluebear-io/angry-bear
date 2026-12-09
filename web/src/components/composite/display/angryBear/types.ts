import type { AngerLevel } from '@api/apiTypes'

export type BearReaction = 'stomp' | 'celebrate'

export type BearSize = 'sm' | 'lg'

// The face the bear shows: its anger level, or happy while it celebrates a pass.
export type BearMood = AngerLevel | 'happy'

export type BearMoments = {
  // The filter selection the anger was computed for.
  scope: string
  lastViolationAt?: string
  lastPassAt?: string
}
