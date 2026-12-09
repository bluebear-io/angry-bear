import { useMemo } from 'react'
import { useGetJudgeRunsQuery } from '@api/apiLogic'
import { useGlobalFilters } from '@shared/hooks/useGlobalFilters'
import { toQueryState } from '@shared/utils/queryState'
import { JudgeRunsView } from './JudgeRunsView'

export const JudgeRunsController = () => {
  const { queryArg } = useGlobalFilters()
  const runs = useGetJudgeRunsQuery(queryArg)

  const runsState = useMemo(() => toQueryState(runs.data, [runs.error]), [runs.data, runs.error])

  return <JudgeRunsView runs={runsState} />
}
