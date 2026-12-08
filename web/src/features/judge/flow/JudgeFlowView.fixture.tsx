import { buildFlowState } from '@components/composite/display/judgeFlow'
import {
  MID_RUN_EVENT_COUNT,
  REFUSED_SUMMARY,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
} from '@components/composite/display/judgeFlow/sampleRun'
import type { RunSummary } from '@api/apiTypes'
import { FixtureRouter } from '@test/fixtureRouter'
import { JudgeFlowView } from './JudgeFlowView'

const ready = (eventCount: number, summary: RunSummary) => ({
  kind: 'ready' as const,
  data: {
    meta: SAMPLE_RUN_META,
    flow: buildFlowState(SAMPLE_RUN_META, SAMPLE_RUN_EVENTS.slice(0, eventCount)),
    summary,
  },
})

export default {
  Running: (
    <FixtureRouter>
      <JudgeFlowView run={ready(MID_RUN_EVENT_COUNT, RUNNING_SUMMARY)} />
    </FixtureRouter>
  ),
  Finished: (
    <FixtureRouter>
      <JudgeFlowView run={ready(SAMPLE_RUN_EVENTS.length, REFUSED_SUMMARY)} />
    </FixtureRouter>
  ),
  Loading: (
    <FixtureRouter>
      <JudgeFlowView run={{ kind: 'loading' }} />
    </FixtureRouter>
  ),
  NotFound: (
    <FixtureRouter>
      <JudgeFlowView run={{ kind: 'error', message: 'no such run' }} />
    </FixtureRouter>
  ),
}
