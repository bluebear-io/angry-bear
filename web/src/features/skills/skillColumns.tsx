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

export const SKILL_COLUMNS: ColumnSpec<SkillRow>[] = [
  {
    id: 'name',
    header: 'Skill',
    width: 'lg',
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
    id: 'scope',
    header: 'Scope',
    width: 'sm',
    render: (row) => <Badge variant="outline">{row.scope}</Badge>,
  },
  {
    id: 'agent',
    header: 'Agent',
    width: 'sm',
    render: (row) => <TruncationTooltipCell content={row.agent} />,
  },
  { id: 'loaded', header: 'Loaded by', width: 'md', render: renderLoadedBy },
  {
    id: 'rules',
    header: 'Rules',
    width: 'sm',
    render: (row) => (
      <Text as="span" variant="bodySmall" color={row.ruleCount > 0 ? 'foreground' : 'muted'}>
        {row.ruleCount}
        {row.hasRepoRule ? ' (repo)' : ''}
      </Text>
    ),
  },
  {
    id: 'description',
    header: 'Description',
    width: 'lg',
    flex: true,
    render: (row) => <TruncationTooltipCell content={row.description} />,
  },
]
