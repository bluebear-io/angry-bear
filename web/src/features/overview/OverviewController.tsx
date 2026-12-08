import { useMemo } from 'react'
import { skipToken } from '@reduxjs/toolkit/query/react'
import {
  useGetEventsQuery,
  useGetHooksQuery,
  useGetJudgeRunQuery,
  useGetJudgeRunsQuery,
} from '@api/apiLogic'
import { toQueryState } from '@shared/utils/queryState'
import { OverviewView } from './OverviewView'
import { RECENT_EVENT_COUNT } from './consts'
import { hookStatuses, recentEvents, summarizeRun } from './utils'
import type { QueryState } from '@shared/utils/queryState'
import type { LatestRunSummary } from './types'

export const OverviewController = () => {
  const hooks = useGetHooksQuery()
  const events = useGetEventsQuery()
  const runs = useGetJudgeRunsQuery()
  // The server lists runs newest first, and the live stream prepends new ones.
  const latestMeta = runs.data?.[0]
  const latestDetail = useGetJudgeRunQuery(latestMeta?.id ?? skipToken)

  const hooksState = useMemo(
    () => toQueryState(hooks.data && hookStatuses(hooks.data), [hooks.error]),
    [hooks.data, hooks.error]
  )
  const eventsState = useMemo(
    () =>
      toQueryState(events.data && recentEvents(events.data, RECENT_EVENT_COUNT), [events.error]),
    [events.data, events.error]
  )
  const latestRunState = useMemo((): QueryState<LatestRunSummary | null> => {
    if (runs.data && runs.data.length === 0) return { kind: 'ready', data: null }
    const summary =
      latestMeta && latestDetail.data ? summarizeRun(latestMeta, latestDetail.data) : undefined
    return toQueryState(summary, [runs.error, latestDetail.error])
  }, [runs.data, runs.error, latestMeta, latestDetail.data, latestDetail.error])

  return <OverviewView hooks={hooksState} events={eventsState} latestRun={latestRunState} />
}
