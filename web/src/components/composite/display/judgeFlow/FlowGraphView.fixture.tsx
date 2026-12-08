import { FlowGraphView } from './FlowGraphView'
import { buildFlowState } from './buildFlowState'
import {
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
} from './sampleRun'

export default {
  Starting: <FlowGraphView state={buildFlowState(SAMPLE_RUN_META, [])} />,
  Running: (
    <FlowGraphView
      state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT))}
    />
  ),
  Refused: <FlowGraphView state={buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS)} />,
  Error: <FlowGraphView state={buildFlowState(SAMPLE_RUN_META, ERROR_VERDICT_EVENTS)} />,
  NoCheckers: <FlowGraphView state={buildFlowState({ ...SAMPLE_RUN_META, checkers: null }, [])} />,
}
