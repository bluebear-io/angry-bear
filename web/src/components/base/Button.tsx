import type { ComponentProps } from 'react'
import { Button as ShadcnButton } from '@shadcn/components/ui/button'
import { cn } from '@shared/utils/cn'

export { buttonVariants } from '@shadcn/components/ui/button'

export type ButtonProps = ComponentProps<typeof ShadcnButton>

// `satisfies` couples these to the variant unions derived from the button cva, so
// renaming/removing a variant fails to compile here rather than drifting silently.
export const BUTTON_VARIANTS = [
  'default',
  'secondary',
  'outline',
  'ghost',
  'destructive',
  'link',
] as const satisfies readonly NonNullable<ButtonProps['variant']>[]

export const BUTTON_SIZES = [
  'xs',
  'sm',
  'default',
  'lg',
  'icon',
] as const satisfies readonly NonNullable<ButtonProps['size']>[]

export const INVERTED_PRIMARY_BUTTON_CLASS =
  'bg-foreground text-background hover:bg-foreground/90 hover:text-background'

// Outline buttons fill with bg-background (and dark:bg-input/30) at rest; this makes
// them transparent with only the border and the outline hover tint.
export const TRANSPARENT_OUTLINE_BUTTON_CLASS = 'bg-transparent bg-clip-border dark:bg-transparent'

// Disable the vendored overlay (`hover:before:bg-white/20`) so default hover is inverted.
const DEFAULT_VARIANT_HOVER_CLASS =
  'hover:bg-foreground/90 hover:text-background hover:before:bg-transparent dark:hover:before:bg-transparent'

// Enabled buttons get a pointer cursor; disabled buttons keep the default
// (they already set `pointer-events-none`). Consumer classNames win via cn.
export function Button({ className, variant, ...props }: ButtonProps) {
  const isDefaultVariant = variant == null || variant === 'default'
  return (
    <ShadcnButton
      {...props}
      variant={variant}
      className={cn(
        'cursor-pointer',
        isDefaultVariant && DEFAULT_VARIANT_HOVER_CLASS,
        variant === 'outline' && 'aria-expanded:bg-pressed dark:aria-expanded:bg-muted',
        variant === 'secondary' &&
          'hover:bg-hover dark:hover:bg-[color-mix(in_oklch,var(--secondary),var(--foreground)_10%)] aria-expanded:bg-pressed dark:aria-expanded:bg-secondary',
        variant === 'ghost' && 'aria-expanded:bg-pressed dark:aria-expanded:bg-muted',
        className
      )}
    />
  )
}
