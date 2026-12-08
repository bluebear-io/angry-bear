import { Link } from '@tanstack/react-router'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import type { LatestRunSummary } from '../types'

export type LatestRunViewProps = {
  run: LatestRunSummary
}

const renderVerdict = (run: LatestRunSummary) => {
  if (run.verdict === null) return <Badge variant="outline">running</Badge>
  return <Badge variant={run.verdict === 'pass' ? 'secondary' : 'destructive'}>{run.verdict}</Badge>
}

export const LatestRunView = ({ run }: LatestRunViewProps) => (
  <div className="flex flex-col gap-2">
    <div className="flex items-center justify-between gap-4">
      <Text variant="bodySmall" weight="medium">
        {run.branch}
      </Text>
      {renderVerdict(run)}
    </div>
    <Text variant="caption">
      Started {run.started} · {run.checkerCount} checkers · {run.violationCount} violations
    </Text>
    {run.message && <Text variant="bodySmall">{run.message}</Text>}
    <Button asChild variant="link" className="self-start p-0">
      <Link to="/judge/$runId" params={{ runId: run.id }}>
        <Text as="span" variant="label" color="primary">
          {run.verdict === null ? 'Watch the judge' : 'See how the judge decided'}
        </Text>
      </Link>
    </Button>
  </div>
)
