import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { SKILL_COLUMNS } from './skillColumns'
import type { QueryState } from '@shared/utils/queryState'
import type { SkillRow } from './types'

export type SkillsViewProps = {
  skills: QueryState<SkillRow[]>
}

export const SkillsView = ({ skills }: SkillsViewProps) => (
  <div className="flex flex-col gap-4">
    <PageHeaderView
      title="Skills"
      description="Skills discovered for this project, with the agents that have loaded them."
    />
    <QueryStateView
      state={skills}
      loadingMessage="Loading skills..."
      emptyMessage="No skills discovered. Add skill paths in Settings."
      isEmpty={(rows) => rows.length === 0}
    >
      {(rows) => (
        <DataTableView
          columns={SKILL_COLUMNS}
          rows={rows}
          getRowKey={(row) => `${row.project}/${row.name}`}
        />
      )}
    </QueryStateView>
  </div>
)
