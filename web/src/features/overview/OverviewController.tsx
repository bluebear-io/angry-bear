import { useMemo } from 'react'
import { useGetAgentsQuery, useGetEventsQuery, useGetJudgeRunsQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { toQueryState } from '@shared/utils/queryState'
import { AngerController } from './AngerController'
import { OverviewView } from './OverviewView'
import { RECENT_EVENT_COUNT } from './consts'
import { hookStatuses, recentEvents, summarizeRun } from './utils'
import type { QueryState } from '@shared/utils/queryState'
import type { LatestRunSummary } from './types'

export const OverviewController = () => {
  const { queryArg, projectsInView } = useGlobalFilters()
  const agents = useGetAgentsQuery()
  const events = useGetEventsQuery(queryArg)
  const runs = useGetJudgeRunsQuery(queryArg)

  const hooksState = useMemo(
    () => toQueryState(agents.data && hookStatuses(agents.data), [agents.error]),
    [agents.data, agents.error]
  )
  const eventsState = useMemo(
    () =>
      toQueryState(events.data && recentEvents(events.data, RECENT_EVENT_COUNT), [events.error]),
    [events.data, events.error]
  )
  // The server lists runs newest first, and the live stream prepends new ones.
  const latestRunState = useMemo(
    (): QueryState<LatestRunSummary | null> =>
      toQueryState(runs.data && (runs.data[0] ? summarizeRun(runs.data[0]) : null), [runs.error]),
    [runs.data, runs.error]
  )

  return (
    <OverviewView
      bear={<AngerController />}
      hooks={hooksState}
      events={eventsState}
      latestRun={latestRunState}
      showProject={projectsInView.length > 1}
    />
  )
}
