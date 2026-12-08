import type { ColumnWidth } from './types'

// Literal class strings, so the Tailwind scanner sees every one of them.
export const FIXED_WIDTH_CLASS: Record<ColumnWidth, string> = {
  xs: 'w-16 max-w-16 shrink-0',
  sm: 'w-24 max-w-24 shrink-0',
  md: 'w-40 max-w-40 shrink-0',
  lg: 'w-64 max-w-64 shrink-0',
  xl: 'w-96 max-w-96 shrink-0',
}

export const FLEX_WIDTH_CLASS: Record<ColumnWidth, string> = {
  xs: 'min-w-16',
  sm: 'min-w-24',
  md: 'min-w-40',
  lg: 'min-w-64',
  xl: 'min-w-96',
}

export const ACTIONS_COLUMN_CLASS = 'sticky right-0 w-20 max-w-20 shrink-0 bg-background'

export const ALIGN_CLASS = { left: 'text-left', right: 'text-right' } as const
