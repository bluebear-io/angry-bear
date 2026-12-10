import { FlowGraphView } from './FlowGraphView'
import { buildFlowState } from './buildFlowState'
import { modelName, sessionLabel } from './utils'
import {
  ERROR_SUMMARY,
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  PARENT_RUNNING_EVENT_COUNT,
  REFUSED_SUMMARY,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_JUDGE_MODELS,
  SAMPLE_RUN_META,
} from './sampleRun'
import type { RunEvent, RunMeta, RunSummary } from '@api/apiTypes'

const graph = (events: RunEvent[], summary: RunSummary, meta: RunMeta = SAMPLE_RUN_META) => (
  <FlowGraphView
    state={buildFlowState(meta, events)}
    summary={summary}
    checkerModel={sessionLabel(
      modelName(SAMPLE_JUDGE_MODELS, meta.checkerModel),
      meta.checkerEffort
    )}
    parentModel={sessionLabel(modelName(SAMPLE_JUDGE_MODELS, meta.parentModel), meta.parentEffort)}
  />
)

// Seven checkers wrap into rows, joined by the gutter trunks.
const MANY_META: RunMeta = {
  ...SAMPLE_RUN_META,
  checkers: [
    ...(SAMPLE_RUN_META.checkers ?? []),
    ...(SAMPLE_RUN_META.checkers ?? []),
    ...(SAMPLE_RUN_META.checkers ?? []).slice(0, 1),
  ],
}

export default {
  Planned: graph([], RUNNING_SUMMARY),
  Checking: graph(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT), RUNNING_SUMMARY),
  Weighing: graph(SAMPLE_RUN_EVENTS.slice(0, PARENT_RUNNING_EVENT_COUNT), RUNNING_SUMMARY),
  Refused: graph(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY),
  Error: graph(ERROR_VERDICT_EVENTS, ERROR_SUMMARY),
  ManyCheckers: graph(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT), RUNNING_SUMMARY, MANY_META),
}
