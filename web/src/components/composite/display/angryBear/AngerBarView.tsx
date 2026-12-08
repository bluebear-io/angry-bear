import { Text } from '@components/base/Text'
import { angerProgress, levelLabel } from './utils'
import type { AngerLevel } from '@api/apiTypes'

export type AngerBarViewProps = {
  score: number
  level: AngerLevel
  next: number
}

const fillClass = (level: AngerLevel): string => {
  switch (level) {
    case 'calm':
      return 'fill-bear-blue-400'
    case 'grumpy':
      return 'fill-severity-medium'
    case 'angry':
      return 'fill-severity-high'
    case 'furious':
      return 'fill-bear-glow'
    default: {
      const exhaustive: never = level
      return exhaustive
    }
  }
}

const progressLabel = (level: AngerLevel): string => {
  switch (level) {
    case 'calm':
      return `Anger toward ${levelLabel('grumpy')}`
    case 'grumpy':
      return `Anger toward ${levelLabel('angry')}`
    case 'angry':
      return `Anger toward ${levelLabel('furious')}`
    case 'furious':
      return 'Anger at its peak'
    default: {
      const exhaustive: never = level
      return exhaustive
    }
  }
}

export const AngerBarView = ({ score, level, next }: AngerBarViewProps) => {
  const progress = angerProgress(score, level, next)

  const renderLabels = () => (
    <div className="flex items-baseline justify-between gap-4">
      <Text as="span" variant="label">
        {levelLabel(level)}
      </Text>
      <Text as="span" variant="caption">
        {score === 1 ? '1 violation' : `${score} violations`}
      </Text>
    </div>
  )

  const renderBar = () => (
    <div
      role="progressbar"
      aria-label={progressLabel(level)}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={progress}
      className="bg-muted h-2 overflow-hidden rounded-full"
    >
      <svg className="block size-full" aria-hidden>
        <rect height="100%" width={`${progress}%`} className={fillClass(level)} />
      </svg>
    </div>
  )

  return (
    <div className="flex w-full max-w-xs flex-col gap-1.5">
      {renderLabels()}
      {renderBar()}
    </div>
  )
}
