import { useMemo } from 'react'
import { useGetEventsQuery, useGetHooksQuery, useGetJudgeRunsQuery } from '@api/apiLogic'
import { toQueryState } from '@shared/utils/queryState'
import { AngerController } from './AngerController'
import { OverviewView } from './OverviewView'
import { RECENT_EVENT_COUNT } from './consts'
import { hookStatuses, recentEvents, summarizeRun } from './utils'
import type { QueryState } from '@shared/utils/queryState'
import type { LatestRunSummary } from './types'

export const OverviewController = () => {
  const hooks = useGetHooksQuery()
  const events = useGetEventsQuery()
  const runs = useGetJudgeRunsQuery()

  const hooksState = useMemo(
    () => toQueryState(hooks.data && hookStatuses(hooks.data), [hooks.error]),
    [hooks.data, hooks.error]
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
    />
  )
}
