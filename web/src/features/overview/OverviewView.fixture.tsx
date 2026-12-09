import { SAMPLE_EVENTS } from '@components/composite/dataTable/sampleEvents'
import { FixtureRouter } from '@test/fixtureRouter'
import { AngerView } from './AngerView'
import { OverviewView } from './OverviewView'

const calmBear = <AngerView anger={undefined} reaction={null} onReactionEnd={() => {}} />

const hooks = [
  { agent: 'claude', installed: true },
  { agent: 'cursor', installed: false },
]

export default {
  Ready: (
    <FixtureRouter>
      <OverviewView
        bear={calmBear}
        hooks={{ kind: 'ready', data: hooks }}
        events={{ kind: 'ready', data: SAMPLE_EVENTS }}
        showProject
        latestRun={{
          kind: 'ready',
          data: {
            id: 'r1',
            branch: 'main',
            started: '2026-12-08T10:00:00Z',
            checkerCount: 3,
            outcome: 'passed',
            violationCount: 0,
            message: undefined,
          },
        }}
      />
    </FixtureRouter>
  ),
  Empty: (
    <OverviewView
      bear={calmBear}
      hooks={{ kind: 'ready', data: [] }}
      events={{ kind: 'ready', data: [] }}
      latestRun={{ kind: 'ready', data: null }}
      showProject={false}
    />
  ),
  Loading: (
    <OverviewView
      bear={calmBear}
      hooks={{ kind: 'loading' }}
      events={{ kind: 'loading' }}
      latestRun={{ kind: 'loading' }}
      showProject={false}
    />
  ),
  Failed: (
    <OverviewView
      bear={calmBear}
      hooks={{ kind: 'error', message: 'Request failed (500)' }}
      events={{ kind: 'error', message: 'reading events: permission denied' }}
      latestRun={{ kind: 'error', message: 'listing judge runs: boom' }}
      showProject={false}
    />
  ),
}
