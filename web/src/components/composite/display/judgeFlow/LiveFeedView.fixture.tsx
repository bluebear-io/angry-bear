import { buildFlowState } from './buildFlowState'
import { LiveFeedView } from './LiveFeedView'
import { MID_RUN_EVENT_COUNT, SAMPLE_RUN_EVENTS, SAMPLE_RUN_META } from './sampleRun'

const feed = (count: number) =>
  buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS.slice(0, count)).feed

export default {
  Streaming: (
    <LiveFeedView items={feed(MID_RUN_EVENT_COUNT)} started={SAMPLE_RUN_META.started} live />
  ),
  Recorded: (
    <LiveFeedView
      items={feed(SAMPLE_RUN_EVENTS.length)}
      started={SAMPLE_RUN_META.started}
      live={false}
    />
  ),
  Empty: <LiveFeedView items={[]} started={SAMPLE_RUN_META.started} live />,
}
