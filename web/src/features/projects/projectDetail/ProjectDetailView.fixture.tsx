import type { ReactNode } from 'react'
import { FixtureRouter } from '@test/fixtureRouter'
import { FileTreeView } from './components/FileTreeView'
import { ProjectDetailView } from './ProjectDetailView'
import type { ProjectDetailViewProps } from './ProjectDetailView'

const inRouter = (view: ReactNode) => <FixtureRouter path="/projects">{view}</FixtureRouter>

const noop = () => {}

const picker = (selected: string[], mode: 'one' | 'files') => (
  <FileTreeView
    entries={{
      kind: 'ready',
      data: [
        { name: 'docs', path: 'docs', dir: true },
        { name: 'internal', path: 'internal', dir: true },
        { name: 'main.go', path: 'main.go', dir: false },
      ],
    }}
    mode={mode}
    selected={selected}
    open={['docs']}
    onToggleOpen={noop}
    onPick={noop}
    renderFolder={() => (
      <FileTreeView
        entries={{
          kind: 'ready',
          data: [
            { name: 'architecture.md', path: 'docs/architecture.md', dir: false },
            { name: 'style.md', path: 'docs/style.md', dir: false },
          ],
        }}
        mode={mode}
        selected={selected}
        open={[]}
        onToggleOpen={noop}
        onPick={noop}
        renderFolder={() => null}
      />
    )}
  />
)

const props: ProjectDetailViewProps = {
  project: {
    kind: 'ready',
    data: {
      key: 'github.com/demo-org/judge-demo',
      name: 'demo-org/judge-demo',
      skipped: false,
      pending: false,
    },
  },
  checks: {
    kind: 'ready',
    data: [
      {
        name: 'errors-wrapped',
        description: 'Go error handling rules',
        global: false,
        checks: [
          { pattern: '**/*.go', destination: 'repo' },
          { pattern: 'internal/**', destination: 'machine' },
        ],
      },
      { name: 'house-style', description: 'Shared writing style', global: true, checks: [] },
    ],
  },
  context: {
    kind: 'ready',
    data: {
      always: [
        { path: 'AGENTS.md', present: true },
        { path: 'CLAUDE.md', present: false },
      ],
      picked: [
        { path: 'docs/architecture.md', present: true },
        { path: 'docs/old-notes.md', present: false },
      ],
    },
  },
  editor: { mode: 'closed' },
  picker: null,
  machineUnavailable: undefined,
  canSubmitCheck: false,
  submitting: false,
  checkError: undefined,
  contextError: undefined,
  skipError: undefined,
  deletion: null,
  onToggleSkip: noop,
  onAddCheck: noop,
  onEditCheck: noop,
  onDraftChange: noop,
  onSubmitCheck: noop,
  onDeleteCheck: noop,
  onDeleteConfirm: noop,
  onDeleteCancel: noop,
  onPickContext: noop,
  onRemoveContext: noop,
  onSubmitContext: noop,
  onEditorCancel: noop,
}

export default {
  Ready: inRouter(<ProjectDetailView {...props} />),
  AddingACheck: inRouter(
    <ProjectDetailView
      {...props}
      editor={{
        mode: 'check',
        draft: { skill: 'errors-wrapped', destination: 'repo', pattern: 'internal/**', custom: '' },
        open: ['docs'],
      }}
      picker={picker(['internal/**'], 'one')}
      canSubmitCheck
    />
  ),
  MachineUnavailable: inRouter(
    <ProjectDetailView
      {...props}
      editor={{
        mode: 'check',
        draft: {
          skill: 'errors-wrapped',
          destination: 'machine',
          pattern: 'main.go',
          custom: '',
          replace: { pattern: '**/*.go', destination: 'repo' },
        },
        open: ['docs'],
      }}
      picker={picker(['main.go'], 'one')}
      machineUnavailable="this project has no remote, so it has no machine-level rules"
      checkError="this project has no remote, so it has no machine-level rules"
    />
  ),
  PickingContextFiles: inRouter(
    <ProjectDetailView
      {...props}
      editor={{ mode: 'context', picked: ['docs/architecture.md'], open: ['docs'] }}
      picker={picker(['docs/architecture.md'], 'files')}
    />
  ),
  RemovingACheck: inRouter(
    <ProjectDetailView
      {...props}
      deletion={{ skill: 'errors-wrapped', pattern: '**/*.go', destination: 'repo' }}
    />
  ),
  Skipped: inRouter(
    <ProjectDetailView
      {...props}
      project={{
        kind: 'ready',
        data: {
          key: 'github.com/demo-org/judge-demo',
          name: 'demo-org/judge-demo',
          skipped: true,
          pending: false,
        },
      }}
    />
  ),
  NotFound: inRouter(<ProjectDetailView {...props} project={{ kind: 'ready', data: null }} />),
  Loading: inRouter(<ProjectDetailView {...props} project={{ kind: 'loading' }} />),
  Error: inRouter(
    <ProjectDetailView {...props} checks={{ kind: 'error', message: 'Request failed (500)' }} />
  ),
}
