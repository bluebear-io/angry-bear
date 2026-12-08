import type { AnimationEvent } from 'react'
import { cn } from '@shared/utils/cn'
import {
  renderBrows,
  renderCheeks,
  renderEars,
  renderEyes,
  renderMouth,
  renderSparkles,
  renderSteam,
} from './bearParts'
import { BEAR_VIEW_BOX } from './consts'
import { moodOf } from './utils'
import type { AngerLevel } from '@api/apiTypes'
import type { BearMood, BearReaction, BearSize } from './types'

export type AngryBearViewProps = {
  level: AngerLevel
  reaction: BearReaction | null
  size: BearSize
  onReactionEnd: () => void
}

const sizeClass = (size: BearSize): string => {
  switch (size) {
    case 'sm':
      return 'size-9'
    case 'lg':
      return 'size-40'
    default: {
      const exhaustive: never = size
      return exhaustive
    }
  }
}

const reactionMotion = (reaction: BearReaction | null): string => {
  switch (reaction) {
    case 'stomp':
      return 'animate-bear-stomp'
    case 'celebrate':
      return 'animate-bear-celebrate'
    case null:
      return ''
    default: {
      const exhaustive: never = reaction
      return exhaustive
    }
  }
}

const moodMotion = (mood: BearMood): string => {
  switch (mood) {
    case 'calm':
      return 'animate-bear-breathe'
    case 'grumpy':
      return 'animate-bear-sulk'
    case 'angry':
      return 'animate-bear-huff'
    case 'furious':
      return 'animate-bear-shake'
    case 'happy':
      return ''
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

const moodLabel = (mood: BearMood): string => {
  switch (mood) {
    case 'calm':
      return 'The bear is calm'
    case 'grumpy':
      return 'The bear is grumpy'
    case 'angry':
      return 'The bear is angry'
    case 'furious':
      return 'The bear is furious'
    case 'happy':
      return 'The bear is celebrating'
    default: {
      const exhaustive: never = mood
      return exhaustive
    }
  }
}

export const AngryBearView = ({ level, reaction, size, onReactionEnd }: AngryBearViewProps) => {
  const mood = moodOf(level, reaction)

  // Sparkles inside the bear end their own animations; only the reaction's own end counts.
  const handleAnimationEnd = (event: AnimationEvent<HTMLDivElement>) => {
    if (reaction !== null && event.target === event.currentTarget) onReactionEnd()
  }

  const renderFace = () => (
    <>
      <circle cx={60} cy={66} r={40} className="fill-bear-blue-500" />
      {renderCheeks(mood)}
      <ellipse cx={60} cy={84} rx={21} ry={15} className="fill-bear-blue-200" />
      {renderBrows(mood)}
      {renderEyes(mood)}
      <ellipse cx={60} cy={76} rx={6} ry={4.5} className="fill-bear-blue-900" />
      {renderMouth(mood)}
    </>
  )

  return (
    <div
      data-reaction={reaction ?? 'none'}
      className={cn(
        'shrink-0 origin-bottom motion-reduce:animate-none',
        sizeClass(size),
        reactionMotion(reaction)
      )}
      onAnimationEnd={handleAnimationEnd}
    >
      <div className={cn('size-full origin-bottom motion-reduce:animate-none', moodMotion(mood))}>
        <svg
          role="img"
          aria-label={moodLabel(mood)}
          viewBox={BEAR_VIEW_BOX}
          className={cn(
            'size-full overflow-visible motion-reduce:animate-none',
            mood === 'furious' && 'animate-bear-glow'
          )}
        >
          {renderSteam(mood)}
          {renderEars(mood)}
          {renderFace()}
          {renderSparkles(mood)}
        </svg>
      </div>
    </div>
  )
}
