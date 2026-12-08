import { Button } from '@components/base/Button'
import { DataTableView } from './DataTableView'
import { TruncationTooltipCell } from './TruncationTooltipCell'
import type { ColumnSpec } from './types'

type Row = { id: string; name: string; path: string }

const rows: Row[] = [
  { id: '1', name: 'go-coding-standards', path: 'internal/**' },
  {
    id: '2',
    name: 'frontend-coding-standards',
    path: 'services/deeply-nested-directory/another-nested-directory/generated/very_long_component_name.test.tsx',
  },
]

const columns: ColumnSpec<Row>[] = [
  { id: 'name', header: 'Name', width: 'md', render: (row) => row.name },
  {
    id: 'path',
    header: 'Path',
    width: 'lg',
    flex: true,
    render: (row) => <TruncationTooltipCell content={row.path} />,
  },
]

export default {
  Default: <DataTableView columns={columns} rows={rows} getRowKey={(row) => row.id} />,
  WithActions: (
    <DataTableView
      columns={columns}
      rows={rows}
      getRowKey={(row) => row.id}
      renderRowActions={() => (
        <Button variant="ghost" size="sm">
          Edit
        </Button>
      )}
    />
  ),
}
