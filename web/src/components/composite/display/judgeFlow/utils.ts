import type { BadgeProps } from '@components/base/Badge'
import { NEUTRAL_TONE, SEVERITY_TONE } from './consts'
import type { RunSummary } from '@api/apiTypes'
import type { Bubble, FlowStatus, RunOutcome } from './types'

export const runOutcome = (summary: RunSummary): RunOutcome => {
  switch (summary.status) {
    case 'running':
      return 'running'
    case 'pass':
      return summary.warnings > 0 ? 'warned' : 'passed'
    case 'fail':
      return summary.refused ? 'refused' : 'warned'
    case 'error':
      return 'error'
    default: {
      const exhaustive: never = summary.status
      return exhaustive
    }
  }
}

// The model picks a finding's severity, so an unknown one is shown in a neutral tone.
export const severityTone = (severity: string | undefined) =>
  (severity && SEVERITY_TONE[severity]) || NEUTRAL_TONE

export const statusBadgeVariant = (status: FlowStatus): NonNullable<BadgeProps['variant']> => {
  switch (status) {
    case 'waiting':
      return 'outline'
    case 'running':
      return 'default'
    case 'done':
      return 'secondary'
    case 'failed':
      return 'destructive'
    default: {
      const exhaustive: never = status
      return exhaustive
    }
  }
}

export const connectorStrokeClass = (status: FlowStatus): string => {
  switch (status) {
    case 'waiting':
      return 'stroke-border'
    case 'running':
      return 'stroke-primary'
    case 'done':
      return 'stroke-success'
    case 'failed':
      return 'stroke-destructive'
    default: {
      const exhaustive: never = status
      return exhaustive
    }
  }
}

export const bubbleKindLabel = (kind: Bubble['kind']): string => {
  switch (kind) {
    case 'tool':
      return 'tool'
    case 'finding':
      return 'finding'
    case 'text':
      return 'says'
    default: {
      const exhaustive: never = kind
      return exhaustive
    }
  }
}

export const location = (file: string, line: number | undefined): string =>
  line ? `${file}:${line}` : file
