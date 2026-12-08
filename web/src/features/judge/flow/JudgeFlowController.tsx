import { useMemo } from 'react'
import { useGetJudgeRunQuery } from '@api/apiLogic'
import { buildFlowState } from '@components/composite/display/judgeFlow'
import { toQueryState } from '@shared/utils/queryState'
import { JudgeFlowView } from './JudgeFlowView'
import type { JudgeFlowData } from './types'

export type JudgeFlowControllerProps = {
  runId: string
}

// The live stream appends run_event messages to this query's cache, so a run
// still being judged rebuilds its flow as each event lands.
export const JudgeFlowController = ({ runId }: JudgeFlowControllerProps) => {
  const run = useGetJudgeRunQuery(runId)

  const flowState = useMemo(() => {
    const current = run.currentData
    const data: JudgeFlowData | undefined = current && {
      meta: current.meta,
      flow: buildFlowState(current.meta, current.events),
    }
    return toQueryState(data, [run.error])
  }, [run.currentData, run.error])

  return <JudgeFlowView run={flowState} />
}
