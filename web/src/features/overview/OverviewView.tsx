import type { ReactNode } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@components/base/Card'
import { PageHeaderView } from '@components/composite/display/PageHeaderView'
import { QueryStateView } from '@components/composite/display/QueryStateView'
import { EventsTableView } from '@components/composite/dataTable/EventsTableView'
import { HookHealthView } from './components/HookHealthView'
import { LatestRunView } from './components/LatestRunView'
import type { QueryState } from '@shared/utils/queryState'
import type { AngerEvent } from '@api/apiTypes'
import type { HookStatus, LatestRunSummary } from './types'

export type OverviewViewProps = {
  bear: ReactNode
  hooks: QueryState<HookStatus[]>
  events: QueryState<AngerEvent[]>
  // Ready with null means the judge has not run yet.
  latestRun: QueryState<LatestRunSummary | null>
  showProject: boolean
}

export const OverviewView = ({
  bear,
  hooks,
  events,
  latestRun,
  showProject,
}: OverviewViewProps) => {
  const renderSection = (title: string, body: ReactNode) => (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>{body}</CardContent>
    </Card>
  )

  const renderHooks = () =>
    renderSection(
      'Hook health',
      <QueryStateView
        state={hooks}
        loadingMessage="Checking hooks..."
        emptyMessage="No agents detected."
        isEmpty={(statuses) => statuses.length === 0}
      >
        {(statuses) => <HookHealthView hooks={statuses} />}
      </QueryStateView>
    )

  const renderLatestRun = () =>
    renderSection(
      'Latest judge run',
      <QueryStateView
        state={latestRun}
        loadingMessage="Loading judge runs..."
        emptyMessage="The judge has not run yet."
        isEmpty={(run) => run === null}
      >
        {(run) => (run ? <LatestRunView run={run} /> : null)}
      </QueryStateView>
    )

  const renderEvents = () =>
    renderSection(
      'Recent events',
      <QueryStateView
        state={events}
        loadingMessage="Loading events..."
        emptyMessage="No events yet. Hook activity will appear here."
        isEmpty={(items) => items.length === 0}
      >
        {(items) => <EventsTableView events={items} variant="compact" showProject={showProject} />}
      </QueryStateView>
    )

  return (
    <div className="flex flex-col gap-6">
      <PageHeaderView title="Overview" description="Hook health, recent events and the judge." />
      {bear}
      <div className="grid gap-6 lg:grid-cols-2">
        {renderHooks()}
        {renderLatestRun()}
      </div>
      {renderEvents()}
    </div>
  )
}
