import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { RUN_COLUMNS } from './runColumns'
import type { RunListItem } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'

export type JudgeRunsViewProps = {
  // Newest first, as the server lists them and the live stream prepends them.
  runs: QueryState<RunListItem[]>
}

export const JudgeRunsView = ({ runs }: JudgeRunsViewProps) => (
  <div className="flex flex-col gap-4">
    <PageHeaderView
      title="Judge"
      description="Every push the commit judge checked, newest first."
    />
    <QueryStateView
      state={runs}
      loadingMessage="Loading judge runs..."
      emptyMessage="No judge runs yet. A run appears here after the next push angry-bear judges."
      isEmpty={(items) => items.length === 0}
    >
      {(items) => <DataTableView columns={RUN_COLUMNS} rows={items} getRowKey={(run) => run.id} />}
    </QueryStateView>
  </div>
)
