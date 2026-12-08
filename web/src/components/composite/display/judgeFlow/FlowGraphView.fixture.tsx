import { FlowGraphView } from './FlowGraphView'
import { buildFlowState } from './buildFlowState'
import {
  ERROR_SUMMARY,
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  REFUSED_SUMMARY,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
  WARNING_ONLY_EVENTS,
  WARNING_ONLY_SUMMARY,
} from './sampleRun'

export default {
  Starting: <FlowGraphView state={buildFlowState(SAMPLE_RUN_META, [])} summary={RUNNING_SUMMARY} />,
  Running: (
    <FlowGraphView
      state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT))}
      summary={RUNNING_SUMMARY}
    />
  ),
  Refused: (
    <FlowGraphView
      state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS)}
      summary={REFUSED_SUMMARY}
    />
  ),
  PassedWithWarnings: (
    <FlowGraphView
      state={buildFlowState(SAMPLE_RUN_META, WARNING_ONLY_EVENTS)}
      summary={WARNING_ONLY_SUMMARY}
    />
  ),
  UnreadableChecker: (
    <FlowGraphView
      state={buildFlowState(SAMPLE_RUN_META, ERROR_VERDICT_EVENTS)}
      summary={ERROR_SUMMARY}
    />
  ),
  NoCheckers: (
    <FlowGraphView
      state={buildFlowState({ ...SAMPLE_RUN_META, checkers: null }, [])}
      summary={RUNNING_SUMMARY}
    />
  ),
}
