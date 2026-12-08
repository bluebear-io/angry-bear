import { useMemo } from 'react'
import { useGetJudgeRunQuery } from '@api/apiLogic'
import { RunOutcomeCellView } from './RunOutcomeCellView'
import { summarizeRunOutcome } from '../utils'
import type { RunOutcomeStat } from '../types'

export type RunOutcomeCellControllerProps = {
  runId: string
  stat: RunOutcomeStat
}

// The runs list carries only each run's metadata; its outcome comes from the
// run's events, which the live stream keeps current while it is judged.
export const RunOutcomeCellController = ({ runId, stat }: RunOutcomeCellControllerProps) => {
  const run = useGetJudgeRunQuery(runId)

  const outcome = useMemo(() => run.data && summarizeRunOutcome(run.data), [run.data])

  return <RunOutcomeCellView stat={stat} outcome={outcome} failed={run.isError} />
}
