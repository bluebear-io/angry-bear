import { Pencil, Trash2 } from 'lucide-react'
import { Badge } from '@components/base/Badge'
import { Button } from '@components/base/Button'
import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { TruncationTooltipCell } from '@components/composite/dataTable/TruncationTooltipCell'
import { destinationOf } from '../../utils'
import type { ColumnSpec } from '@components/composite/dataTable/types'
import type { Rule } from '@api/apiTypes'

export type RulesTableViewProps = {
  rules: Rule[]
  onEdit: (rule: Rule) => void
  onDelete: (rule: Rule) => void
}

const COLUMNS: ColumnSpec<Rule>[] = [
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

export const RulesTableView = ({ rules, onEdit, onDelete }: RulesTableViewProps) => (
  <DataTableView
    columns={COLUMNS}
    rows={rules}
    getRowKey={(rule) => String(rule.index)}
    renderRowActions={(rule) => {
      const locked = destinationOf(rule) === undefined
      return (
        <>
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Edit rule ${rule.index}`}
            disabled={locked}
            onClick={() => onEdit(rule)}
          >
            <Pencil />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Delete rule ${rule.index}`}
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
