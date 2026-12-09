import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { bubbleToneClass } from './utils'
import type { Bubble } from './types'

export type SpeechBubbleViewProps = {
  owner: string
  bubble: Bubble
}

// Callers key it by bubble.seq, so each new line mounts and pops in once.
export const SpeechBubbleView = ({ owner, bubble }: SpeechBubbleViewProps) => (
  <div
    role="status"
    aria-label={`${owner} says`}
    data-tone={bubble.tone}
    className={cn(
      'animate-bubble-pop text-bubble-foreground w-full rounded-xl px-3 py-2 font-mono motion-reduce:animate-none',
      bubbleToneClass(bubble.tone)
    )}
  >
    <Text as="span" size="xs" className="text-bubble-foreground line-clamp-4 break-words">
      {bubble.text}
    </Text>
  </div>
)
