import type { RunMeta, RunSummary } from '@api/apiTypes'
import type { FlowState } from '@components/composite/display/judgeFlow'

export type JudgeFlowData = {
  meta: RunMeta
  flow: FlowState
  summary: RunSummary
  projectName: string
  // Each session's model name and effort, when the run recorded them.
  checkerSession: string | undefined
  parentSession: string | undefined
}
