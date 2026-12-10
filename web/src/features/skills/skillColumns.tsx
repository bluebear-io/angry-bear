import { Link } from '@tanstack/react-router'
import { Badge } from '@components/base/Badge'
import { Text } from '@components/base/Text'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import type { ColumnSpec } from '@components/composite/dataTable/types'
import type { SkillRow } from './types'

const renderLoadedBy = (row: SkillRow) =>
  row.loadedBy.length === 0 ? (
    <Text as="span" variant="caption">
      not loaded
    </Text>
  ) : (
    <div className="flex flex-wrap gap-1">
      {row.loadedBy.map((agent) => (
        <Badge key={agent} variant="secondary">
          {agent}
        </Badge>
      ))}
    </div>
  )

const renderChecks = (row: SkillRow) =>
  row.checks.length === 0 ? (
    <Text as="span" variant="caption">
      none
    </Text>
  ) : (
    <div className="flex flex-wrap gap-1">
      {row.checks.map((pattern) => (
        <code key={pattern} className="bg-muted rounded px-1.5 py-0.5 font-mono text-xs">
          {pattern}
        </code>
      ))}
    </div>
  )

export const SKILL_COLUMNS: ColumnSpec<SkillRow>[] = [
  {
    id: 'name',
    header: 'Skill',
    width: 'lg',
    flex: true,
    render: (row) => (
      <TruncationTooltipCell content={row.name} asChild>
        <Link
          to="/skills/$name"
          params={{ name: row.name }}
          search={{ project: row.project }}
          className="text-primary text-sm font-medium hover:underline"
        >
          {row.name}
        </Link>
      </TruncationTooltipCell>
    ),
  },
  {
    id: 'project',
    header: 'Project',
    width: 'md',
    render: (row) => <TruncationTooltipCell content={row.projectLabel} />,
  },
  { id: 'checks', header: 'Checks files', width: 'lg', render: renderChecks },
  { id: 'loaded', header: 'Loaded by', width: 'md', render: renderLoadedBy },
]
