import { SAMPLE_EVENTS } from '@components/composite/dataTable/sampleEvents'
import { OverviewView } from './OverviewView'

const hooks = [
  { agent: 'claude', installed: true },
  { agent: 'cursor', installed: false },
]

export default {
  Ready: (
    <OverviewView
      hooks={{ kind: 'ready', data: hooks }}
      events={{ kind: 'ready', data: SAMPLE_EVENTS }}
      latestRun={{
        kind: 'ready',
        data: {
          id: 'r1',
          branch: 'main',
          started: '2026-12-08T10:00:00Z',
          checkerCount: 3,
          verdict: 'pass',
          violationCount: 0,
          message: undefined,
        },
      }}
    />
  ),
  Empty: (
    <OverviewView
      hooks={{ kind: 'ready', data: [] }}
      events={{ kind: 'ready', data: [] }}
      latestRun={{ kind: 'ready', data: null }}
    />
  ),
  Loading: (
    <OverviewView
      hooks={{ kind: 'loading' }}
      events={{ kind: 'loading' }}
      latestRun={{ kind: 'loading' }}
    />
  ),
  Failed: (
    <OverviewView
      hooks={{ kind: 'error', message: 'Request failed (500)' }}
      events={{ kind: 'error', message: 'reading events: permission denied' }}
      latestRun={{ kind: 'error', message: 'listing judge runs: boom' }}
    />
  ),
}
