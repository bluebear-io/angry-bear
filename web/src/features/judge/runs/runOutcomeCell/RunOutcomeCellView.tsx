import { Badge } from '@components/base/Badge'
import { Text } from '@components/base/Text'
import { formatDuration } from '../utils'
import type { RunOutcome, RunOutcomeStat } from '../types'

export type RunOutcomeCellViewProps = {
  stat: RunOutcomeStat
  // Undefined while the run's events load.
  outcome: RunOutcome | undefined
  failed: boolean
}

const renderVerdict = (verdict: RunOutcome['verdict']) => {
  if (verdict === null) return <Badge variant="default">running</Badge>
  switch (verdict) {
    case 'pass':
      return <Badge variant="secondary">pass</Badge>
    case 'fail':
      return <Badge variant="destructive">refused</Badge>
    case 'error':
      return (
        <Badge variant="outline" className="text-warning">
          error
        </Badge>
      )
    default: {
      const exhaustive: never = verdict
      return exhaustive
    }
  }
}

const renderValue = (value: string) => (
  <Text as="span" variant="bodySmall">
    {value}
  </Text>
)

export const RunOutcomeCellView = ({ stat, outcome, failed }: RunOutcomeCellViewProps) => {
  if (failed) {
    return (
      <Text as="span" variant="caption" color="destructive">
        unreadable
      </Text>
    )
  }
  if (!outcome) {
    return (
      <Text as="span" variant="caption">
        loading
      </Text>
    )
  }

  switch (stat) {
    case 'verdict':
      return renderVerdict(outcome.verdict)
    case 'cost':
      return renderValue(`$${outcome.checkerCost.toFixed(2)}`)
    case 'duration':
      return renderValue(
        outcome.durationSeconds === null ? '—' : formatDuration(outcome.durationSeconds)
      )
    default: {
      const exhaustive: never = stat
      return exhaustive
    }
  }
}
