import type { ComponentPropsWithRef, ElementType } from 'react'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '@shadcn/lib/utils'

// `variant` is the primary control - each is a semantic typographic role that
// bundles size + weight + color from the design system. size/weight/color/align
// are optional overrides (twMerge ensures they win over the variant's defaults).
const textVariants = cva('', {
  variants: {
    variant: {
      lead: 'text-lg font-normal text-muted-foreground',
      body: 'text-base font-normal text-foreground',
      bodySmall: 'text-sm font-normal text-foreground',
      label: 'text-sm font-medium text-foreground',
      caption: 'text-xs font-normal text-muted-foreground',
    },
  },
  defaultVariants: { variant: 'body' },
})

const SIZE_CLASS = {
  xs: 'text-xs',
  sm: 'text-sm',
  base: 'text-base',
  lg: 'text-lg',
  xl: 'text-xl',
} as const

const WEIGHT_CLASS = {
  normal: 'font-normal',
  medium: 'font-medium',
  semibold: 'font-semibold',
  bold: 'font-bold',
} as const

const COLOR_CLASS = {
  foreground: 'text-foreground',
  muted: 'text-muted-foreground',
  primary: 'text-primary',
  secondary: 'text-secondary-foreground',
  destructive: 'text-destructive',
} as const

const ALIGN_CLASS = {
  left: 'text-left',
  center: 'text-center',
  right: 'text-right',
} as const

export type TextProps<E extends ElementType = 'p'> = {
  as?: E
  size?: keyof typeof SIZE_CLASS
  weight?: keyof typeof WEIGHT_CLASS
  color?: keyof typeof COLOR_CLASS
  align?: keyof typeof ALIGN_CLASS
} & VariantProps<typeof textVariants> &
  Omit<ComponentPropsWithRef<E>, 'color'>

// Override options are derived straight from the class maps, so they stay in sync
// automatically. `variant` lives inside the cva, so it's listed and `satisfies`-tied.
export const TEXT_VARIANTS = [
  'lead',
  'body',
  'bodySmall',
  'label',
  'caption',
] as const satisfies readonly NonNullable<TextProps['variant']>[]

export const TEXT_SIZES = Object.keys(SIZE_CLASS) as (keyof typeof SIZE_CLASS)[]
export const TEXT_WEIGHTS = Object.keys(WEIGHT_CLASS) as (keyof typeof WEIGHT_CLASS)[]
export const TEXT_COLORS = Object.keys(COLOR_CLASS) as (keyof typeof COLOR_CLASS)[]
export const TEXT_ALIGNS = Object.keys(ALIGN_CLASS) as (keyof typeof ALIGN_CLASS)[]

export function Text<E extends ElementType = 'p'>({
  as,
  variant,
  size,
  weight,
  color,
  align,
  className,
  ...props
}: TextProps<E>) {
  const Component: ElementType = as ?? 'p'
  return (
    <Component
      className={cn(
        textVariants({ variant }),
        size && SIZE_CLASS[size],
        weight && WEIGHT_CLASS[weight],
        color && COLOR_CLASS[color],
        align && ALIGN_CLASS[align],
        className
      )}
      {...props}
    />
  )
}
