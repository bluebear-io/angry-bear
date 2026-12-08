import { LatestRunView } from './LatestRunView'
import type { LatestRunSummary } from '../types'

const run: LatestRunSummary = {
  id: 'r1',
  branch: 'feat/console-v2',
  started: '2026-12-08T10:00:00Z',
  checkerCount: 4,
  verdict: 'fail',
  violationCount: 2,
  message: 'Two blocking violations.',
}

export default {
  Failed: <LatestRunView run={run} />,
  Passed: (
    <LatestRunView run={{ ...run, verdict: 'pass', violationCount: 0, message: undefined }} />
  ),
  Running: <LatestRunView run={{ ...run, verdict: null, violationCount: 0, message: undefined }} />,
}
