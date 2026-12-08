import type { MouseEvent } from 'react'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'

export type TruncationTooltipCellProps = {
  content: string
  className?: string
}

// The native tooltip is set only while the text is actually clipped, so values that fit
// never show a redundant tooltip.
export const TruncationTooltipCell = ({ content, className }: TruncationTooltipCellProps) => {
  const handleMouseEnter = (event: MouseEvent<HTMLElement>) => {
    const element = event.currentTarget
    if (element.scrollWidth > element.clientWidth) element.setAttribute('title', content)
    else element.removeAttribute('title')
  }

  return (
    <Text
      as="span"
      variant="bodySmall"
      className={cn('block min-w-0 max-w-full truncate', className)}
      onMouseEnter={handleMouseEnter}
    >
      {content}
    </Text>
  )
}
