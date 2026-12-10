import { FixtureRouter } from '@test/fixtureRouter'
import { LatestRunView } from './LatestRunView'
import type { LatestRunSummary } from '../types'

const run: LatestRunSummary = {
  id: 'r1',
  branch: 'feat/console-v2',
  started: '2026-12-08T10:00:00Z',
  checkerCount: 4,
  rootOnly: false,
  outcome: 'refused',
  violationCount: 2,
  message: 'Two blocking violations.',
}

export default {
  Failed: (
    <FixtureRouter>
      <LatestRunView run={run} />
    </FixtureRouter>
  ),
  Passed: (
    <FixtureRouter>
      <LatestRunView run={{ ...run, outcome: 'passed', violationCount: 0, message: undefined }} />
    </FixtureRouter>
  ),
  Overridden: (
    <FixtureRouter>
      <LatestRunView
        run={{
          ...run,
          outcome: 'overridden',
          checkerCount: 0,
          rootOnly: false,
          violationCount: 0,
          message: undefined,
        }}
      />
    </FixtureRouter>
  ),
  Running: (
    <FixtureRouter>
      <LatestRunView run={{ ...run, outcome: 'running', violationCount: 0, message: undefined }} />
    </FixtureRouter>
  ),
}
