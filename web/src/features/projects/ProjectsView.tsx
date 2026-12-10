import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { StateMessageView } from '@components/composite/display/StateMessageView'
import { makeProjectColumns } from './projectColumns'
import type { QueryState } from '@shared/utils/queryState'
import type { ProjectRow } from './types'

export type ProjectsViewProps = {
  projects: QueryState<ProjectRow[]>
  now: number
  toggleError: string | undefined
  onToggle: (key: string, skipped: boolean) => void
  onOpen: (key: string) => void
}

export const ProjectsView = ({
  projects,
  now,
  toggleError,
  onToggle,
  onOpen,
}: ProjectsViewProps) => (
  <div className="flex flex-col gap-4">
    <PageHeaderView
      title="Projects"
      description="Repos where your agents' hooks ran. Turn one off to skip it: no rules, no judge."
    />
    {toggleError && <StateMessageView kind="error" message={toggleError} />}
    <QueryStateView
      state={projects}
      loadingMessage="Loading projects..."
      emptyMessage="No projects yet. They appear after an agent's first hook."
      isEmpty={(rows) => rows.length === 0}
    >
      {(rows) => (
        <DataTableView
          columns={makeProjectColumns(now, onToggle)}
          rows={rows}
          getRowKey={(row) => row.key}
          onRowClick={(row) => onOpen(row.key)}
        />
      )}
    </QueryStateView>
  </div>
)
