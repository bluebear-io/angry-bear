import { buildFlowState } from '@components/composite/display/judgeFlow'
import {
  ERROR_SUMMARY,
  ERROR_VERDICT_EVENTS,
  MID_RUN_EVENT_COUNT,
  PARENT_RUNNING_EVENT_COUNT,
  PASSED_EVENTS,
  PASSED_SUMMARY,
  REFUSED_SUMMARY,
  RUNNING_SUMMARY,
  SAMPLE_RUN_EVENTS,
  SAMPLE_RUN_META,
  WARNING_ONLY_EVENTS,
  WARNING_ONLY_SUMMARY,
  withDroppedFinding,
} from '@components/composite/display/judgeFlow/sampleRun'
import type { RunEvent, RunSummary } from '@api/apiTypes'
import { FixtureRouter } from '@test/fixtureRouter'
import { JudgeFlowView } from './JudgeFlowView'

const ready = (events: RunEvent[], summary: RunSummary) => ({
  kind: 'ready' as const,
  data: {
    meta: SAMPLE_RUN_META,
    flow: buildFlowState(SAMPLE_RUN_META, events),
    summary,
    projectName: 'acme/api',
    checkerSession: 'Sonnet 5.5 · low',
    parentSession: 'Opus 5.5 · high',
  },
})

const page = (events: RunEvent[], summary: RunSummary, elapsed: number) => (
  <FixtureRouter>
    <JudgeFlowView run={ready(events, summary)} elapsedSeconds={elapsed} onOpenChecker={() => {}} />
  </FixtureRouter>
)

export default {
  Checking: page(SAMPLE_RUN_EVENTS.slice(0, MID_RUN_EVENT_COUNT), RUNNING_SUMMARY, 10),
  Weighing: page(SAMPLE_RUN_EVENTS.slice(0, PARENT_RUNNING_EVENT_COUNT), RUNNING_SUMMARY, 31),
  Refused: page(SAMPLE_RUN_EVENTS, REFUSED_SUMMARY, 34),
  RefusedWithDropped: page(withDroppedFinding(SAMPLE_RUN_EVENTS), REFUSED_SUMMARY, 34),
  Warned: page(WARNING_ONLY_EVENTS, WARNING_ONLY_SUMMARY, 34),
  Passed: page(PASSED_EVENTS, PASSED_SUMMARY, 34),
  Error: page(ERROR_VERDICT_EVENTS, ERROR_SUMMARY, 19),
  Loading: (
    <FixtureRouter>
      <JudgeFlowView
        run={{ kind: 'loading' }}
        elapsedSeconds={undefined}
        onOpenChecker={() => {}}
      />
    </FixtureRouter>
  ),
  NotFound: (
    <FixtureRouter>
      <JudgeFlowView
        run={{ kind: 'error', message: 'no such run' }}
        elapsedSeconds={undefined}
        onOpenChecker={() => {}}
      />
    </FixtureRouter>
  ),
}
