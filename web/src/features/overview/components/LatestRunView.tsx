import { formatStarted } from '@shared/utils/time'
import { Link } from '@tanstack/react-router'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { plural } from '@components/composite/display/judgeFlow'
import type { LatestRunSummary } from '../types'

export type LatestRunViewProps = {
  run: LatestRunSummary
}

const renderOutcome = (outcome: LatestRunSummary['outcome']) => {
  switch (outcome) {
    case 'running':
      return <Badge variant="outline">running</Badge>
    case 'passed':
      return <Badge variant="secondary">pass</Badge>
    case 'warned':
      return (
        <Badge variant="outline" className="text-warning">
          warnings
        </Badge>
      )
    case 'refused':
      return <Badge variant="destructive">refused</Badge>
    case 'error':
      return (
        <Badge variant="outline" className="text-warning">
          error
        </Badge>
      )
    case 'overridden':
      return (
        <Badge variant="outline" className="border-severity-high text-severity-high-soft">
          overridden
        </Badge>
      )
    default: {
      const exhaustive: never = outcome
      return exhaustive
    }
  }
}

export const LatestRunView = ({ run }: LatestRunViewProps) => (
  <div className="flex flex-col gap-2">
    <div className="flex items-center justify-between gap-4">
      <Text variant="bodySmall" weight="medium">
        {run.branch}
      </Text>
      {renderOutcome(run.outcome)}
    </div>
    <Text variant="caption">
      Started {formatStarted(run.started)} ·{' '}
      {run.rootOnly ? 'root judge only' : plural(run.checkerCount, 'checker')} ·{' '}
      {plural(run.violationCount, 'violation')}
    </Text>
    {run.message && <Text variant="bodySmall">{run.message}</Text>}
    <Button asChild variant="link" className="self-start p-0">
      <Link to="/judge/$runId" params={{ runId: run.id }}>
        <Text as="span" variant="label" color="primary">
          {run.outcome === 'running' ? 'Watch the judge' : 'See how the judge decided'}
        </Text>
      </Link>
    </Button>
  </div>
)
