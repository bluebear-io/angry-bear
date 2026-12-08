import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { bubbleKindLabel, severityTone } from './utils'
import type { Bubble } from './types'

export type BubbleViewProps = {
  bubble: Bubble
}

export const BubbleView = ({ bubble }: BubbleViewProps) => {
  const tone = severityTone(bubble.severity)

  return (
    <li
      className={cn(
        'animate-in fade-in slide-in-from-bottom-1 motion-reduce:animate-none flex flex-col gap-0.5 rounded-2xl rounded-tl-sm border px-3 py-1.5',
        bubble.kind === 'tool' ? 'bg-muted border-transparent' : 'bg-card',
        bubble.kind === 'finding' ? tone.border : bubble.kind === 'text' && 'border-border'
      )}
    >
      <div className="flex items-center gap-2">
        <Text as="span" variant="caption">
          {bubbleKindLabel(bubble.kind)}
        </Text>
        {bubble.severity && (
          <Text as="span" variant="caption" weight="semibold" className={tone.text}>
            {bubble.severity}
          </Text>
        )}
      </div>
      <Text variant="bodySmall" className="break-all">
        {bubble.text}
      </Text>
    </li>
  )
}
