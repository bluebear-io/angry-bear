import { useState } from 'react'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'
import { BubbleView } from './BubbleView'
import { VISIBLE_BUBBLE_COUNT } from './consts'
import type { Bubble } from './types'

export type BubbleListViewProps = {
  owner: string
  bubbles: Bubble[]
}

export const BubbleListView = ({ owner, bubbles }: BubbleListViewProps) => {
  const [expanded, setExpanded] = useState(false)

  const hidden = Math.max(bubbles.length - VISIBLE_BUBBLE_COUNT, 0)
  const firstShown = expanded ? 0 : hidden

  const handleToggle = () => setExpanded((current) => !current)

  const renderToggle = () => (
    <Button variant="ghost" size="xs" className="self-start" onClick={handleToggle}>
      <Text as="span" variant="caption">
        {expanded ? 'Show the newest only' : `Show ${hidden} earlier`}
      </Text>
    </Button>
  )

  if (bubbles.length === 0) return null

  return (
    <div className="flex flex-col gap-1">
      {hidden > 0 && renderToggle()}
      <ol
        aria-label={`${owner} messages`}
        className={cn('flex flex-col gap-1.5', expanded && 'max-h-72 overflow-y-auto pr-1')}
      >
        {bubbles.slice(firstShown).map((bubble, index) => (
          <BubbleView key={`${bubble.at}-${firstShown + index}`} bubble={bubble} />
        ))}
      </ol>
    </div>
  )
}
