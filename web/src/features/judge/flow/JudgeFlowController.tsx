import { useMemo } from 'react'
import { useGetJudgeRunQuery } from '@api/apiLogic'
import { buildFlowState } from '@components/composite/display/judgeFlow'
import { toQueryState } from '@shared/utils/queryState'
import { JudgeFlowView } from './JudgeFlowView'
import { useElapsedSeconds } from './useElapsedSeconds'
import type { JudgeFlowData } from './types'

export type JudgeFlowControllerProps = {
  runId: string
}

// The live stream appends run_event messages to this query's cache and swaps in
// the run's summary when its verdict lands, so a run being judged rebuilds live.
export const JudgeFlowController = ({ runId }: JudgeFlowControllerProps) => {
  const run = useGetJudgeRunQuery(runId)
  const current = run.currentData

  const flowState = useMemo(() => {
    const data: JudgeFlowData | undefined = current && {
      meta: current.meta,
      flow: buildFlowState(current.meta, current.events),
      summary: current.summary,
      projectName: current.projectName,
    }
    return toQueryState(data, [run.error])
  }, [current, run.error])

  const elapsedSeconds = useElapsedSeconds(current?.meta.started, current?.summary.durationSeconds)

  return <JudgeFlowView run={flowState} elapsedSeconds={elapsedSeconds} />
}
