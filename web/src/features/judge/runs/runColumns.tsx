import { Link } from '@tanstack/react-router'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { runOutcome } from '@components/composite/display/judgeFlow'
import { formatStarted } from '@shared/utils/time'
import { formatDuration } from './utils'
import type { RunListItem } from '@api/apiTypes'
import type { ColumnSpec } from '@components/composite/dataTable/types'

const renderOutcome = (run: RunListItem) => {
  const outcome = runOutcome(run.summary)
  switch (outcome) {
    case 'running':
      return <Badge variant="default">running</Badge>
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

const renderValue = (value: string) => (
  <Text as="span" variant="bodySmall">
    {value}
  </Text>
)

const COLUMNS: ColumnSpec<RunListItem>[] = [
  {
    id: 'push',
    header: 'Push',
    width: 'lg',
    flex: true,
    render: (run) => (
      <Button asChild variant="link" className="h-auto max-w-full justify-start p-0">
        <Link to="/judge/$runId" params={{ runId: run.id }}>
          <TruncationTooltipCell content={run.top} asChild>
            <Text as="span" variant="label" color="primary">
              {run.top}
            </Text>
          </TruncationTooltipCell>
        </Link>
      </Button>
    ),
  },
  {
    id: 'branch',
    header: 'Branch',
    width: 'md',
    render: (run) => <TruncationTooltipCell content={run.branch} />,
  },
  { id: 'verdict', header: 'Verdict', width: 'sm', render: renderOutcome },
  {
    id: 'cost',
    header: 'Total cost',
    width: 'sm',
    render: (run) => renderValue(`$${run.summary.totalCost.toFixed(2)}`),
  },
  {
    id: 'duration',
    header: 'Duration',
    width: 'sm',
    render: (run) =>
      renderValue(
        run.summary.durationSeconds === undefined
          ? '—'
          : formatDuration(run.summary.durationSeconds)
      ),
  },
  {
    id: 'started',
    header: 'Started',
    width: 'md',
    render: (run) => <TruncationTooltipCell content={formatStarted(run.started)} />,
  },
]

// projectNames maps a project key to its name; a run of a project the list no
// longer has shows its key.
export const runColumns = (
  showProject: boolean,
  projectNames: Record<string, string>
): ColumnSpec<RunListItem>[] => {
  if (!showProject) return COLUMNS
  const [push, ...rest] = COLUMNS
  const project: ColumnSpec<RunListItem> = {
    id: 'project',
    header: 'Project',
    width: 'md',
    render: (run) => <TruncationTooltipCell content={projectNames[run.project] ?? run.project} />,
  }
  return [push, project, ...rest]
}
