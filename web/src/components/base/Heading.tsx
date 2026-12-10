import type { ComponentPropsWithoutRef, ElementType } from 'react'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '@shadcn/lib/utils'

// `variant` is the primary control - it sets the display size/weight and the
// default semantic element. `color` is an optional override; `as` overrides the
// rendered tag (e.g. a visually-large heading that should still be an <h2>).
const headingVariants = cva('font-heading tracking-tight', {
  variants: {
    variant: {
      display: 'text-4xl font-semibold',
      h1: 'text-3xl font-semibold',
      h2: 'text-2xl font-semibold',
      h3: 'text-xl font-medium',
      h4: 'text-lg font-medium',
    },
    color: {
      foreground: 'text-foreground',
      muted: 'text-muted-foreground',
      primary: 'text-primary',
    },
  },
  defaultVariants: { variant: 'h1', color: 'foreground' },
})

const VARIANT_TAG = {
  display: 'h1',
  h1: 'h1',
  h2: 'h2',
  h3: 'h3',
  h4: 'h4',
} as const

export type HeadingProps = {
  as?: ElementType
} & VariantProps<typeof headingVariants> &
  Omit<ComponentPropsWithoutRef<'h2'>, 'color'>

// `satisfies` ties these to the unions derived from headingVariants, so editing
// the cva without updating these lists fails to compile rather than drifting.
export const HEADING_VARIANTS = [
  'display',
  'h1',
  'h2',
  'h3',
  'h4',
] as const satisfies readonly NonNullable<HeadingProps['variant']>[]

export const HEADING_COLORS = [
  'foreground',
  'muted',
  'primary',
] as const satisfies readonly NonNullable<HeadingProps['color']>[]

export function Heading({ as, variant, color, className, ...props }: HeadingProps) {
  const Component: ElementType = as ?? VARIANT_TAG[variant ?? 'h1']
  return <Component className={cn(headingVariants({ variant, color }), className)} {...props} />
}
