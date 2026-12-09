import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { angerProgress, levelLabel } from './utils'
import type { AngerLevel } from '@api/apiTypes'
import type { BearSize } from './types'

export type AngerBarViewProps = {
  score: number
  level: AngerLevel
  next: number
  // sm is the header's compact bar: the level and score on one line above it.
  size?: BearSize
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

export const AngerBarView = ({ score, level, next, size = 'lg' }: AngerBarViewProps) => {
  const progress = angerProgress(score, level, next)
  const violations = score === 1 ? '1 violation' : `${score} violations`

  const renderLabels = () =>
    size === 'sm' ? (
      <Text as="span" variant="caption" className="whitespace-nowrap">
        {levelLabel(level)} · {violations}
      </Text>
    ) : (
      <div className="flex items-baseline justify-between gap-4">
        <Text as="span" variant="label">
          {levelLabel(level)}
        </Text>
        <Text as="span" variant="caption">
          {violations}
        </Text>
      </div>
    )

  // The fill's width eases to each new score the server sends.
  const renderBar = () => (
    <div
      role="progressbar"
      aria-label={progressLabel(level)}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={progress}
      className={cn('bg-muted overflow-hidden rounded-full', size === 'sm' ? 'h-1.5' : 'h-2')}
    >
      <svg className="block size-full" aria-hidden>
        <rect
          height="100%"
          width={`${progress}%`}
          className={cn(
            'transition-[width,fill] duration-700 ease-out motion-reduce:transition-none',
            fillClass(level)
          )}
        />
      </svg>
    </div>
  )

  return (
    <div className={cn('flex w-full flex-col', size === 'sm' ? 'w-32 gap-1' : 'max-w-xs gap-1.5')}>
      {renderLabels()}
      {renderBar()}
    </div>
  )
}
