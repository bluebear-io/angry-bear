import { useMemo } from 'react'
import { useGetJudgeRunsQuery } from '@api/apiLogic'
import { toQueryState } from '@shared/utils/queryState'
import { JudgeRunsView } from './JudgeRunsView'

export const JudgeRunsController = () => {
  const runs = useGetJudgeRunsQuery()

  const runsState = useMemo(() => toQueryState(runs.data, [runs.error]), [runs.data, runs.error])

  return <JudgeRunsView runs={runsState} />
}
