import { Link } from '@tanstack/react-router'
import { Badge } from '@components/base/Badge'
import { Switch } from '@components/base/Switch'
import { Text } from '@components/base/Text'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { formatLastHook } from './utils'
import type { ColumnSpec } from '@components/composite/dataTable/types'
import type { ProjectRow } from './types'

export const makeProjectColumns = (
  now: number,
  onToggle: (key: string, skipped: boolean) => void
): ColumnSpec<ProjectRow>[] => [
  {
    id: 'repo',
    header: 'Repo',
    width: 'lg',
    flex: true,
    render: (row) => (
      <div className="flex items-center gap-2">
        <TruncationTooltipCell content={row.name} asChild>
          <Link
            to="/projects/$key"
            params={{ key: row.key }}
            className="text-primary text-sm font-medium hover:underline"
          >
            {row.name}
          </Link>
        </TruncationTooltipCell>
        {row.skipped && <Badge variant="outline">skipped</Badge>}
      </div>
    ),
  },
  {
    id: 'lastHook',
    header: 'Last hook',
    width: 'sm',
    render: (row) => (
      <Text as="span" variant="bodySmall" color="muted">
        {formatLastHook(row.lastHookAt, now)}
      </Text>
    ),
  },
  {
    id: 'agents',
    header: 'Agents',
    width: 'md',
    render: (row) => (
      <div className="flex flex-wrap gap-1">
        {row.agents.map((agent) => (
          <Badge key={agent} variant="secondary">
            {agent}
          </Badge>
        ))}
      </div>
    ),
  },
  {
    id: 'skills',
    header: 'Skills',
    width: 'xs',
    render: (row) => (
      <Text as="span" variant="bodySmall">
        {row.skillCount}
      </Text>
    ),
  },
  {
    id: 'on',
    header: 'On',
    width: 'xs',
    render: (row) => (
      <Switch
        aria-label={`Run angry-bear in ${row.name}`}
        checked={!row.skipped}
        disabled={row.pending}
        onCheckedChange={(checked) => onToggle(row.key, !checked)}
      />
    ),
  },
]
