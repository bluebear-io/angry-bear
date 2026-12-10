import { CheckerReviewDrawerView } from './CheckerReviewDrawerView'
import { NO_DIFF_REVIEW, PASSED_REVIEW, SAMPLE_REVIEW } from './sampleReview'
import type { CheckerReview } from '@api/apiTypes'
import type { QueryState } from '@shared/utils/queryState'
import type { CheckerState } from './types'

const blocked: CheckerState = {
  index: 0,
  name: 'errors-wrapped',
  skill: 'errors-wrapped',
  files: ['config.go', 'internal/loader/loader.go'],
  status: 'done',
  cost: 0.12,
  seconds: 13,
  findings: [
    { file: 'config.go', line: 11, severity: 'block', summary: 'os.ReadFile error discarded' },
  ],
}

const passed: CheckerState = { ...blocked, files: ['internal/loader/loader.go'], findings: [] }

const drawer = (checker: CheckerState, review: QueryState<CheckerReview>) => (
  <CheckerReviewDrawerView checker={checker} model="sonnet" review={review} onClose={() => {}} />
)

export default {
  Failed: drawer(blocked, { kind: 'ready', data: SAMPLE_REVIEW }),
  Passed: drawer(passed, { kind: 'ready', data: PASSED_REVIEW }),
  NoDiff: drawer(blocked, { kind: 'ready', data: NO_DIFF_REVIEW }),
  Loading: drawer(blocked, { kind: 'loading' }),
  Error: drawer(blocked, { kind: 'error', message: 'run 2026 has no checker 4' }),
}
