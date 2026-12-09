import { useMemo } from 'react'
import { DataTableView } from '@components/composite/dataTable/DataTableView'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { runColumns } from './runColumns'
import type { RunListItem } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'

export type JudgeRunsViewProps = {
  // Newest first, as the server lists them and the live stream prepends them.
  runs: QueryState<RunListItem[]>
  showProject: boolean
  projectNames: Record<string, string>
}

export const JudgeRunsView = ({ runs, showProject, projectNames }: JudgeRunsViewProps) => {
  const columns = useMemo(() => runColumns(showProject, projectNames), [showProject, projectNames])

  return (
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
        {(items) => <DataTableView columns={columns} rows={items} getRowKey={(run) => run.id} />}
      </QueryStateView>
    </div>
  )
}
