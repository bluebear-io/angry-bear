export const REDUCED_MOTION_QUERY = '(prefers-reduced-motion: reduce)'

export const BEAR_VIEW_BOX = '0 0 120 120'

// Celebration sparkles around the head, staggered so they twinkle in turn.
export const SPARKLES = [
  { x: 14, y: 20, delayClass: '' },
  { x: 106, y: 24, delayClass: '[animation-delay:200ms]' },
  { x: 10, y: 82, delayClass: '[animation-delay:400ms]' },
  { x: 110, y: 78, delayClass: '[animation-delay:600ms]' },
]

// Steam rising above each ear, the second puff half a cycle behind the first.
export const STEAM_PUFFS = [
  { x: 14, y: 30, r: 4, delayClass: '' },
  { x: 106, y: 30, r: 4, delayClass: '' },
  { x: 18, y: 22, r: 3, delayClass: '[animation-delay:700ms]' },
  { x: 102, y: 22, r: 3, delayClass: '[animation-delay:700ms]' },
]
