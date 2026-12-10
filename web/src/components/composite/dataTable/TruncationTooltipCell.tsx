import type { MouseEvent, ReactNode } from 'react'
import { Slot } from 'radix-ui'
import { Text } from '@components/base/Text'
import { cn } from '@shared/utils/cn'

export type TruncationTooltipCellProps = {
  content: string
  className?: string
  // Clip and tooltip the single child element (for example a Link) instead of plain text.
  asChild?: boolean
  children?: ReactNode
}

const TRUNCATE_CLASS = 'block min-w-0 max-w-full truncate'

// The native tooltip is set only while the text is actually clipped, so values that fit
// never show a redundant tooltip.
export const TruncationTooltipCell = ({
  content,
  className,
  asChild = false,
  children,
}: TruncationTooltipCellProps) => {
  const handleMouseEnter = (event: MouseEvent<HTMLElement>) => {
    const element = event.currentTarget
    if (element.scrollWidth > element.clientWidth) element.setAttribute('title', content)
    else element.removeAttribute('title')
  }

  if (asChild) {
    return (
      <Slot.Root className={cn(TRUNCATE_CLASS, className)} onMouseEnter={handleMouseEnter}>
        {children}
      </Slot.Root>
    )
  }

  return (
    <Text
      as="span"
      variant="bodySmall"
      className={cn(TRUNCATE_CLASS, className)}
      onMouseEnter={handleMouseEnter}
    >
      {content}
    </Text>
  )
}
