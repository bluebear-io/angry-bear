import { Link } from '@tanstack/react-router'
import { Button } from '@components/base/Button'
import { Text } from '@components/base/Text'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { RunOutcomeCellController } from './runOutcomeCell/RunOutcomeCellController'
import { formatStarted } from './utils'
import type { RunMeta } from '@api/apiTypes'
import type { ColumnSpec } from '@components/composite/dataTable/types'
import type { RunOutcomeStat } from './types'

const outcomeColumn = (
  id: RunOutcomeStat,
  header: string,
  width: ColumnSpec<RunMeta>['width']
): ColumnSpec<RunMeta> => ({
  id,
  header,
  width,
  render: (run) => <RunOutcomeCellController runId={run.id} stat={id} />,
})

export const RUN_COLUMNS: ColumnSpec<RunMeta>[] = [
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
  outcomeColumn('verdict', 'Verdict', 'sm'),
  outcomeColumn('cost', 'Checker cost', 'sm'),
  outcomeColumn('duration', 'Duration', 'sm'),
  {
    id: 'started',
    header: 'Started',
    width: 'md',
    render: (run) => <TruncationTooltipCell content={formatStarted(run.started)} />,
  },
]
