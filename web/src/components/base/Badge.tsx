import type { ComponentProps } from 'react'
import { Badge as ShadcnBadge } from '@shadcn/components/ui/badge'
import { cn } from '@shared/utils/cn'

export type BadgeProps = ComponentProps<typeof ShadcnBadge>

// `satisfies` ties this to the variant union derived from the badge cva, so a
// renamed/removed variant fails to compile here rather than drifting silently.
export const BADGE_VARIANTS = [
  'default',
  'secondary',
  'destructive',
  'outline',
  'ghost',
  'link',
] as const satisfies readonly NonNullable<BadgeProps['variant']>[]

export function Badge({ variant, className, ...props }: BadgeProps) {
  return (
    <ShadcnBadge
      variant={variant}
      className={cn(
        variant === 'secondary' && '[a]:hover:bg-hover dark:[a]:hover:bg-secondary/80',
        variant === 'outline' && '[a]:hover:bg-hover',
        variant === 'ghost' && 'hover:bg-hover',
        className
      )}
      {...props}
    />
  )
}

export { badgeVariants } from '@shadcn/components/ui/badge'
