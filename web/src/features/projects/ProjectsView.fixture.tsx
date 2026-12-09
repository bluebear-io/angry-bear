import { ProjectsView } from './ProjectsView'
import type { ProjectRow } from './types'

const NOW = Date.parse('2026-12-09T12:00:00Z')

const rows: ProjectRow[] = [
  {
    key: 'github.com/bluebear-io/angry-bear',
    name: 'bluebear-io/angry-bear',
    lastHookAt: '2026-12-09T11:55:00Z',
    agents: ['claude', 'cursor'],
    skillCount: 12,
    skipped: false,
  },
  {
    key: 'github.com/acme/a-repository-with-an-extremely-long-name-that-has-to-be-clipped',
    name: 'acme/a-repository-with-an-extremely-long-name-that-has-to-be-clipped',
    lastHookAt: '2026-12-07T08:00:00Z',
    agents: ['codex'],
    skillCount: 0,
    skipped: true,
  },
]

const noop = () => undefined

export default {
  Ready: (
    <ProjectsView
      projects={{ kind: 'ready', data: rows }}
      now={NOW}
      toggleError={undefined}
      onToggle={noop}
      onOpen={noop}
    />
  ),
  ToggleFailed: (
    <ProjectsView
      projects={{ kind: 'ready', data: rows }}
      now={NOW}
      toggleError="disk full"
      onToggle={noop}
      onOpen={noop}
    />
  ),
  Empty: (
    <ProjectsView
      projects={{ kind: 'ready', data: [] }}
      now={NOW}
      toggleError={undefined}
      onToggle={noop}
      onOpen={noop}
    />
  ),
  Loading: (
    <ProjectsView
      projects={{ kind: 'loading' }}
      now={NOW}
      toggleError={undefined}
      onToggle={noop}
      onOpen={noop}
    />
  ),
  Error: (
    <ProjectsView
      projects={{ kind: 'error', message: 'Request failed (500)' }}
      now={NOW}
      toggleError={undefined}
      onToggle={noop}
      onOpen={noop}
    />
  ),
}
