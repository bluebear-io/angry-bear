import { useMemo } from 'react'
import { useGetJudgeRunQuery } from '@api/apiLogic'
import { buildFlowState, modelName, sessionLabel } from '@components/composite/display/judgeFlow'
import { toQueryState } from '@shared/utils/queryState'
import { CheckerReviewController } from './CheckerReviewController'
import { JudgeFlowView } from './JudgeFlowView'
import { useElapsedSeconds } from './useElapsedSeconds'
import type { JudgeFlowData } from './types'

export type JudgeFlowControllerProps = {
  runId: string
  // The checker whose review drawer is open, from the URL.
  openChecker: number | undefined
  onOpenChecker: (index: number | undefined) => void
}

// The live stream appends run_event messages to this query's cache and swaps in
// the run's summary when its verdict lands, so a run being judged rebuilds live.
export const JudgeFlowController = ({
  runId,
  openChecker,
  onOpenChecker,
}: JudgeFlowControllerProps) => {
  const run = useGetJudgeRunQuery(runId)
  const current = run.currentData

  const data = useMemo(
    (): JudgeFlowData | undefined =>
      current && {
        meta: current.meta,
        flow: buildFlowState(current.meta, current.events),
        summary: current.summary,
        projectName: current.projectName,
        checkerSession: sessionLabel(
          modelName(current.judgeModels, current.meta.checkerModel),
          current.meta.checkerEffort
        ),
        parentSession: sessionLabel(
          modelName(current.judgeModels, current.meta.parentModel),
          current.meta.parentEffort
        ),
      },
    [current]
  )
  const flowState = useMemo(() => toQueryState(data, [run.error]), [data, run.error])

  const elapsedSeconds = useElapsedSeconds(current?.meta.started, current?.summary.durationSeconds)
  const checker =
    openChecker === undefined
      ? undefined
      : data?.flow.checkers.find((candidate) => candidate.index === openChecker)

  return (
    <>
      <JudgeFlowView
        run={flowState}
        elapsedSeconds={elapsedSeconds}
        onOpenChecker={onOpenChecker}
      />
      <CheckerReviewController
        runId={runId}
        checker={checker}
        model={data?.checkerSession}
        onClose={() => onOpenChecker(undefined)}
      />
    </>
  )
}
