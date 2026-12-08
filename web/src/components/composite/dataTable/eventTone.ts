import type { AngerEvent } from '@api/apiTypes'

// Mirrors the terminal log: block red, expire yellow, load blue, everything else green.
export const eventToneClass = (event: AngerEvent): string => {
  if (event.isBlock) return 'text-destructive'
  if (event.isExpire) return 'text-warning'
  if (event.isLoad) return 'text-severity-low'
  return 'text-success'
}
