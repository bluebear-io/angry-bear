import { FixtureRouter } from '@test/fixtureRouter'
import { JudgeRunsView } from './JudgeRunsView'

// Each row's outcome cells fetch their run from the console, so the fixtures
// cover the states that render without it.
export default {
  Empty: (
    <FixtureRouter>
      <JudgeRunsView runs={{ kind: 'ready', data: [] }} />
    </FixtureRouter>
  ),
  Loading: (
    <FixtureRouter>
      <JudgeRunsView runs={{ kind: 'loading' }} />
    </FixtureRouter>
  ),
  Failed: (
    <FixtureRouter>
      <JudgeRunsView runs={{ kind: 'error', message: 'listing judge runs: permission denied' }} />
    </FixtureRouter>
  ),
}
