import { useMemo } from 'react'
import { Pencil, Trash2 } from 'lucide-react'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { destinationOf } from '../../utils'
import type { ColumnSpec } from '@components/composite/dataTable/types'
import type { ProjectRule } from '../../types'

export type RulesTableViewProps = {
  rules: ProjectRule[]
  showProject: boolean
  onEdit: (rule: ProjectRule) => void
  onDelete: (rule: ProjectRule) => void
}

const PROJECT_COLUMN: ColumnSpec<ProjectRule> = {
  id: 'project',
  header: 'Project',
  width: 'md',
  render: (rule) => <TruncationTooltipCell content={rule.projectName} />,
}

const COLUMNS: ColumnSpec<ProjectRule>[] = [
  {
    id: 'tool',
    header: 'Tool',
    width: 'sm',
    render: (rule) => <TruncationTooltipCell content={rule.tool} />,
  },
  {
    id: 'path',
    header: 'Path',
    width: 'lg',
    flex: true,
    render: (rule) => <TruncationTooltipCell content={rule.path} />,
  },
  {
    id: 'command',
    header: 'Command',
    width: 'sm',
    render: (rule) => <TruncationTooltipCell content={rule.command ?? 'any'} />,
  },
  {
    id: 'agent',
    header: 'Agent',
    width: 'sm',
    render: (rule) => <TruncationTooltipCell content={rule.agent} />,
  },
  {
    id: 'source',
    header: 'Source',
    width: 'sm',
    render: (rule) => {
      const destination = destinationOf(rule)
      switch (destination) {
        case 'repo':
          return <Badge variant="secondary">repo</Badge>
        case 'machine':
          return <Badge variant="outline">machine</Badge>
        case undefined:
          return <Badge variant="destructive">unknown source</Badge>
        default: {
          const exhaustive: never = destination
          return exhaustive
        }
      }
    },
  },
]

export const RulesTableView = ({ rules, showProject, onEdit, onDelete }: RulesTableViewProps) => {
  const columns = useMemo(
    () => (showProject ? [PROJECT_COLUMN, ...COLUMNS] : COLUMNS),
    [showProject]
  )

  // Indexes repeat across projects, so the label names the project when several show.
  const ruleLabel = (rule: ProjectRule) =>
    showProject ? `rule ${rule.index} in ${rule.projectName}` : `rule ${rule.index}`

  return (
    <DataTableView
      columns={columns}
      rows={rules}
      getRowKey={(rule) => `${rule.project}/${rule.index}`}
      renderRowActions={(rule) => {
        const locked = destinationOf(rule) === undefined
        return (
          <>
            <Button
              variant="ghost"
              size="icon"
              aria-label={`Edit ${ruleLabel(rule)}`}
              disabled={locked}
              onClick={() => onEdit(rule)}
            >
              <Pencil />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              aria-label={`Delete ${ruleLabel(rule)}`}
              disabled={locked}
              onClick={() => onDelete(rule)}
            >
              <Trash2 />
            </Button>
          </>
        )
      }}
    />
  )
}
