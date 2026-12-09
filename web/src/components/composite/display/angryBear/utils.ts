import type { AngerLevel } from '@api/apiTypes'
import type { BearMoments, BearMood, BearReaction } from './types'

export const levelLabel = (level: AngerLevel): string => {
  switch (level) {
    case 'calm':
      return 'Calm'
    case 'grumpy':
      return 'Grumpy'
    case 'angry':
      return 'Angry'
    case 'furious':
      return 'Furious'
    default: {
      const exhaustive: never = level
      return exhaustive
    }
  }
}

// The score where each level starts, mirroring the server's thresholds in internal/anger.
const levelFloor = (level: AngerLevel): number => {
  switch (level) {
    case 'calm':
      return 0
    case 'grumpy':
      return 1
    case 'angry':
      return 5
    case 'furious':
      return 10
    default: {
      const exhaustive: never = level
      return exhaustive
    }
  }
}

// Percent of the way from the current level's floor to the next level's threshold.
export const angerProgress = (score: number, level: AngerLevel, next: number): number => {
  if (level === 'furious') return 100
  const floor = levelFloor(level)
  return Math.round(((score - floor) / (next - floor)) * 100)
}

// A new violation shows the furious face for the length of the stomp.
export const moodOf = (level: AngerLevel, reaction: BearReaction | null): BearMood => {
  switch (reaction) {
    case 'celebrate':
      return 'happy'
    case 'stomp':
      return 'furious'
    case null:
      return level
    default: {
      const exhaustive: never = reaction
      return exhaustive
    }
  }
}

const movedForward = (before: string | undefined, after: string | undefined): boolean =>
  after !== undefined && (before === undefined || Date.parse(after) > Date.parse(before))

export const reactionFor = (before: BearMoments, after: BearMoments): BearReaction | null => {
  if (before.scope !== after.scope) return null
  const newViolation = movedForward(before.lastViolationAt, after.lastViolationAt)
    ? after.lastViolationAt
    : undefined
  const newPass = movedForward(before.lastPassAt, after.lastPassAt) ? after.lastPassAt : undefined
  if (newViolation !== undefined && newPass !== undefined) {
    return Date.parse(newPass) > Date.parse(newViolation) ? 'celebrate' : 'stomp'
  }
  if (newViolation !== undefined) return 'stomp'
  if (newPass !== undefined) return 'celebrate'
  return null
}
