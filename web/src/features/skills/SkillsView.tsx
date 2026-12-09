import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { SKILL_COLUMNS } from './skillColumns'
import type { QueryState } from '@shared/utils/queryState'
import type { SkillRow } from './types'

export type SkillsViewProps = {
  rows: QueryState<SkillRow[]>
  onOpen: (row: SkillRow) => void
}

export const SkillsView = ({ rows, onOpen }: SkillsViewProps) => (
  <div className="flex flex-col gap-4">
    <PageHeaderView
      title="Skills"
      description="Skills of the projects the filter selects: the files each checks, and the agents that loaded it."
    />
    <QueryStateView
      state={rows}
      loadingMessage="Loading skills..."
      emptyMessage="No skills discovered. Add skill paths in Settings."
      isEmpty={(items) => items.length === 0}
    >
      {(items) => (
        <DataTableView
          columns={SKILL_COLUMNS}
          rows={items}
          getRowKey={(row) => `${row.projectLabel}/${row.name}`}
          onRowClick={onOpen}
        />
      )}
    </QueryStateView>
  </div>
)
