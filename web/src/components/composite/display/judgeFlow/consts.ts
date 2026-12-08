// The label the judge gives the parent session's events.
export const PARENT_SESSION = 'parent'

// How many of a node's newest bubbles show before it is expanded.
export const VISIBLE_BUBBLE_COUNT = 3

export const SEVERITY_TONE: Record<string, { text: string; border: string }> = {
  block: { text: 'text-severity-critical', border: 'border-severity-critical' },
  ask: { text: 'text-severity-high', border: 'border-severity-high' },
  warn: { text: 'text-severity-medium', border: 'border-severity-medium' },
}

export const NEUTRAL_TONE = { text: 'text-muted-foreground', border: 'border-border' }
